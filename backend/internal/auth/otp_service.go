package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"
)

const (
	// OTP policy constants matching OtpServiceImpl.java:32-37.
	OTPExpiryMinutes        = 5
	MaxFailedAttempts       = 5
	BlockDurationMinutes    = 15
	ResendCooldownSeconds   = 60
	MaxSendsPerHour         = 5
	ResetTokenExpiryMinutes = 10
)

// MailSender abstracts async HTML email dispatch (satisfied by *mail.Service).
type MailSender interface {
	SendHTMLEmail(toEmail, subject, htmlBody, plainTextFallback string) error
}

// OTPManager defines OTP operations consumed by Service.
type OTPManager interface {
	SendOTP(ctx context.Context, email string, purpose domain.OtpPurpose, recipientName string) error
	VerifyOTP(ctx context.Context, email string, purpose domain.OtpPurpose, otp string) error
	VerifyResetOTPAndIssueToken(ctx context.Context, email, otp string) (string, error)
	ConsumeResetToken(ctx context.Context, email, resetToken string) error
	PurgeStaleOTPs(ctx context.Context) error
}

// OTPService mirrors com.ptit.movie.service.impl.OtpServiceImpl.
// SendOTP, VerifyOTP, and VerifyResetOTPAndIssueToken ALWAYS open an independent
// transaction via database.WithTxDecision so failed attempts and blocked_until lockouts
// commit even when returning HTTP 400/429 (Spring noRollbackFor semantics).
type OTPService struct {
	db         *sql.DB
	repo       EmailOTPRepository
	encoder    security.PasswordEncoder
	mailSender MailSender
	renderer   *mail.TemplateRenderer
	log        *slog.Logger
	now        func() time.Time
}

// OTPServiceOption customizes OTPService.
type OTPServiceOption func(*OTPService)

// WithOTPClock overrides the clock for deterministic tests.
func WithOTPClock(now func() time.Time) OTPServiceOption {
	return func(s *OTPService) {
		if now != nil {
			s.now = now
		}
	}
}

// WithOTPTemplateRenderer sets the HTML email template renderer.
func WithOTPTemplateRenderer(r *mail.TemplateRenderer) OTPServiceOption {
	return func(s *OTPService) {
		if r != nil {
			s.renderer = r
		}
	}
}

