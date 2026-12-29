package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func userRoleColumns() []string {
	return []string{
		"id", "email", "phone", "password_hash", "full_name", "avatar_url",
		"date_of_birth", "gender", "is_active",
		"email_verified_at", "auth_provider", "provider_id",
		"last_login_at", "created_at", "updated_at",
		"role_id", "role_name", "role_slug",
	}
}

func TestSQLUserRepositoryQueriesAndBIT1AndRoleOrder(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	repo := NewSQLUserRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	dob := time.Date(1999, 5, 20, 0, 0, 0, 0, time.UTC)

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE email = \?\)`).
		WithArgs("a@b.com").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if ok, err := repo.ExistsByEmail(ctx, "a@b.com"); err != nil || !ok {
		t.Fatalf("ExistsByEmail = (%v, %v)", ok, err)
	}

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE phone = \?\)`).
		WithArgs("0912345678").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	if ok, err := repo.ExistsByPhone(ctx, "0912345678"); err != nil || ok {
		t.Fatalf("ExistsByPhone = (%v, %v)", ok, err)
	}

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM users WHERE phone = \? AND id <> \?\)`).
		WithArgs("0912345678", int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	if ok, err := repo.ExistsByPhoneAndIDNot(ctx, "0912345678", 5); err != nil || !ok {
		t.Fatalf("ExistsByPhoneAndIDNot = (%v, %v)", ok, err)
	}

	// Verify BIT(1) projection and ORDER BY r.id ASC + role dedup + Gender mapping + is_active=false.
	mock.ExpectQuery(`COALESCE\(u\.is_active = b'1', 0\).*ORDER BY r\.id ASC`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows(userRoleColumns()).
			AddRow(int64(42), "alice@example.com", "0912345678", "hash", "Alice", "https://img", dob, "female", false, now, "LOCAL", nil, now, now, now, int32(2), "User", "ROLE_USER").
			AddRow(int64(42), "alice@example.com", "0912345678", "hash", "Alice", "https://img", dob, "female", false, now, "LOCAL", nil, now, now, now, int32(2), "User", "ROLE_USER").
			AddRow(int64(42), "alice@example.com", "0912345678", "hash", "Alice", "https://img", dob, "female", false, now, "LOCAL", nil, now, now, now, int32(3), "Staff", "ROLE_STAFF"))

	u, err := repo.FindByEmailWithRoles(ctx, "alice@example.com")
	if err != nil || u == nil {
		t.Fatalf("FindByEmailWithRoles = (%+v, %v)", u, err)
	}
	if u.IsActive {
		t.Fatal("expected IsActive=false")
	}
	if u.Gender == nil || *u.Gender != domain.GenderFemale {
		t.Fatalf("expected GenderFemale, got %v", u.Gender)
	}
	if len(u.Roles) != 2 || u.Roles[0].ID != 2 || u.Roles[1].ID != 3 {
		t.Fatalf("expected 2 deduplicated ordered roles, got %+v", u.Roles)
	}

	mock.ExpectQuery(`WHERE u\.id = \?`).
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows(userRoleColumns()))
	missing, err := repo.FindByIDWithRoles(ctx, 99)
	if err != nil || missing != nil {
		t.Fatalf("expected (nil, nil), got (%+v, %v)", missing, err)
	}

	mock.ExpectQuery(`SELECT id, name, slug, description FROM roles WHERE slug = \?`).
		WithArgs("ROLE_USER").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug", "description"}).AddRow(int32(1), "User", "ROLE_USER", "desc"))
	role, err := repo.FindRoleBySlug(ctx, "ROLE_USER")
	if err != nil || role == nil || role.Slug != "ROLE_USER" {
		t.Fatalf("FindRoleBySlug = (%+v, %v)", role, err)
	}

	provider := "LOCAL"
	mock.ExpectExec(`INSERT INTO users`).WillReturnResult(sqlmock.NewResult(101, 1))
	mock.ExpectExec(`INSERT INTO user_roles`).WithArgs(int64(101), int32(1)).WillReturnResult(sqlmock.NewResult(1, 1))
	uid, err := repo.CreateUserWithRole(ctx, &User{Email: "n@b.com", PasswordHash: "h", FullName: "N", AuthProvider: &provider, CreatedAt: &now, UpdatedAt: &now}, 1)
	if err != nil || uid != 101 {
		t.Fatalf("CreateUserWithRole = (%d, %v)", uid, err)
	}

	mock.ExpectExec(`UPDATE users SET last_login_at = \?, updated_at = \? WHERE id = \?`).
		WithArgs(now, now, int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateLastLogin(ctx, 101, now, now); err != nil {
		t.Fatalf("UpdateLastLogin: %v", err)
	}

	mock.ExpectExec(`UPDATE users SET full_name = \?, phone = \?, updated_at = \? WHERE id = \?`).
		WithArgs("New Name", nil, now, int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateProfile(ctx, 101, "New Name", nil, now); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}

	mock.ExpectExec(`UPDATE users SET password_hash = \?, email_verified_at = COALESCE\(email_verified_at, \?\), updated_at = \? WHERE id = \?`).
		WithArgs("new-hash", now, now, int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdatePassword(ctx, 101, "new-hash", &now, now); err != nil {
		t.Fatalf("UpdatePassword with verify: %v", err)
	}

	mock.ExpectExec(`UPDATE users SET password_hash = \?, updated_at = \? WHERE id = \?`).
		WithArgs("new-hash-2", now, int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdatePassword(ctx, 101, "new-hash-2", nil, now); err != nil {
		t.Fatalf("UpdatePassword without verify: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRefreshTokenAndNotificationAndPurgeQueries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	rtRepo := NewSQLRefreshTokenRepository(db)
	otpRepo := NewSQLEmailOTPRepository(db)
	var logBuf bytes.Buffer
	notif := NewSQLNotificationCreator(db, slog.New(slog.NewTextHandler(&logBuf, nil)))

	ctx := context.Background()
	now := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)

	tokHash := hashRefreshToken("tok")
	mock.ExpectExec(`INSERT INTO refresh_tokens`).
		WithArgs(int64(7), tokHash, now.Add(7*24*time.Hour), now).
		WillReturnResult(sqlmock.NewResult(55, 1))
	if id, err := rtRepo.Create(ctx, &RefreshToken{UserID: 7, Token: "tok", ExpiryDate: now.Add(7 * 24 * time.Hour), CreatedAt: &now}); err != nil || id != 55 {
		t.Fatalf("Create rt = (%d, %v)", id, err)
	}

	mock.ExpectQuery(`COALESCE\(is_revoked = b'1', 0\).*FROM refresh_tokens.*ORDER BY id ASC.*FOR UPDATE`).
		WithArgs(tokHash).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "token", "expiry_date", "is_revoked", "created_at"}).
			AddRow(int64(55), int64(7), tokHash, now.Add(time.Hour), false, now))
	rt, err := rtRepo.FindWithLockByToken(ctx, "tok")
	if err != nil || rt == nil || rt.ID != 55 || rt.IsRevoked {
		t.Fatalf("FindWithLockByToken = (%+v, %v)", rt, err)
	}

	mock.ExpectExec(`UPDATE refresh_tokens SET is_revoked = b'1' WHERE id = \?`).
		WithArgs(int64(55)).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := rtRepo.RevokeByID(ctx, 55); err != nil {
		t.Fatalf("RevokeByID: %v", err)
	}

	mock.ExpectExec(`UPDATE refresh_tokens SET is_revoked = b'1' WHERE token = \? AND is_revoked = b'0'`).
		WithArgs(tokHash).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := rtRepo.RevokeByToken(ctx, "tok"); err != nil {
		t.Fatalf("RevokeByToken: %v", err)
	}

	mock.ExpectExec(`UPDATE refresh_tokens SET is_revoked = b'1' WHERE user_id = \? AND is_revoked = b'0'`).
		WithArgs(int64(7)).WillReturnResult(sqlmock.NewResult(0, 3))
	if n, err := rtRepo.RevokeAllByUserID(ctx, 7); err != nil || n != 3 {
		t.Fatalf("RevokeAllByUserID = (%d, %v)", n, err)
	}

	// AC-W2-9: purgeExpiredRefreshTokens exact SQL & args (now, now-7d).
	revokedCutoff := now.Add(-7 * 24 * time.Hour)
	mock.ExpectExec(`DELETE FROM refresh_tokens WHERE expiry_date < \? OR \(is_revoked = b'1' AND created_at < \?\)`).
		WithArgs(now, revokedCutoff).
		WillReturnResult(sqlmock.NewResult(0, 9))
	if n, err := rtRepo.DeleteExpiredOrOldRevoked(ctx, now, revokedCutoff); err != nil || n != 9 {
		t.Fatalf("DeleteExpiredOrOldRevoked = (%d, %v)", n, err)
	}

	// AC-W2-9: purgeExpiredEmailOtps exact SQL & args (now-1d x3).
	otpCutoff := now.Add(-24 * time.Hour)
	mock.ExpectExec(`DELETE FROM email_otps\s+WHERE \(expires_at IS NULL OR expires_at < \?\)\s+AND \(reset_token_expires_at IS NULL OR reset_token_expires_at < \?\)\s+AND \(blocked_until IS NULL OR blocked_until < \?\)`).
		WithArgs(otpCutoff, otpCutoff, otpCutoff).
		WillReturnResult(sqlmock.NewResult(0, 5))
	if n, err := otpRepo.PurgeStale(ctx, otpCutoff); err != nil || n != 5 {
		t.Fatalf("PurgeStale = (%d, %v)", n, err)
	}

	// Best-effort notification swallows DB errors and logs WARN.
	mock.ExpectExec(`INSERT INTO notifications`).
		WillReturnError(errors.New("notification table unavailable"))
	notif.CreateNotificationSafe(ctx, 7, "Welcome", "Body", domain.NotificationTypeSystem, map[string]any{"kind": "WELCOME"})
	if !bytes.Contains(logBuf.Bytes(), []byte("WARN")) {
		t.Fatalf("expected WARN log on notification error, got %s", logBuf.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
