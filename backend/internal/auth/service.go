package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/httpx"
	"cinema-hub-backend-go/internal/security"
)

// Service mirrors com.ptit.movie.service.impl.AuthServiceImpl (all 14 endpoints + refresh purge cron).
type Service struct {
	db              *sql.DB
	userRepo        UserRepository
	refreshRepo     RefreshTokenRepository
	encoder         security.PasswordEncoder
	jwtSvc          *security.JWTService
	otpSvc          OTPManager
	googleVerifier  GoogleVerifier
	notifCreator    NotificationCreator
	requireEmailOTP bool
	now             func() time.Time
}

// ServiceOption customizes optional dependencies and test clocks.
type ServiceOption func(*Service)

// WithOTPService attaches OTPManager.
func WithOTPService(otp OTPManager) ServiceOption {
	return func(s *Service) {
		s.otpSvc = otp
	}
}

// WithGoogleVerifier attaches GoogleVerifier.
func WithGoogleVerifier(v GoogleVerifier) ServiceOption {
	return func(s *Service) {
		s.googleVerifier = v
	}
}

// WithNotificationCreator attaches best-effort NotificationCreator.
func WithNotificationCreator(nc NotificationCreator) ServiceOption {
	return func(s *Service) {
		s.notifCreator = nc
	}
}

// WithRequireEmailOTP toggles AUTH_REQUIRE_EMAIL_OTP enforcement on POST /auth/register.
func WithRequireEmailOTP(required bool) ServiceOption {
	return func(s *Service) {
		s.requireEmailOTP = required
	}
}

// WithServiceClock overrides time.Now for deterministic tests.
func WithServiceClock(now func() time.Time) ServiceOption {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

// NewService constructs an auth Service.
func NewService(
	db *sql.DB,
	userRepo UserRepository,
	refreshRepo RefreshTokenRepository,
	encoder security.PasswordEncoder,
	jwtSvc *security.JWTService,
	opts ...ServiceOption,
) *Service {
	svc := &Service{
		db:          db,
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		encoder:     encoder,
		jwtSvc:      jwtSvc,
		now:         time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

// RefreshCookieTTL returns the refresh cookie lifetime synchronized with jwtSvc.RefreshTTL().
func (s *Service) RefreshCookieTTL() time.Duration {
	if s.jwtSvc == nil {
		return 7 * 24 * time.Hour
	}
	return s.jwtSvc.RefreshTTL()
}

// Register handles POST /auth/register (blocked when AUTH_REQUIRE_EMAIL_OTP=true).
func (s *Service) Register(ctx context.Context, req RegisterRequest) error {
	if s.requireEmailOTP {
		return domain.NewBusinessException("Vui lòng xác thực email bằng mã OTP qua /auth/register/send-otp và /auth/register/verify")
	}
	if err := validateBCryptLen(req.Password); err != nil {
		return err
	}
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		return s.registerWithRole(txCtx, req.FullName, req.Email, req.Phone, req.Password, "ROLE_USER", "Default role not found: ROLE_USER", false)
	})
}

// SendRegistrationOTP handles POST /auth/register/send-otp.
// Deliberately executes outside any outer WithTx so OTPService.WithTxDecision commits independently.
func (s *Service) SendRegistrationOTP(ctx context.Context, req RegisterRequest) error {
	if err := validateBCryptLen(req.Password); err != nil {
		return err
	}
	normalizedEmail := normalizeEmail(req.Email)
	existsEmail, err := s.userRepo.ExistsByEmail(ctx, normalizedEmail)
	if err != nil {
		return err
	}
	if existsEmail {
		return domain.NewConflictException("Email đã được sử dụng")
	}
	normalizedPhone := normalizePhone(req.Phone)
	if normalizedPhone != "" {
		existsPhone, err := s.userRepo.ExistsByPhone(ctx, normalizedPhone)
		if err != nil {
			return err
		}
		if existsPhone {
			return domain.NewConflictException("Số điện thoại đã được sử dụng")
		}
	}
	if s.otpSvc == nil {
		return domain.NewBusinessException("Dịch vụ OTP chưa sẵn sàng")
	}
	return s.otpSvc.SendOTP(ctx, normalizedEmail, domain.OtpPurposeRegister, req.FullName)
}

// VerifyAndRegister handles POST /auth/register/verify.
// Runs otpSvc.VerifyOTP OUTSIDE any outer WithTx so failed OTP attempts and lockout commit
// before HTTP 400/429 responses are returned (avoiding Spring outer-tx rollback bug).
func (s *Service) VerifyAndRegister(ctx context.Context, req RegisterVerifyRequest) error {
	if s.otpSvc == nil {
		return domain.NewBusinessException("Dịch vụ OTP chưa sẵn sàng")
	}
	if err := validateBCryptLen(req.Password); err != nil {
		return err
	}

	normalizedEmail := normalizeEmail(req.Email)
	// Pre-check duplicates to minimize burning a valid OTP if email/phone was taken concurrently.
	existsEmail, err := s.userRepo.ExistsByEmail(ctx, normalizedEmail)
	if err != nil {
		return err
	}
	if existsEmail {
		return domain.NewConflictException("Email đã được sử dụng")
	}
	normalizedPhone := normalizePhone(req.Phone)
	if normalizedPhone != "" {
		existsPhone, err := s.userRepo.ExistsByPhone(ctx, normalizedPhone)
		if err != nil {
			return err
		}
		if existsPhone {
			return domain.NewConflictException("Số điện thoại đã được sử dụng")
		}
	}

	if err := s.otpSvc.VerifyOTP(ctx, normalizedEmail, domain.OtpPurposeRegister, req.OTP); err != nil {
		return err
	}

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		return s.registerWithRole(txCtx, req.FullName, normalizedEmail, req.Phone, req.Password, "ROLE_USER", "Default role not found: ROLE_USER", true)
	})
}

