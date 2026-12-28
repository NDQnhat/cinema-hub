package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type recordingMailSender struct {
	calls  []sentMail
	events *[]string
	err    error
}

type sentMail struct {
	to      string
	subject string
	html    string
	plain   string
}

func (m *recordingMailSender) SendHTMLEmail(toEmail, subject, htmlBody, plainFallback string) error {
	if m.events != nil {
		*m.events = append(*m.events, "after-commit-email")
	}
	m.calls = append(m.calls, sentMail{to: toEmail, subject: subject, html: htmlBody, plain: plainFallback})
	return m.err
}

var otpSixDigitsRe = regexp.MustCompile(`\b[0-9]{6}\b`)

type eventEmailOTPRepo struct {
	inner  EmailOTPRepository
	events *[]string
}

func (r *eventEmailOTPRepo) FindWithLockByEmailAndPurpose(ctx context.Context, email string, purpose domain.OtpPurpose) (*EmailOTP, error) {
	return r.inner.FindWithLockByEmailAndPurpose(ctx, email, purpose)
}
func (r *eventEmailOTPRepo) InsertInitial(ctx context.Context, email string, purpose domain.OtpPurpose, now time.Time) (int64, error) {
	return r.inner.InsertInitial(ctx, email, purpose, now)
}
func (r *eventEmailOTPRepo) Update(ctx context.Context, otp *EmailOTP) error {
	if r.events != nil {
		*r.events = append(*r.events, "sql-update")
	}
	return r.inner.Update(ctx, otp)
}
func (r *eventEmailOTPRepo) PurgeStale(ctx context.Context, cutoff time.Time) (int64, error) {
	return r.inner.PurgeStale(ctx, cutoff)
}

func otpColumns() []string {
	return []string{
		"id", "email", "purpose", "otp_hash", "expires_at", "reset_token_hash", "reset_token_expires_at",
		"failed_attempts", "blocked_until", "send_count_window", "window_start_at", "last_sent_at",
		"used_at", "created_at", "updated_at",
	}
}

