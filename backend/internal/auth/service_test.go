package auth

import (
	"context"
	"errors"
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

type fakeUserRepo struct {
	users          map[int64]*User
	rolesBySlug    map[string]Role
	nextID         int64
	createErr      error
	updateProfErr  error
	lastLoginCalls int
	googleUpdates  int
	passwordResets int
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{
		users: map[int64]*User{},
		rolesBySlug: map[string]Role{
			"ROLE_USER":  {ID: 1, Name: "User", Slug: "ROLE_USER"},
			"ROLE_STAFF": {ID: 2, Name: "Staff", Slug: "ROLE_STAFF"},
			"ROLE_ADMIN": {ID: 3, Name: "Admin", Slug: "ROLE_ADMIN"},
		},
		nextID: 1,
	}
}

func (f *fakeUserRepo) cloneUser(u *User) *User {
	if u == nil {
		return nil
	}
	cp := *u
	if u.Roles != nil {
		cp.Roles = append([]Role(nil), u.Roles...)
	}
	return &cp
}

func (f *fakeUserRepo) ExistsByEmail(_ context.Context, email string) (bool, error) {
	for _, u := range f.users {
		if u.Email == email {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeUserRepo) ExistsByPhone(_ context.Context, phone string) (bool, error) {
	for _, u := range f.users {
		if u.Phone != nil && *u.Phone == phone {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeUserRepo) ExistsByPhoneAndIDNot(_ context.Context, phone string, excludeID int64) (bool, error) {
	for _, u := range f.users {
		if u.ID != excludeID && u.Phone != nil && *u.Phone == phone {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeUserRepo) FindByEmailWithRoles(_ context.Context, email string) (*User, error) {
	for _, u := range f.users {
		if u.Email == email {
			return f.cloneUser(u), nil
		}
	}
	return nil, nil
}
func (f *fakeUserRepo) FindByIDWithRoles(_ context.Context, id int64) (*User, error) {
	return f.cloneUser(f.users[id]), nil
}
func (f *fakeUserRepo) FindRoleBySlug(_ context.Context, slug string) (*Role, error) {
	r, ok := f.rolesBySlug[slug]
	if !ok {
		return nil, nil
	}
	cp := r
	return &cp, nil
}
func (f *fakeUserRepo) CreateUserWithRole(_ context.Context, u *User, roleID int32) (int64, error) {
	if f.createErr != nil {
		return 0, f.createErr
	}
	id := f.nextID
	f.nextID++
	cp := *u
	cp.ID = id
	for _, r := range f.rolesBySlug {
		if r.ID == roleID {
			cp.Roles = []Role{r}
			break
		}
	}
	f.users[id] = &cp
	return id, nil
}
func (f *fakeUserRepo) UpdateLastLogin(_ context.Context, userID int64, lastLoginAt, updatedAt time.Time) error {
	f.lastLoginCalls++
	u := f.users[userID]
	ll, ua := lastLoginAt, updatedAt
	u.LastLoginAt = &ll
	u.UpdatedAt = &ua
	return nil
}
func (f *fakeUserRepo) UpdateGoogleLink(_ context.Context, u *User) error {
	f.googleUpdates++
	existing := f.users[u.ID]
	existing.EmailVerifiedAt = u.EmailVerifiedAt
	existing.ProviderID = u.ProviderID
	existing.AuthProvider = u.AuthProvider
	existing.AvatarURL = u.AvatarURL
	existing.UpdatedAt = u.UpdatedAt
	return nil
}
func (f *fakeUserRepo) UpdateProfile(_ context.Context, userID int64, fullName string, phone *string, updatedAt time.Time) error {
	if f.updateProfErr != nil {
		return f.updateProfErr
	}
	u := f.users[userID]
	u.FullName = fullName
	u.Phone = phone
	ua := updatedAt
	u.UpdatedAt = &ua
	return nil
}
func (f *fakeUserRepo) UpdatePassword(_ context.Context, userID int64, passwordHash string, emailVerifiedAt *time.Time, updatedAt time.Time) error {
	f.passwordResets++
	u := f.users[userID]
	u.PasswordHash = passwordHash
	if emailVerifiedAt != nil && u.EmailVerifiedAt == nil {
		ev := *emailVerifiedAt
		u.EmailVerifiedAt = &ev
	}
	ua := updatedAt
	u.UpdatedAt = &ua
	return nil
}

type fakeRefreshRepo struct {
	tokens        map[string]*RefreshToken
	nextID        int64
	revokeAllHits int
	lastNow       time.Time
	lastCutoff    time.Time
}

func newFakeRefreshRepo() *fakeRefreshRepo {
	return &fakeRefreshRepo{tokens: map[string]*RefreshToken{}, nextID: 1}
}
func (f *fakeRefreshRepo) Create(_ context.Context, rt *RefreshToken) (int64, error) {
	id := f.nextID
	f.nextID++
	cp := *rt
	cp.ID = id
	f.tokens[cp.Token] = &cp
	return id, nil
}
func (f *fakeRefreshRepo) FindWithLockByToken(_ context.Context, token string) (*RefreshToken, error) {
	rt, ok := f.tokens[token]
	if !ok {
		return nil, nil
	}
	cp := *rt
	return &cp, nil
}
func (f *fakeRefreshRepo) RevokeByID(_ context.Context, id int64) error {
	for _, rt := range f.tokens {
		if rt.ID == id {
			rt.IsRevoked = true
		}
	}
	return nil
}
func (f *fakeRefreshRepo) RevokeByToken(_ context.Context, token string) error {
	if rt, ok := f.tokens[token]; ok {
		rt.IsRevoked = true
	}
	return nil
}
func (f *fakeRefreshRepo) RevokeAllByUserID(_ context.Context, userID int64) (int64, error) {
	f.revokeAllHits++
	var n int64
	for _, rt := range f.tokens {
		if rt.UserID == userID && !rt.IsRevoked {
			rt.IsRevoked = true
			n++
		}
	}
	return n, nil
}
func (f *fakeRefreshRepo) DeleteExpiredOrOldRevoked(_ context.Context, now, revokedCutoff time.Time) (int64, error) {
	f.lastNow = now
	f.lastCutoff = revokedCutoff
	return 2, nil
}

type fakeOTPManager struct {
	sawOuterTxOnSend    bool
	sawOuterTxOnVerify  bool
	sawOuterTxOnConsume bool
	sendCalls           int
	verifyErr           error
	consumeErr          error
	verifyResetResult   string
	consumeCalls        int
}

func (f *fakeOTPManager) SendOTP(ctx context.Context, _ string, _ domain.OtpPurpose, _ string) error {
	_, f.sawOuterTxOnSend = database.TxFromContext(ctx)
	f.sendCalls++
	return nil
}
func (f *fakeOTPManager) VerifyOTP(ctx context.Context, _ string, _ domain.OtpPurpose, _ string) error {
	_, f.sawOuterTxOnVerify = database.TxFromContext(ctx)
	return f.verifyErr
}
func (f *fakeOTPManager) VerifyResetOTPAndIssueToken(_ context.Context, _, _ string) (string, error) {
	return f.verifyResetResult, nil
}
func (f *fakeOTPManager) ConsumeResetToken(ctx context.Context, _, _ string) error {
	_, f.sawOuterTxOnConsume = database.TxFromContext(ctx)
	f.consumeCalls++
	return f.consumeErr
}
func (f *fakeOTPManager) PurgeStaleOTPs(_ context.Context) error { return nil }

type fakeGoogleVerifier struct {
	info *GoogleUserInfo
	err  error
}

func (f *fakeGoogleVerifier) VerifyIDToken(_ context.Context, _ string) (*GoogleUserInfo, error) {
	return f.info, f.err
}

type fakeNotifCreator struct {
	kinds []string
}

func (f *fakeNotifCreator) CreateNotificationSafe(_ context.Context, _ int64, _, _ string, _ domain.NotificationType, meta map[string]any) {
	if k, ok := meta["kind"].(string); ok {
		f.kinds = append(f.kinds, k)
	}
}

func newTestJWT(t *testing.T, now func() time.Time) *security.JWTService {
	t.Helper()
	svc, err := security.NewJWTService(
		"movie_booking_dev_secret_change_me_please_32_chars",
		15*time.Minute,
		7*24*time.Hour,
		security.WithJWTClock(now),
	)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	return svc
}

func TestServiceRegisterOTPToggleStaffAndPasswordBounds(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	db, mock, _ := sqlmock.New()
	defer db.Close()

	uRepo := newFakeUserRepo()
	rRepo := newFakeRefreshRepo()
	otpMgr := &fakeOTPManager{}
	notif := &fakeNotifCreator{}
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	jwtSvc := newTestJWT(t, func() time.Time { return now })

	// AUTH_REQUIRE_EMAIL_OTP=true blocks /auth/register.
	svcReqOTP := NewService(db, uRepo, rRepo, enc, jwtSvc, WithOTPService(otpMgr), WithNotificationCreator(notif), WithRequireEmailOTP(true), WithServiceClock(func() time.Time { return now }))
	if err := svcReqOTP.Register(context.Background(), RegisterRequest{FullName: "A", Email: "a@example.com", Password: "password123", Phone: "0912345678"}); err == nil || !strings.Contains(err.Error(), "/auth/register/send-otp") {
		t.Fatalf("expected OTP-required 400, got %v", err)
	}

	// SendRegistrationOTP runs outside any outer WithTx.
	if err := svcReqOTP.SendRegistrationOTP(context.Background(), RegisterRequest{FullName: "A", Email: "a@example.com", Password: "password123", Phone: "0912 345 678"}); err != nil {
		t.Fatalf("SendRegistrationOTP: %v", err)
	}
	if otpMgr.sawOuterTxOnSend || otpMgr.sendCalls != 1 {
		t.Fatalf("SendOTP must run outside outer WithTx (sawTx=%v calls=%d)", otpMgr.sawOuterTxOnSend, otpMgr.sendCalls)
	}

	// VerifyAndRegister runs VerifyOTP outside any outer WithTx, then creates verified ROLE_USER + WELCOME notif.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svcReqOTP.VerifyAndRegister(context.Background(), RegisterVerifyRequest{FullName: "A", Email: "a@example.com", Password: "password123", Phone: "0912 345 678", OTP: "123456"}); err != nil {
		t.Fatalf("VerifyAndRegister: %v", err)
	}
	if otpMgr.sawOuterTxOnVerify {
		t.Fatal("VerifyOTP MUST run outside outer WithTx so failed attempts commit!")
	}
	created := uRepo.users[1]
	if created.EmailVerifiedAt == nil || *created.Phone != "0912345678" || len(notif.kinds) != 1 || notif.kinds[0] != "WELCOME" {
		t.Fatalf("unexpected verified user/notif: user=%+v notifs=%v", created, notif.kinds)
	}

	// AUTH_REQUIRE_EMAIL_OTP=false creates unverified ROLE_USER + WELCOME notif.
	svcNoOTP := NewService(db, uRepo, rRepo, enc, jwtSvc, WithNotificationCreator(notif), WithRequireEmailOTP(false), WithServiceClock(func() time.Time { return now }))
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svcNoOTP.Register(context.Background(), RegisterRequest{FullName: "B", Email: "b@example.com", Password: "password123", Phone: "0987654321"}); err != nil {
		t.Fatalf("Register without OTP: %v", err)
	}
	if uRepo.users[2].EmailVerifiedAt != nil {
		t.Fatal("traditional register must leave email_verified_at nil")
	}

	// Duplicate phone (with whitespace!) returns 409.
	mock.ExpectBegin()
	mock.ExpectRollback()
	err := svcNoOTP.Register(context.Background(), RegisterRequest{FullName: "C", Email: "c@example.com", Password: "password123", Phone: "0987 654 321"})
	var conf *domain.ConflictException
	if !errors.As(err, &conf) {
		t.Fatalf("expected ConflictException for dup phone, got %v", err)
	}

	// Concurrent 1062 duplicate entry maps to 409.
	uRepo.createErr = &mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'users.UK6dotkott2kjsp8vw4d0m25fb7'"}
	mock.ExpectBegin()
	mock.ExpectRollback()
	err = svcNoOTP.Register(context.Background(), RegisterRequest{FullName: "D", Email: "d@example.com", Password: "password123", Phone: "0911111111"})
	if !errors.As(err, &conf) || !strings.Contains(conf.Message, "Email") {
		t.Fatalf("expected email ConflictException on 1062, got %v", err)
	}
	uRepo.createErr = nil

	// RegisterStaff creates verified ROLE_STAFF with NO welcome notification.
	notifBefore := len(notif.kinds)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svcNoOTP.RegisterStaff(context.Background(), RegisterRequest{FullName: "Staff", Email: "staff@example.com", Password: "password123", Phone: "0922222222"}); err != nil {
		t.Fatalf("RegisterStaff: %v", err)
	}
	if uRepo.users[3].EmailVerifiedAt == nil || uRepo.users[3].Roles[0].Slug != "ROLE_STAFF" || len(notif.kinds) != notifBefore {
		t.Fatalf("unexpected staff user or notif count: user=%+v notifs=%v", uRepo.users[3], notif.kinds)
	}

	// Password > 72 bytes returns clean 400 BusinessException (never bcrypt 500).
	err = svcNoOTP.Register(context.Background(), RegisterRequest{FullName: "Long", Email: "l@example.com", Password: strings.Repeat("a", 73), Phone: "0933333333"})
	var biz *domain.BusinessException
	if !errors.As(err, &biz) {
		t.Fatalf("expected BusinessException for >72 byte password, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestServiceLoginGoogleRefreshLogoutProfileAndPasswordReset(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	db, mock, _ := sqlmock.New()
	defer db.Close()

	uRepo := newFakeUserRepo()
	rRepo := newFakeRefreshRepo()
	otpMgr := &fakeOTPManager{verifyResetResult: "reset-uuid"}
	notif := &fakeNotifCreator{}
	pic := "https://lh3.googleusercontent.com/new.png"
	gVerifier := &fakeGoogleVerifier{info: &GoogleUserInfo{Sub: "g-sub-1", Email: "local@example.com", FullName: "Local", AvatarURL: &pic}}
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	jwtSvc := newTestJWT(t, func() time.Time { return now })
	svc := NewService(db, uRepo, rRepo, enc, jwtSvc, WithOTPService(otpMgr), WithGoogleVerifier(gVerifier), WithNotificationCreator(notif), WithServiceClock(func() time.Time { return now }))

	hash, _ := enc.Hash("secret123")
	localProv := "LOCAL"
	existingPic := "https://cdn.example/keep.png"
	phone := "0912345678"
	uRepo.users[1] = &User{
		ID: 1, Email: "local@example.com", Phone: &phone, PasswordHash: hash, FullName: "Local User",
		AvatarURL: &existingPic, AuthProvider: &localProv, IsActive: true, Roles: []Role{{ID: 1, Slug: "ROLE_USER"}},
	}
	uRepo.users[2] = &User{
		ID: 2, Email: "disabled@example.com", PasswordHash: hash, FullName: "Disabled", IsActive: false, Roles: []Role{{ID: 1, Slug: "ROLE_USER"}},
	}
	uRepo.nextID = 3

	// Login order: 404 ASCII -> 403 ACCOUNT_DISABLED (before password check!) -> 401 INVALID_CREDENTIALS.
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.Login(context.Background(), LoginRequest{Email: "nope@example.com", Password: "x"}); err == nil || err.Error() != "Email khong ton tai" {
		t.Fatalf("expected ASCII 404, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	var disErr *domain.AccountDisabledError
	if _, err := svc.Login(context.Background(), LoginRequest{Email: "disabled@example.com", Password: "wrong"}); !errors.As(err, &disErr) {
		t.Fatalf("expected ACCOUNT_DISABLED before password check, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	var credErr *domain.InvalidCredentialsError
	if _, err := svc.Login(context.Background(), LoginRequest{Email: "local@example.com", Password: "wrong"}); !errors.As(err, &credErr) {
		t.Fatalf("expected INVALID_CREDENTIALS, got %v", err)
	}

	// Successful login updates last_login_at and stores refresh token.
	mock.ExpectBegin()
	mock.ExpectCommit()
	loginResp, err := svc.Login(context.Background(), LoginRequest{Email: "Local@Example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if uRepo.lastLoginCalls != 1 || rRepo.tokens[loginResp.RefreshToken] == nil {
		t.Fatalf("expected last_login update and persisted refresh token")
	}

	// RefreshToken rotates atomically and does NOT bump last_login_at.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rotResp, err := svc.RefreshToken(context.Background(), loginResp.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshToken failed: %v", err)
	}
	if uRepo.lastLoginCalls != 1 {
		t.Fatalf("RefreshToken must NOT update last_login_at, got calls=%d", uRepo.lastLoginCalls)
	}
	if !rRepo.tokens[loginResp.RefreshToken].IsRevoked || rRepo.tokens[rotResp.RefreshToken].IsRevoked {
		t.Fatal("expected old refresh token revoked and new token active")
	}

	// Reusing revoked token -> 400 AND MUST commit RevokeAllByUserID (SEC-1).
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.RefreshToken(context.Background(), loginResp.RefreshToken); err == nil || !strings.Contains(err.Error(), "expired or revoked") {
		t.Fatalf("expected expired/revoked error, got %v", err)
	}
	if !rRepo.tokens[rotResp.RefreshToken].IsRevoked {
		t.Fatal("expected rotated descendant refresh token to be revoked on reuse detection")
	}

	// Access token passed to RefreshToken -> 400 Invalid refresh token.
	if _, err := svc.RefreshToken(context.Background(), rotResp.AccessToken); err == nil || err.Error() != "Invalid refresh token" {
		t.Fatalf("expected Invalid refresh token for ACCESS token, got %v", err)
	}

	// Logout is idempotent.
	if err := svc.Logout(context.Background(), rotResp.RefreshToken); err != nil || !rRepo.tokens[rotResp.RefreshToken].IsRevoked {
		t.Fatalf("Logout failed: %v", err)
	}
	if err := svc.Logout(context.Background(), "nonexistent"); err != nil {
		t.Fatalf("Logout nonexistent should succeed: %v", err)
	}

	// Google login on unverified LOCAL account protects against pre-hijack:
	// fills provider_id & email_verified_at, switches provider to GOOGLE, and scrambles password.
	origHash := uRepo.users[1].PasswordHash
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.LoginWithGoogle(context.Background(), "tok"); err != nil {
		t.Fatalf("LoginWithGoogle merge failed: %v", err)
	}
	merged := uRepo.users[1]
	if *merged.AuthProvider != "GOOGLE" || merged.PasswordHash == origHash || *merged.AvatarURL != existingPic || *merged.ProviderID != "g-sub-1" || merged.EmailVerifiedAt == nil {
		t.Fatalf("unexpected pre-hijack-safe Google merge: %+v", merged)
	}

	// Google login creates new GOOGLE user without welcome notification.
	notifBefore := len(notif.kinds)
	gVerifier.info = &GoogleUserInfo{Sub: "g-sub-new", Email: "newg@example.com", FullName: "New G", AvatarURL: &pic}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.LoginWithGoogle(context.Background(), "tok"); err != nil {
		t.Fatalf("LoginWithGoogle new user failed: %v", err)
	}
	if *uRepo.users[3].AuthProvider != "GOOGLE" || len(notif.kinds) != notifBefore {
		t.Fatalf("unexpected new google user: %+v notifs=%v", uRepo.users[3], notif.kinds)
	}

	// Google login rejects disabled user with 403.
	gVerifier.info = &GoogleUserInfo{Sub: "g-dis", Email: "disabled@example.com", FullName: "Dis"}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.LoginWithGoogle(context.Background(), "tok"); !errors.As(err, &disErr) {
		t.Fatalf("expected ACCOUNT_DISABLED for google login, got %v", err)
	}

	// UpdateProfile tri-state phone: nil preserves, blank clears to NULL.
	mock.ExpectBegin()
	mock.ExpectCommit()
	upd1, err := svc.UpdateProfile(context.Background(), 1, UpdateProfileRequest{FullName: "  Renamed  ", Phone: nil})
	if err != nil || upd1.FullName != "Renamed" || upd1.Phone == nil || *upd1.Phone != "0912345678" {
		t.Fatalf("expected nil phone to preserve existing, got %+v err=%v", upd1, err)
	}
	blank := ""
	mock.ExpectBegin()
	mock.ExpectCommit()
	upd2, err := svc.UpdateProfile(context.Background(), 1, UpdateProfileRequest{FullName: "Renamed", Phone: &blank})
	if err != nil || upd2.Phone != nil {
		t.Fatalf("expected blank phone to clear to nil, got %+v err=%v", upd2, err)
	}

	// ChangePassword errors & revokeAll (reset password after pre-hijack scramble test above).
	if hash, err := svc.encoder.Hash("secret123"); err == nil {
		uRepo.users[1].PasswordHash = hash
	}
	beforeChangeRevoke := rRepo.revokeAllHits
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.ChangePassword(context.Background(), 1, "wrong", "newpass123"); !errors.As(err, &credErr) {
		t.Fatalf("expected InvalidCredentialsError, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.ChangePassword(context.Background(), 1, "secret123", "secret123"); err == nil || err.Error() != "Mat khau moi phai khac mat khau hien tai" {
		t.Fatalf("expected ASCII same-password 400, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.ChangePassword(context.Background(), 1, "secret123", "newpass123"); err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}
	if rRepo.revokeAllHits != beforeChangeRevoke+1 {
		t.Fatalf("expected RevokeAllByUserID called on changePassword (before=%d after=%d)", beforeChangeRevoke, rRepo.revokeAllHits)
	}

	// Forgot-password anti-enumeration: unknown & inactive do NOT call SendOTP; active runs outside outer tx.
	if err := svc.RequestPasswordResetOTP(context.Background(), "unknown@example.com"); err != nil || otpMgr.sendCalls != 0 {
		t.Fatalf("unknown email must be silent 200 without sending OTP")
	}
	if err := svc.RequestPasswordResetOTP(context.Background(), "disabled@example.com"); err != nil || otpMgr.sendCalls != 0 {
		t.Fatalf("inactive email must be silent 200 without sending OTP")
	}
	if err := svc.RequestPasswordResetOTP(context.Background(), "local@example.com"); err != nil || otpMgr.sendCalls != 1 || otpMgr.sawOuterTxOnSend {
		t.Fatalf("active user must call SendOTP outside outer tx (err=%v calls=%d sawTx=%v)", err, otpMgr.sendCalls, otpMgr.sawOuterTxOnSend)
	}

	// ResetPassword guards >72 bytes BEFORE consuming token.
	beforeConsume := otpMgr.consumeCalls
	if err := svc.ResetPassword(context.Background(), ResetPasswordRequest{Email: "local@example.com", ResetToken: "tok", NewPassword: strings.Repeat("z", 73)}); err == nil {
		t.Fatal("expected >72 byte error")
	}
	if otpMgr.consumeCalls != beforeConsume {
		t.Fatal("must not consume reset token before checking password length")
	}

	// ResetPassword rolls back atomically on disabled user (403).
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.ResetPassword(context.Background(), ResetPasswordRequest{Email: "disabled@example.com", ResetToken: "tok", NewPassword: "newreset123"}); !errors.As(err, &disErr) {
		t.Fatalf("expected ACCOUNT_DISABLED rollback, got %v", err)
	}

	// ResetPassword success runs ConsumeResetToken inside tx, revokes all tokens, creates PASSWORD_RESET notif.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.ResetPassword(context.Background(), ResetPasswordRequest{Email: "local@example.com", ResetToken: "tok", NewPassword: "newreset123"}); err != nil {
		t.Fatalf("ResetPassword failed: %v", err)
	}
	if !otpMgr.sawOuterTxOnConsume || rRepo.revokeAllHits != beforeChangeRevoke+2 || notif.kinds[len(notif.kinds)-1] != "PASSWORD_RESET" {
		t.Fatalf("expected ConsumeResetToken in tx, revokeAll, and PASSWORD_RESET notif")
	}

	// PurgeExpiredAndRevokedTokens passes (now, now-7d).
	if err := svc.PurgeExpiredAndRevokedTokens(context.Background()); err != nil {
		t.Fatalf("PurgeExpiredAndRevokedTokens: %v", err)
	}
	if !rRepo.lastNow.Equal(now) || !rRepo.lastCutoff.Equal(now.Add(-7*24*time.Hour)) {
		t.Fatalf("unexpected purge args: now=%v cutoff=%v", rRepo.lastNow, rRepo.lastCutoff)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