// RegisterStaff handles POST /auth/register-staff (ADMIN only, enforced at router middleware).
func (s *Service) RegisterStaff(ctx context.Context, req RegisterRequest) error {
	if err := validateBCryptLen(req.Password); err != nil {
		return err
	}
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		return s.registerWithRole(txCtx, req.FullName, req.Email, req.Phone, req.Password, "ROLE_STAFF", "Staff role not found: ROLE_STAFF", true)
	})
}

func (s *Service) registerWithRole(
	ctx context.Context,
	fullName, email, phone, rawPassword, roleSlug, roleMissingMessage string,
	markVerified bool,
) error {
	normalizedEmail := normalizeEmail(email)
	existsEmail, err := s.userRepo.ExistsByEmail(ctx, normalizedEmail)
	if err != nil {
		return err
	}
	if existsEmail {
		return domain.NewConflictException("Email đã được sử dụng")
	}

	var phonePtr *string
	if normalizedPhone := normalizePhone(phone); normalizedPhone != "" {
		existsPhone, err := s.userRepo.ExistsByPhone(ctx, normalizedPhone)
		if err != nil {
			return err
		}
		if existsPhone {
			return domain.NewConflictException("Số điện thoại đã được sử dụng")
		}
		phonePtr = &normalizedPhone
	}

	role, err := s.userRepo.FindRoleBySlug(ctx, roleSlug)
	if err != nil {
		return err
	}
	if role == nil {
		return domain.NewResourceNotFoundException(roleMissingMessage)
	}

	hash, err := s.encoder.Hash(rawPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	now := s.now()
	provider := "LOCAL"
	var verifiedAt *time.Time
	if markVerified {
		v := now
		verifiedAt = &v
	}

	user := &User{
		FullName:        strings.TrimSpace(fullName),
		Email:           normalizedEmail,
		Phone:           phonePtr,
		PasswordHash:    hash,
		IsActive:        true,
		AuthProvider:    &provider,
		EmailVerifiedAt: verifiedAt,
		CreatedAt:       &now,
		UpdatedAt:       &now,
	}

	userID, err := s.userRepo.CreateUserWithRole(ctx, user, role.ID)
	if err != nil {
		if isMySQLDupEntry(err, "UK6dotkott2kjsp8vw4d0m25fb7", "email") {
			return domain.NewConflictException("Email đã được sử dụng")
		}
		if isMySQLDupEntry(err, "UKdu5v5sr43g5bfnji4vb8hg5s3", "phone") {
			return domain.NewConflictException("Số điện thoại đã được sử dụng")
		}
		return err
	}

	if s.notifCreator != nil && roleSlug == "ROLE_USER" {
		s.notifCreator.CreateNotificationSafe(
			ctx,
			userID,
			"Chào mừng đến với Cinema Hub!",
			"Tài khoản của bạn đã sẵn sàng. Đặt vé ngay để trải nghiệm điện ảnh đỉnh cao và tích điểm thành viên.",
			domain.NotificationTypeSystem,
			map[string]any{"kind": "WELCOME"},
		)
	}
	return nil
}

// Login handles POST /auth/login checking email (404 ASCII) -> active (403) -> password (401).
func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	normalizedEmail := normalizeEmail(req.Email)
	var resp *LoginResponse

	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		user, err := s.userRepo.FindByEmailWithRoles(txCtx, normalizedEmail)
		if err != nil {
			return err
		}
		if user == nil {
			// Dummy BCrypt check to reduce timing differences between existing and missing emails.
			_ = s.encoder.Verify(req.Password, dummyBCryptHash)
			return domain.NewResourceNotFoundException("Email khong ton tai")
		}
		if !user.IsActive {
			_ = s.encoder.Verify(req.Password, dummyBCryptHash)
			return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}
		if !s.encoder.Verify(req.Password, user.PasswordHash) {
			return domain.NewInvalidCredentialsError("Email hoặc mật khẩu không đúng")
		}

		issued, err := s.issueTokensForUser(txCtx, user)
		if err != nil {
			return err
		}
		resp = issued
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// LoginWithGoogle handles POST /auth/google. JWKS HTTP verification runs outside DB tx.
func (s *Service) LoginWithGoogle(ctx context.Context, idToken string) (*LoginResponse, error) {
	if s.googleVerifier == nil {
		return nil, domain.NewBusinessException("Đăng nhập Google chưa được kích hoạt")
	}
	info, err := s.googleVerifier.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	var resp *LoginResponse
	err = database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		now := s.now()
		user, err := s.userRepo.FindByEmailWithRoles(txCtx, info.Email)
		if err != nil {
			return err
		}
		if user == nil {
			role, err := s.userRepo.FindRoleBySlug(txCtx, "ROLE_USER")
			if err != nil {
				return err
			}
			if role == nil {
				return domain.NewResourceNotFoundException("Default role not found: ROLE_USER")
			}

			randomPass, err := generateUUIDv4()
			if err != nil {
				return fmt.Errorf("generate oauth placeholder password: %w", err)
			}
			hash, err := s.encoder.Hash(randomPass)
			if err != nil {
				return fmt.Errorf("hash oauth placeholder password: %w", err)
			}

			provider := "GOOGLE"
			sub := info.Sub
			verifiedAt := now
			user = &User{
				FullName:        info.FullName,
				Email:           info.Email,
				PasswordHash:    hash,
				AvatarURL:       info.AvatarURL,
				IsActive:        true,
				AuthProvider:    &provider,
				ProviderID:      &sub,
				EmailVerifiedAt: &verifiedAt,
				CreatedAt:       &now,
				UpdatedAt:       &now,
				Roles:           []Role{*role},
			}
			userID, err := s.userRepo.CreateUserWithRole(txCtx, user, role.ID)
			if err != nil {
				if isMySQLDupEntry(err, "UK6dotkott2kjsp8vw4d0m25fb7", "email") {
					return domain.NewConflictException("Email đã được sử dụng")
				}
				return err
			}
			user.ID = userID
		} else {
			if !user.IsActive {
				return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
			}
			if user.ProviderID != nil && strings.TrimSpace(*user.ProviderID) != "" && *user.ProviderID != info.Sub {
				return domain.NewForbiddenException("Tài khoản đã được liên kết với một tài khoản Google khác")
			}
			needsUpdate := false
			// Pre-hijack protection: if an unverified LOCAL account is claimed via verified Google OAuth,
			// replace its password with a random secret so an attacker who pre-registered the email cannot log in.
			if user.EmailVerifiedAt == nil && (user.AuthProvider == nil || strings.EqualFold(*user.AuthProvider, "LOCAL")) {
				if hasElevatedRole(user.Roles) {
					return domain.NewForbiddenException("Không thể tự động liên kết Google cho tài khoản quản trị chưa xác thực")
				}
				randomSecret, genErr := generateUUIDv4()
				if genErr != nil {
					return genErr
				}
				newHash, hashErr := s.encoder.Hash(randomSecret)
				if hashErr != nil {
					return hashErr
				}
				if err := s.userRepo.UpdatePassword(txCtx, user.ID, newHash, nil, now); err != nil {
					return err
				}
				if _, err := s.refreshRepo.RevokeAllByUserID(txCtx, user.ID); err != nil {
					return err
				}
				provider := "GOOGLE"
				user.AuthProvider = &provider
				user.PasswordHash = newHash
				needsUpdate = true
			}
			if user.EmailVerifiedAt == nil {
				v := now
				user.EmailVerifiedAt = &v
				needsUpdate = true
			}
			if user.ProviderID == nil || strings.TrimSpace(*user.ProviderID) == "" {
				sub := info.Sub
				user.ProviderID = &sub
				needsUpdate = true
			}
			if user.AuthProvider == nil || strings.TrimSpace(*user.AuthProvider) == "" {
				provider := "GOOGLE"
				user.AuthProvider = &provider
				needsUpdate = true
			}
			if (user.AvatarURL == nil || strings.TrimSpace(*user.AvatarURL) == "") &&
				info.AvatarURL != nil && strings.TrimSpace(*info.AvatarURL) != "" {
				pic := *info.AvatarURL
				user.AvatarURL = &pic
				needsUpdate = true
			}
			if needsUpdate {
				updatedAt := now
				user.UpdatedAt = &updatedAt
				if err := s.userRepo.UpdateGoogleLink(txCtx, user); err != nil {
					return err
				}
			}
		}

		issued, err := s.issueTokensForUser(txCtx, user)
		if err != nil {
			return err
		}
		resp = issued
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *Service) issueTokensForUser(ctx context.Context, user *User) (*LoginResponse, error) {
	now := s.now()
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID, now, now); err != nil {
		return nil, err
	}
	lastLogin := now
	updatedAt := now
	user.LastLoginAt = &lastLogin
	user.UpdatedAt = &updatedAt

	accessToken, err := s.jwtSvc.GenerateAccessToken(user.Email)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}
	refreshTokenStr, err := s.jwtSvc.GenerateRefreshToken(user.Email)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	rt := &RefreshToken{
		UserID:     user.ID,
		Token:      refreshTokenStr,
		ExpiryDate: now.Add(s.jwtSvc.RefreshTTL()),
		IsRevoked:  false,
		CreatedAt:  &now,
	}
	if _, err := s.refreshRepo.Create(ctx, rt); err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		User:         mapToUserResponse(user),
	}, nil
}