func TestOTPServiceSendOTPAfterCommitAndNoPlaintextLog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	var events []string
	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	mailRec := &recordingMailSender{events: &events}
	repo := &eventEmailOTPRepo{inner: NewSQLEmailOTPRepository(db), events: &events}
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	svc := NewOTPService(db, repo, enc, mailRec, log, WithOTPClock(func() time.Time { return now }))

	mock.ExpectBegin()
	// Insert-first avoids InnoDB gap-lock deadlocks (1213) on missing (email, purpose) rows.
	// Simulate concurrent 1062 duplicate entry race followed by locking SELECT.
	mock.ExpectExec("INSERT INTO email_otps").
		WithArgs("alice@example.com", "REGISTER", now, now).
		WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email_otps.uq_email_otp_email_purpose'"})
	mock.ExpectQuery("SELECT id, email, purpose.*FROM email_otps.*FOR UPDATE").
		WithArgs("alice@example.com", "REGISTER").
		WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
			int64(7), "alice@example.com", "REGISTER", nil, nil, nil, nil,
			0, nil, 0, nil, nil, nil, now, now,
		))
	mock.ExpectExec("UPDATE email_otps").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := svc.SendOTP(context.Background(), "  Alice@Example.com ", domain.OtpPurposeRegister, "Alice"); err != nil {
		t.Fatalf("SendOTP failed: %v", err)
	}
	if len(events) != 2 || events[0] != "sql-update" || events[1] != "after-commit-email" {
		t.Fatalf("expected [sql-update after-commit-email], got %v", events)
	}
	if len(mailRec.calls) != 1 || mailRec.calls[0].to != "alice@example.com" {
		t.Fatalf("unexpected mail calls: %+v", mailRec.calls)
	}
	rawOTP := otpSixDigitsRe.FindString(mailRec.calls[0].plain)
	if rawOTP == "" {
		t.Fatalf("expected 6-digit OTP in email plain fallback, got %q", mailRec.calls[0].plain)
	}
	logs := logBuf.String()
	if strings.Contains(logs, rawOTP) || strings.Contains(logs, "$2a$") {
		t.Fatalf("plaintext OTP or hash leaked to logs: %s", logs)
	}
	if !strings.Contains(logs, "a***@example.com") {
		t.Fatalf("expected masked email in logs, got: %s", logs)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestOTPServiceSendOTPRateLimitsAndLockoutRollback(t *testing.T) {
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

	t.Run("blocked_returns_429_and_rolls_back", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mailRec := &recordingMailSender{}
		svc := NewOTPService(db, NewSQLEmailOTPRepository(db), security.NewBCryptEncoder(bcrypt.MinCost), mailRec, nil,
			WithOTPClock(func() time.Time { return now }))

		blocked := now.Add(10 * time.Minute)
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO email_otps").
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email_otps.uq_email_otp_email_purpose'"})
		mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
			WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
				int64(1), "u@example.com", "REGISTER", nil, nil, nil, nil,
				5, blocked, 1, now.Add(-5*time.Minute), now.Add(-5*time.Minute), nil, now, now,
			))
		mock.ExpectRollback()

		err := svc.SendOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "U")
		var tmr *domain.TooManyRequestsException
		if !errors.As(err, &tmr) {
			t.Fatalf("expected TooManyRequestsException, got %v", err)
		}
		if len(mailRec.calls) != 0 {
			t.Fatal("email must not be sent when blocked")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("cooldown_60s_returns_429", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mailRec := &recordingMailSender{}
		svc := NewOTPService(db, NewSQLEmailOTPRepository(db), security.NewBCryptEncoder(bcrypt.MinCost), mailRec, nil,
			WithOTPClock(func() time.Time { return now }))

		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO email_otps").
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email_otps.uq_email_otp_email_purpose'"})
		mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
			WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
				int64(1), "u@example.com", "REGISTER", nil, nil, nil, nil,
				0, nil, 1, now.Add(-30*time.Second), now.Add(-30*time.Second), nil, now, now,
			))
		mock.ExpectRollback()

		err := svc.SendOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "U")
		var tmr *domain.TooManyRequestsException
		if !errors.As(err, &tmr) || !strings.Contains(tmr.Message, "giây") {
			t.Fatalf("expected cooldown TooManyRequestsException, got %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("five_sends_per_hour_cap_and_window_reset", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mailRec := &recordingMailSender{}
		svc := NewOTPService(db, NewSQLEmailOTPRepository(db), security.NewBCryptEncoder(bcrypt.MinCost), mailRec, nil,
			WithOTPClock(func() time.Time { return now }))

		// Within 1h window with count=5 -> 429.
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO email_otps").
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email_otps.uq_email_otp_email_purpose'"})
		mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
			WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
				int64(1), "u@example.com", "REGISTER", nil, nil, nil, nil,
				0, nil, 5, now.Add(-30*time.Minute), now.Add(-2*time.Minute), nil, now, now,
			))
		mock.ExpectRollback()

		err := svc.SendOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "U")
		var tmr *domain.TooManyRequestsException
		if !errors.As(err, &tmr) || !strings.Contains(tmr.Message, "5 lần trong 1 giờ") {
			t.Fatalf("expected hourly limit TooManyRequestsException, got %v", err)
		}

		// After 1h window elapsed -> resets count to 1 and commits + sends.
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO email_otps").
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email_otps.uq_email_otp_email_purpose'"})
		mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
			WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
				int64(1), "u@example.com", "REGISTER", nil, nil, nil, nil,
				0, nil, 5, now.Add(-61*time.Minute), now.Add(-2*time.Minute), nil, now, now,
			))
		mock.ExpectExec("UPDATE email_otps").
			WithArgs(sqlmock.AnyArg(), now.Add(5*time.Minute), nil, nil, 0, nil, 1, now, now, nil, now, int64(1)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := svc.SendOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "U"); err != nil {
			t.Fatalf("expected send after window rollover to succeed: %v", err)
		}
		if len(mailRec.calls) != 1 {
			t.Fatalf("expected 1 email sent, got %d", len(mailRec.calls))
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

func TestOTPServiceVerifyCommitsFailedAttemptsAnd15MinLockout(t *testing.T) {
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	goodHash, _ := enc.Hash("123456")

	// Attempts 1..4 commit failed_attempts increment and return 400.
	for attempt := 0; attempt < 4; attempt++ {
		db, mock, _ := sqlmock.New()
		svc := NewOTPService(db, NewSQLEmailOTPRepository(db), enc, nil, nil, WithOTPClock(func() time.Time { return now }))

		mock.ExpectBegin()
		mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
			WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
				int64(9), "u@example.com", "REGISTER", goodHash, now.Add(4*time.Minute), nil, nil,
				attempt, nil, 1, now, now, nil, now, now,
			))
		mock.ExpectExec("UPDATE email_otps").
			WithArgs(goodHash, now.Add(4*time.Minute), nil, nil, attempt+1, nil, 1, now, now, nil, now, int64(9)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		// CRITICAL: must COMMIT even when returning 400 BusinessException!
		mock.ExpectCommit()

		err := svc.VerifyOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "999999")
		var biz *domain.BusinessException
		if !errors.As(err, &biz) {
			t.Fatalf("attempt %d: expected BusinessException, got %v", attempt+1, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("attempt %d: unmet expectations (failed counter must commit): %v", attempt+1, err)
		}
		_ = db.Close()
	}

	// Attempt 5 commits failed_attempts=5, blocked_until=now+15m, otp_hash=NULL and returns 429!
	db, mock, _ := sqlmock.New()
	defer db.Close()
	svc := NewOTPService(db, NewSQLEmailOTPRepository(db), enc, nil, nil, WithOTPClock(func() time.Time { return now }))

	mock.ExpectBegin()
	mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
		WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
			int64(9), "u@example.com", "REGISTER", goodHash, now.Add(4*time.Minute), nil, nil,
			4, nil, 1, now, now, nil, now, now,
		))
	mock.ExpectExec("UPDATE email_otps").
		WithArgs(nil, now.Add(4*time.Minute), nil, nil, 5, now.Add(15*time.Minute), 1, now, now, nil, now, int64(9)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := svc.VerifyOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, "999999")
	var tmr *domain.TooManyRequestsException
	if !errors.As(err, &tmr) || !strings.Contains(tmr.Message, "15 phút") {
		t.Fatalf("attempt 5: expected 15-minute TooManyRequestsException, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("attempt 5: unmet expectations: %v", err)
	}
}