// NewOTPService creates an OTPService.
func NewOTPService(
	db *sql.DB,
	repo EmailOTPRepository,
	encoder security.PasswordEncoder,
	mailSender MailSender,
	log *slog.Logger,
	opts ...OTPServiceOption,
) *OTPService {
	if log == nil {
		log = slog.Default()
	}
	svc := &OTPService{
		db:         db,
		repo:       repo,
		encoder:    encoder,
		mailSender: mailSender,
		renderer:   mail.NewTemplateRenderer("", ""),
		log:        log,
		now:        time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// SendOTP generates a SecureRandom 6-digit OTP, BCrypt-hashes it, persists rate-limit state,
// and queues the HTML email strictly in AfterCommit.
func (s *OTPService) SendOTP(ctx context.Context, email string, purpose domain.OtpPurpose, recipientName string) error {
	normalizedEmail, err := normalizeRequiredEmail(email)
	if err != nil {
		return err
	}
	now := s.now()

	return database.WithTxDecision(ctx, s.db, func(txCtx context.Context, tx *database.Tx) (bool, error) {
		rec, err := s.loadOrCreateLocked(txCtx, normalizedEmail, purpose, now)
		if err != nil {
			return false, err
		}

		if rec.BlockedUntil != nil && rec.BlockedUntil.After(now) {
			waitMinutes := max(int64(1), int64(rec.BlockedUntil.Sub(now)/time.Minute)+1)
			return false, domain.NewTooManyRequestsException(fmt.Sprintf(
				"Email tạm thời bị khóa xác thực OTP do nhập sai quá nhiều lần. Vui lòng thử lại sau %d phút.",
				waitMinutes,
			))
		}

		if rec.LastSentAt != nil && rec.LastSentAt.Add(ResendCooldownSeconds*time.Second).After(now) {
			waitSec := max(int64(1), int64(rec.LastSentAt.Add(ResendCooldownSeconds*time.Second).Sub(now)/time.Second))
			return false, domain.NewTooManyRequestsException(fmt.Sprintf(
				"Vui lòng đợi %d giây trước khi gửi lại mã OTP.",
				waitSec,
			))
		}

		if rec.WindowStartAt == nil || rec.WindowStartAt.Add(time.Hour).Before(now) {
			windowStart := now
			rec.WindowStartAt = &windowStart
			rec.SendCountWindow = 0
		}
		if rec.SendCountWindow >= MaxSendsPerHour {
			return false, domain.NewTooManyRequestsException(fmt.Sprintf(
				"Bạn đã yêu cầu gửi OTP quá %d lần trong 1 giờ. Vui lòng thử lại sau.",
				MaxSendsPerHour,
			))
		}

		rawOTP, err := generateSixDigitOTP()
		if err != nil {
			return false, fmt.Errorf("generate otp: %w", err)
		}
		otpHash, err := s.encoder.Hash(rawOTP)
		if err != nil {
			return false, fmt.Errorf("hash otp: %w", err)
		}

		expiresAt := now.Add(OTPExpiryMinutes * time.Minute)
		lastSentAt := now
		updatedAt := now

		rec.OTPHash = &otpHash
		rec.ExpiresAt = &expiresAt
		rec.FailedAttempts = 0
		rec.BlockedUntil = nil
		rec.UsedAt = nil
		rec.ResetTokenHash = nil
		rec.ResetTokenExpiresAt = nil
		rec.LastSentAt = &lastSentAt
		rec.SendCountWindow++
		rec.UpdatedAt = &updatedAt

		if err := s.repo.Update(txCtx, rec); err != nil {
			return false, err
		}

		var subject, htmlBody string
		if purpose == domain.OtpPurposeRegister {
			subject = "[Cinema Hub] Mã xác thực đăng ký tài khoản"
			htmlBody = s.renderer.RenderRegistrationOtp(recipientName, rawOTP, OTPExpiryMinutes)
		} else {
			subject = "[Cinema Hub] Mã OTP đặt lại mật khẩu"
			htmlBody = s.renderer.RenderPasswordResetOtp(recipientName, rawOTP, OTPExpiryMinutes)
		}
		plainFallback := fmt.Sprintf(
			"Mã OTP Cinema Hub của bạn là: %s (hiệu lực %d phút). Không chia sẻ mã này cho bất kỳ ai.",
			rawOTP, OTPExpiryMinutes,
		)

		masked := maskEmail(normalizedEmail)
		if s.mailSender != nil {
			if capChecker, ok := s.mailSender.(interface{ CanAccept() bool }); ok && !capChecker.CanAccept() {
				return false, domain.NewBusinessException("Hệ thống gửi email đang bận, vui lòng thử lại sau ít phút")
			}
			tx.AfterCommit(func() {
				if err := s.mailSender.SendHTMLEmail(normalizedEmail, subject, htmlBody, plainFallback); err != nil {
					s.log.Warn("Failed to enqueue OTP email after commit", "purpose", purpose, "email", masked, "error", err)
				}
			})
		}

		// Never log plaintext OTP, OTP hash, or email body.
		s.log.Info("OTP generated", "purpose", purpose, "email", masked)
		return true, nil
	})
}

// VerifyOTP validates a single-use OTP and commits failed-attempt increments / lockout
// even when rejecting with BusinessException (400) or TooManyRequestsException (429).
func (s *OTPService) VerifyOTP(ctx context.Context, email string, purpose domain.OtpPurpose, otp string) error {
	normalizedEmail, err := normalizeRequiredEmail(email)
	if err != nil {
		return err
	}
	now := s.now()

	return database.WithTxDecision(ctx, s.db, func(txCtx context.Context, _ *database.Tx) (bool, error) {
		rec, commit, err := s.validateOTPAttempt(txCtx, normalizedEmail, purpose, otp, now)
		if err != nil {
			return commit, err
		}
		usedAt := now
		updatedAt := now
		rec.UsedAt = &usedAt
		rec.OTPHash = nil
		rec.FailedAttempts = 0
		rec.UpdatedAt = &updatedAt
		if err := s.repo.Update(txCtx, rec); err != nil {
			return false, err
		}
		return true, nil
	})
}

// VerifyResetOTPAndIssueToken validates a RESET_PASSWORD OTP, commits failed-attempt/lockout
// state on failure, and returns a short-lived raw UUID v4 reset token (stored BCrypt-hashed) on success.
func (s *OTPService) VerifyResetOTPAndIssueToken(ctx context.Context, email, otp string) (string, error) {
	normalizedEmail, err := normalizeRequiredEmail(email)
	if err != nil {
		return "", err
	}
	now := s.now()
	var issuedToken string

	err = database.WithTxDecision(ctx, s.db, func(txCtx context.Context, _ *database.Tx) (bool, error) {
		rec, commit, err := s.validateOTPAttempt(txCtx, normalizedEmail, domain.OtpPurposeResetPassword, otp, now)
		if err != nil {
			return commit, err
		}

		rawResetToken, err := generateUUIDv4()
		if err != nil {
			return false, fmt.Errorf("generate reset token: %w", err)
		}
		tokenHash, err := s.encoder.Hash(rawResetToken)
		if err != nil {
			return false, fmt.Errorf("hash reset token: %w", err)
		}

		usedAt := now
		tokenExp := now.Add(ResetTokenExpiryMinutes * time.Minute)
		updatedAt := now
		rec.UsedAt = &usedAt
		rec.OTPHash = nil
		rec.FailedAttempts = 0
		rec.ResetTokenHash = &tokenHash
		rec.ResetTokenExpiresAt = &tokenExp
		rec.UpdatedAt = &updatedAt

		if err := s.repo.Update(txCtx, rec); err != nil {
			return false, err
		}
		issuedToken = rawResetToken
		return true, nil
	})
	if err != nil {
		return "", err
	}
	return issuedToken, nil
}

// ConsumeResetToken joins the caller's active transaction (via txOrDB) so downstream
// missing/disabled user errors roll back reset-token consumption atomically.
func (s *OTPService) ConsumeResetToken(ctx context.Context, email, resetToken string) error {
	normalizedEmail, err := normalizeRequiredEmail(email)
	if err != nil {
		return err
	}
	if strings.TrimSpace(resetToken) == "" {
		return domain.NewBusinessException("Reset token là bắt buộc")
	}

	rec, err := s.repo.FindWithLockByEmailAndPurpose(ctx, normalizedEmail, domain.OtpPurposeResetPassword)
	if err != nil {
		return err
	}
	if rec == nil {
		return domain.NewBusinessException("Phiên đặt lại mật khẩu không hợp lệ hoặc đã hết hạn")
	}

	now := s.now()
	if rec.ResetTokenHash == nil ||
		rec.ResetTokenExpiresAt == nil ||
		!rec.ResetTokenExpiresAt.After(now) ||
		!s.encoder.Verify(strings.TrimSpace(resetToken), *rec.ResetTokenHash) {
		return domain.NewBusinessException("Phiên đặt lại mật khẩu không hợp lệ hoặc đã hết hạn")
	}

	updatedAt := now
	rec.ResetTokenHash = nil
	rec.ResetTokenExpiresAt = nil
	rec.UpdatedAt = &updatedAt
	return s.repo.Update(ctx, rec)
}

// PurgeStaleOTPs matches @Scheduled(cron = "0 30 3 * * *") purgeExpiredEmailOtps.
func (s *OTPService) PurgeStaleOTPs(ctx context.Context) error {
	cutoff := s.now().Add(-24 * time.Hour)
	_, err := s.repo.PurgeStale(ctx, cutoff)
	return err
}

func (s *OTPService) validateOTPAttempt(
	ctx context.Context,
	normalizedEmail string,
	purpose domain.OtpPurpose,
	otp string,
	now time.Time,
) (*EmailOTP, bool, error) {
	if strings.TrimSpace(otp) == "" {
		return nil, false, domain.NewBusinessException("Vui lòng nhập mã OTP")
	}

	rec, err := s.repo.FindWithLockByEmailAndPurpose(ctx, normalizedEmail, purpose)
	if err != nil {
		return nil, false, err
	}
	if rec == nil {
		return nil, false, domain.NewBusinessException("Mã OTP không tồn tại hoặc đã hết hạn")
	}

	if rec.BlockedUntil != nil && rec.BlockedUntil.After(now) {
		waitMinutes := max(int64(1), int64(rec.BlockedUntil.Sub(now)/time.Minute)+1)
		return nil, false, domain.NewTooManyRequestsException(fmt.Sprintf(
			"Bạn đã nhập sai OTP quá %d lần. Tài khoản bị khóa xác thực OTP trong %d phút.",
			MaxFailedAttempts, waitMinutes,
		))
	}

	if rec.OTPHash == nil || rec.UsedAt != nil || rec.ExpiresAt == nil || !rec.ExpiresAt.After(now) {
		return nil, false, domain.NewBusinessException("Mã OTP đã hết hạn hoặc không còn hiệu lực. Vui lòng yêu cầu mã mới.")
	}

	if !s.encoder.Verify(strings.TrimSpace(otp), *rec.OTPHash) {
		nextAttempts := rec.FailedAttempts + 1
		updatedAt := now
		rec.FailedAttempts = nextAttempts
		rec.UpdatedAt = &updatedAt

		if nextAttempts >= MaxFailedAttempts {
			blockedUntil := now.Add(BlockDurationMinutes * time.Minute)
			rec.BlockedUntil = &blockedUntil
			rec.OTPHash = nil
			if err := s.repo.Update(ctx, rec); err != nil {
				return nil, false, err
			}
			// Commit lockout counter + blocked_until before returning 429!
			return nil, true, domain.NewTooManyRequestsException(fmt.Sprintf(
				"Bạn đã nhập sai OTP quá %d lần. Email bị khóa xác thực OTP trong %d phút.",
				MaxFailedAttempts, BlockDurationMinutes,
			))
		}

		if err := s.repo.Update(ctx, rec); err != nil {
			return nil, false, err
		}
		remaining := MaxFailedAttempts - nextAttempts
		// Commit failed_attempts increment before returning 400!
		return nil, true, domain.NewBusinessException(fmt.Sprintf(
			"Mã OTP không chính xác. Bạn còn %d lần thử.",
			remaining,
		))
	}

	return rec, true, nil
}

func (s *OTPService) loadOrCreateLocked(ctx context.Context, normalizedEmail string, purpose domain.OtpPurpose, now time.Time) (*EmailOTP, error) {
	// Insert-first avoids acquiring overlapping InnoDB gap locks on missing (email, purpose)
	// rows under REPEATABLE READ (which can deadlock with 1213 on concurrent first-time send-otp).
	id, err := s.repo.InsertInitial(ctx, normalizedEmail, purpose, now)
	if err != nil {
		if isMySQLDupEntry(err, "uq_email_otp_email_purpose") {
			existing, findErr := s.repo.FindWithLockByEmailAndPurpose(ctx, normalizedEmail, purpose)
			if findErr != nil {
				return nil, findErr
			}
			if existing != nil {
				return existing, nil
			}
		}
		return nil, err
	}

	createdAt := now
	updatedAt := now
	return &EmailOTP{
		ID:              id,
		Email:           normalizedEmail,
		Purpose:         purpose,
		FailedAttempts:  0,
		SendCountWindow: 0,
		CreatedAt:       &createdAt,
		UpdatedAt:       &updatedAt,
	}, nil
}

func normalizeRequiredEmail(email string) (string, error) {
	norm := normalizeEmail(email)
	if norm == "" {
		return "", domain.NewBusinessException("Email là bắt buộc")
	}
	return norm, nil
}

func generateSixDigitOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