// RefreshToken handles POST /auth/refresh (token rotation under FOR UPDATE lock).
// Deliberately does NOT update users.last_login_at (matching AuthServiceImpl.java:255-292).
func (s *Service) RefreshToken(ctx context.Context, token string) (*LoginResponse, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return nil, domain.NewBusinessException("Refresh token is required")
	}
	if _, err := s.jwtSvc.ParseRefreshToken(trimmed); err != nil {
		return nil, domain.NewBusinessException("Invalid refresh token")
	}

	var resp *LoginResponse
	err := database.WithTxDecision(ctx, s.db, func(txCtx context.Context, _ *database.Tx) (bool, error) {
		rt, err := s.refreshRepo.FindWithLockByToken(txCtx, trimmed)
		if err != nil {
			return false, err
		}
		if rt == nil {
			return false, domain.NewResourceNotFoundException("Refresh token not found")
		}

		now := s.now()
		if rt.IsRevoked {
			// Reuse detection: MUST commit RevokeAllByUserID even while rejecting the replayed token.
			if _, revErr := s.refreshRepo.RevokeAllByUserID(txCtx, rt.UserID); revErr != nil {
				return false, revErr
			}
			return true, domain.NewBusinessException("Refresh token is expired or revoked")
		}
		if rt.ExpiryDate.Before(now) {
			return false, domain.NewBusinessException("Refresh token is expired or revoked")
		}

		user, err := s.userRepo.FindByIDWithRoles(txCtx, rt.UserID)
		if err != nil {
			return false, err
		}
		if user == nil {
			return false, domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", rt.UserID))
		}
		if !user.IsActive {
			return false, domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}

		if err := s.refreshRepo.RevokeByID(txCtx, rt.ID); err != nil {
			return false, err
		}

		newAccessToken, err := s.jwtSvc.GenerateAccessToken(user.Email)
		if err != nil {
			return false, fmt.Errorf("generate rotated access token: %w", err)
		}
		newRefreshTokenStr, err := s.jwtSvc.GenerateRefreshToken(user.Email)
		if err != nil {
			return false, fmt.Errorf("generate rotated refresh token: %w", err)
		}

		newRT := &RefreshToken{
			UserID:     user.ID,
			Token:      newRefreshTokenStr,
			ExpiryDate: now.Add(s.jwtSvc.RefreshTTL()),
			IsRevoked:  false,
			CreatedAt:  &now,
		}
		if _, err := s.refreshRepo.Create(txCtx, newRT); err != nil {
			return false, err
		}

		resp = &LoginResponse{
			AccessToken:  newAccessToken,
			RefreshToken: newRefreshTokenStr,
			User:         mapToUserResponse(user),
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Logout handles POST /auth/logout idempotently.
func (s *Service) Logout(ctx context.Context, token string) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return nil
	}
	return s.refreshRepo.RevokeByToken(ctx, trimmed)
}

// GetCurrentUser handles GET /auth/me.
func (s *Service) GetCurrentUser(ctx context.Context, userID int64) (*UserResponse, error) {
	user, err := s.userRepo.FindByIDWithRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", userID))
	}
	res := mapToUserResponse(user)
	return &res, nil
}