func TestOTPServiceVerifyResetAndConsumeTokenJoinsOuterTx(t *testing.T) {
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	otpHash, _ := enc.Hash("654321")

	var logBuf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	db, mock, _ := sqlmock.New()
	defer db.Close()
	svc := NewOTPService(db, NewSQLEmailOTPRepository(db), enc, nil, log, WithOTPClock(func() time.Time { return now }))

	// Issue reset token (commits used_at, clears otp_hash, sets reset_token_hash + 10m expiry).
	mock.ExpectBegin()
	mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
		WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
			int64(11), "u@example.com", "RESET_PASSWORD", otpHash, now.Add(3*time.Minute), nil, nil,
			0, nil, 1, now, now, nil, now, now,
		))
	mock.ExpectExec("UPDATE email_otps").
		WithArgs(nil, now.Add(3*time.Minute), sqlmock.AnyArg(), now.Add(10*time.Minute), 0, nil, 1, now, now, now, now, int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	resetToken, err := svc.VerifyResetOTPAndIssueToken(context.Background(), "u@example.com", "654321")
	if err != nil {
		t.Fatalf("VerifyResetOTPAndIssueToken failed: %v", err)
	}
	if len(resetToken) != 36 || strings.Contains(logBuf.String(), resetToken) {
		t.Fatalf("invalid or logged reset token: len=%d", len(resetToken))
	}

	// ConsumeResetToken joins caller's active WithTx (only one Begin/Commit!).
	resetHash, _ := enc.Hash(resetToken)
	mock.ExpectBegin()
	mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
		WithArgs("u@example.com", "RESET_PASSWORD").
		WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
			int64(11), "u@example.com", "RESET_PASSWORD", nil, nil, resetHash, now.Add(9*time.Minute),
			0, nil, 1, now, now, now, now, now,
		))
	mock.ExpectExec("UPDATE email_otps").
		WithArgs(nil, nil, nil, nil, 0, nil, 1, now, now, now, now, int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = database.WithTx(context.Background(), db, func(txCtx context.Context, _ *database.Tx) error {
		return svc.ConsumeResetToken(txCtx, "u@example.com", resetToken)
	})
	if err != nil {
		t.Fatalf("ConsumeResetToken failed: %v", err)
	}

	// Expired/wrong/blank reset token errors.
	if err := svc.ConsumeResetToken(context.Background(), "u@example.com", "  "); err == nil {
		t.Fatal("expected error for blank reset token")
	}
	mock.ExpectQuery("FROM email_otps.*FOR UPDATE").
		WillReturnRows(sqlmock.NewRows(otpColumns()).AddRow(
			int64(11), "u@example.com", "RESET_PASSWORD", nil, nil, resetHash, now.Add(-1*time.Second),
			0, nil, 1, now, now, now, now, now,
		))
	if err := svc.ConsumeResetToken(context.Background(), "u@example.com", resetToken); err == nil {
		t.Fatal("expected error for expired reset token")
	}

	// PurgeStaleOTPs uses now - 24h x3.
	cutoff := now.Add(-24 * time.Hour)
	mock.ExpectExec("DELETE FROM email_otps").
		WithArgs(cutoff, cutoff, cutoff).
		WillReturnResult(sqlmock.NewResult(0, 4))
	if err := svc.PurgeStaleOTPs(context.Background()); err != nil {
		t.Fatalf("PurgeStaleOTPs failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestOTPServiceVerifyExpiredAndUsedAndMissing(t *testing.T) {
	now := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	otpHash, _ := enc.Hash("123456")

	cases := []struct {
		name string
		rows *sqlmock.Rows
		otp  string
		want string
	}{
		{"blank_otp", sqlmock.NewRows(otpColumns()), "  ", "Vui lòng nhập mã OTP"},
		{"missing_row", sqlmock.NewRows(otpColumns()), "123456", "không tồn tại"},
		{"expired", sqlmock.NewRows(otpColumns()).AddRow(int64(1), "u@example.com", "REGISTER", otpHash, now.Add(-time.Second), nil, nil, 0, nil, 1, now, now, nil, now, now), "123456", "đã hết hạn"},
		{"used", sqlmock.NewRows(otpColumns()).AddRow(int64(1), "u@example.com", "REGISTER", otpHash, now.Add(time.Minute), nil, nil, 0, nil, 1, now, now, now, now, now), "123456", "không còn hiệu lực"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, _ := sqlmock.New()
			defer db.Close()
			svc := NewOTPService(db, NewSQLEmailOTPRepository(db), enc, nil, nil, WithOTPClock(func() time.Time { return now }))
			mock.ExpectBegin()
			if tc.name != "blank_otp" {
				mock.ExpectQuery("FROM email_otps.*FOR UPDATE").WillReturnRows(tc.rows)
			}
			mock.ExpectRollback()
			err := svc.VerifyOTP(context.Background(), "u@example.com", domain.OtpPurposeRegister, tc.otp)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got err=%v, want substring %q", err, tc.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet expectations: %v", err)
			}
		})
	}
}