// UpdateProfile handles PUT /auth/me with tri-state phone (nil preserves, blank clears to SQL NULL).
func (s *Service) UpdateProfile(ctx context.Context, userID int64, req UpdateProfileRequest) (*UserResponse, error) {
	var resp *UserResponse
	err := database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		user, err := s.userRepo.FindByIDWithRoles(txCtx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", userID))
		}
		if !user.IsActive {
			return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}

		fullName := strings.TrimSpace(req.FullName)
		phoneToSave := user.Phone
		if req.Phone != nil {
			normalizedPhone := normalizePhone(*req.Phone)
			if normalizedPhone != "" {
				exists, err := s.userRepo.ExistsByPhoneAndIDNot(txCtx, normalizedPhone, userID)
				if err != nil {
					return err
				}
				if exists {
					return domain.NewConflictException("Số điện thoại đã được sử dụng")
				}
				phoneToSave = &normalizedPhone
			} else {
				phoneToSave = nil
			}
		}

		now := s.now()
		if err := s.userRepo.UpdateProfile(txCtx, userID, fullName, phoneToSave, now); err != nil {
			if isMySQLDupEntry(err, "UKdu5v5sr43g5bfnji4vb8hg5s3", "phone") {
				return domain.NewConflictException("Số điện thoại đã được sử dụng")
			}
			return err
		}

		user.FullName = fullName
		user.Phone = phoneToSave
		user.UpdatedAt = &now
		res := mapToUserResponse(user)
		resp = &res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ChangePassword handles POST /auth/change-password and revokes all refresh tokens on success.
func (s *Service) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	if err := validateBCryptLen(newPassword); err != nil {
		return err
	}
	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		user, err := s.userRepo.FindByIDWithRoles(txCtx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException(fmt.Sprintf("User not found: %d", userID))
		}
		if !user.IsActive {
			return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}

		if !s.encoder.Verify(oldPassword, user.PasswordHash) {
			// httpx.WriteError maps this to HTTP 401 INVALID_CREDENTIALS ("Email hoặc mật khẩu không đúng").
			return domain.NewInvalidCredentialsError("Mat khau hien tai khong dung")
		}
		if s.encoder.Verify(newPassword, user.PasswordHash) {
			return domain.NewBusinessException("Mat khau moi phai khac mat khau hien tai")
		}

		hash, err := s.encoder.Hash(newPassword)
		if err != nil {
			return fmt.Errorf("hash new password: %w", err)
		}

		if err := s.userRepo.UpdatePassword(txCtx, userID, hash, nil, s.now()); err != nil {
			return err
		}
		_, err = s.refreshRepo.RevokeAllByUserID(txCtx, userID)
		return err
	})
}

// RequestPasswordResetOTP handles POST /auth/forgot-password (silent anti-enumeration for unknown/inactive).
// Deliberately runs outside any outer WithTx so OTP rate-limit/block state commits independently.
func (s *Service) RequestPasswordResetOTP(ctx context.Context, email string) error {
	if s.otpSvc == nil {
		return domain.NewBusinessException("Dịch vụ OTP chưa sẵn sàng")
	}
	normalizedEmail := normalizeEmail(email)
	user, err := s.userRepo.FindByEmailWithRoles(ctx, normalizedEmail)
	if err != nil {
		return err
	}
	if user != nil && user.IsActive {
		if err := s.otpSvc.SendOTP(ctx, normalizedEmail, domain.OtpPurposeResetPassword, user.FullName); err != nil {
			// Anti-enumeration: never expose per-email 429 rate-limit/cooldown errors to callers.
			var rateErr *domain.TooManyRequestsException
			if errors.As(err, &rateErr) {
				slog.Warn("Suppressed password reset OTP rate-limit error for anti-enumeration", "email", maskEmail(normalizedEmail))
				return nil
			}
			return err
		}
	}
	return nil
}

// VerifyPasswordResetOTP handles POST /auth/forgot-password/verify-otp.
func (s *Service) VerifyPasswordResetOTP(ctx context.Context, email, otp string) (string, error) {
	if s.otpSvc == nil {
		return "", domain.NewBusinessException("Dịch vụ OTP chưa sẵn sàng")
	}
	return s.otpSvc.VerifyResetOTPAndIssueToken(ctx, email, otp)
}

// ResetPassword handles POST /auth/reset-password atomically (reset-token consumption rolls back on 404/403).
func (s *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	if s.otpSvc == nil {
		return domain.NewBusinessException("Dịch vụ OTP chưa sẵn sàng")
	}
	// Check password length BEFORE consuming the reset token so user can retry cleanly.
	if err := validateBCryptLen(req.NewPassword); err != nil {
		return err
	}
	normalizedEmail := normalizeEmail(req.Email)

	return database.WithTx(ctx, s.db, func(txCtx context.Context, _ *database.Tx) error {
		if err := s.otpSvc.ConsumeResetToken(txCtx, normalizedEmail, req.ResetToken); err != nil {
			return err
		}

		user, err := s.userRepo.FindByEmailWithRoles(txCtx, normalizedEmail)
		if err != nil {
			return err
		}
		if user == nil {
			return domain.NewResourceNotFoundException("Không tìm thấy tài khoản")
		}
		if !user.IsActive {
			return domain.NewAccountDisabledError("Tài khoản đã bị vô hiệu hóa")
		}

		hash, err := s.encoder.Hash(req.NewPassword)
		if err != nil {
			return fmt.Errorf("hash reset password: %w", err)
		}

		now := s.now()
		if err := s.userRepo.UpdatePassword(txCtx, user.ID, hash, &now, now); err != nil {
			return err
		}
		if _, err := s.refreshRepo.RevokeAllByUserID(txCtx, user.ID); err != nil {
			return err
		}

		if s.notifCreator != nil {
			s.notifCreator.CreateNotificationSafe(
				txCtx,
				user.ID,
				"Đặt lại mật khẩu thành công",
				"Mật khẩu tài khoản Cinema Hub của bạn vừa được thay đổi thành công.",
				domain.NotificationTypeSystem,
				map[string]any{"kind": "PASSWORD_RESET"},
			)
		}
		return nil
	})
}

// PurgeExpiredAndRevokedTokens matches @Scheduled(cron = "0 0 3 * * *") purgeExpiredRefreshTokens.
func (s *Service) PurgeExpiredAndRevokedTokens(ctx context.Context) error {
	now := s.now()
	_, err := s.refreshRepo.DeleteExpiredOrOldRevoked(ctx, now, now.Add(-7*24*time.Hour))
	return err
}

// dummyBCryptHash is a valid cost-10 BCrypt hash used to equalize login timing on missing/disabled users.
const dummyBCryptHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func mapToUserResponse(user *User) UserResponse {
	primary := resolvePrimaryRole(user.Roles)
	var (
		roleID   *int32
		roleSlug *string
	)
	if primary != nil {
		id := primary.ID
		slug := primary.Slug
		roleID = &id
		roleSlug = &slug
	}
	var dob *string
	if user.DateOfBirth != nil {
		s := user.DateOfBirth.Format("2006-01-02")
		dob = &s
	}
	return UserResponse{
		ID:              user.ID,
		Email:           user.Email,
		Phone:           user.Phone,
		FullName:        user.FullName,
		AvatarURL:       user.AvatarURL,
		DateOfBirth:     dob,
		Gender:          user.Gender,
		RoleID:          roleID,
		IsActive:        user.IsActive,
		EmailVerifiedAt: formatTimePtr(user.EmailVerifiedAt),
		LastLoginAt:     formatTimePtr(user.LastLoginAt),
		CreatedAt:       formatTimePtr(user.CreatedAt),
		UpdatedAt:       formatTimePtr(user.UpdatedAt),
		Role:            roleSlug,
	}
}

func resolvePrimaryRole(roles []Role) *Role {
	if len(roles) == 0 {
		return nil
	}
	for i := range roles {
		if strings.EqualFold(roles[i].Slug, "ROLE_ADMIN") {
			return &roles[i]
		}
	}
	for i := range roles {
		if strings.EqualFold(roles[i].Slug, "ROLE_STAFF") {
			return &roles[i]
		}
	}
	return &roles[0]
}

func hasElevatedRole(roles []Role) bool {
	for _, r := range roles {
		if strings.EqualFold(r.Slug, "ROLE_ADMIN") || strings.EqualFold(r.Slug, "ROLE_STAFF") {
			return true
		}
	}
	return false
}

func resolvePrimaryRoleSlug(roles []Role) *string {
	primary := resolvePrimaryRole(roles)
	if primary == nil {
		return nil
	}
	slug := primary.Slug
	return &slug
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTimestamp(*t)
	return &s
}
