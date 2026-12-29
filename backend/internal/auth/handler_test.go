package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"
)

type spyUserLoader struct {
	principals map[string]*security.AuthPrincipal
	calls      atomic.Int32
}

func (l *spyUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	l.calls.Add(1)
	return l.principals[email], nil
}

func setupAuthRouter(t *testing.T, cookieSecure bool, requireOTP bool) (http.Handler, sqlmock.Sqlmock, *fakeUserRepo, *fakeRefreshRepo, *spyUserLoader, *security.JWTService, func()) {
	t.Helper()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}

	uRepo := newFakeUserRepo()
	rRepo := newFakeRefreshRepo()
	otpMgr := &fakeOTPManager{verifyResetResult: "reset-tok-xyz"}
	pic := "https://lh3.googleusercontent.com/a.png"
	gVerifier := &fakeGoogleVerifier{info: &GoogleUserInfo{Sub: "g-1", Email: "user@example.com", FullName: "User One", AvatarURL: &pic}}
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	jwtSvc := newTestJWT(t, func() time.Time { return now })

	passHash, _ := enc.Hash("password123")
	dob := time.Date(1998, 7, 15, 0, 0, 0, 0, time.UTC)
	gender := domain.GenderMale
	phone := "0912345678"
	uRepo.users[1] = &User{
		ID: 1, Email: "user@example.com", Phone: &phone, PasswordHash: passHash, FullName: "User One",
		DateOfBirth: &dob, Gender: &gender, IsActive: true, CreatedAt: &now, UpdatedAt: &now,
		Roles: []Role{{ID: 1, Name: "User", Slug: "ROLE_USER"}},
	}
	uRepo.users[2] = &User{
		ID: 2, Email: "staff@example.com", PasswordHash: passHash, FullName: "Staff One",
		IsActive: true, Roles: []Role{{ID: 2, Name: "Staff", Slug: "ROLE_STAFF"}},
	}
	uRepo.users[3] = &User{
		ID: 3, Email: "admin@example.com", PasswordHash: passHash, FullName: "Admin One",
		IsActive: true, Roles: []Role{{ID: 3, Name: "Admin", Slug: "ROLE_ADMIN"}},
	}
	uRepo.users[4] = &User{
		ID: 4, Email: "inactive@example.com", PasswordHash: passHash, FullName: "Inactive",
		IsActive: false, Roles: []Role{{ID: 1, Name: "User", Slug: "ROLE_USER"}},
	}
	uRepo.nextID = 5

	loader := &spyUserLoader{principals: map[string]*security.AuthPrincipal{
		"user@example.com":     {ID: 1, Email: "user@example.com", FullName: "User One", Roles: []string{"ROLE_USER"}, Active: true},
		"staff@example.com":    {ID: 2, Email: "staff@example.com", FullName: "Staff One", Roles: []string{"ROLE_STAFF"}, Active: true},
		"admin@example.com":    {ID: 3, Email: "admin@example.com", FullName: "Admin One", Roles: []string{"ROLE_ADMIN"}, Active: true},
		"inactive@example.com": {ID: 4, Email: "inactive@example.com", FullName: "Inactive", Roles: []string{"ROLE_USER"}, Active: false},
	}}

	svc := NewService(
		db, uRepo, rRepo, enc, jwtSvc,
		WithOTPService(otpMgr),
		WithGoogleVerifier(gVerifier),
		WithRequireEmailOTP(requireOTP),
		WithServiceClock(func() time.Time { return now }),
	)
	handler := NewHandler(svc, cookieSecure, nil)

	router := server.NewRouter(server.Dependencies{
		Config:       &config.Config{CORSAllowedOrigins: config.DefaultCORSAllowedOrigins},
		JWT:          jwtSvc,
		UserLoader:   loader,
		RateLimitNow: func() time.Time { return now },
		Registrars:   []server.RouteRegistrar{handler},
	})
	return router, mock, uRepo, rRepo, loader, jwtSvc, func() { _ = db.Close() }
}

func doJSONReq(router http.Handler, method, path, body, bearer string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.RemoteAddr = "127.0.0.1:12345"
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestHandlerAuthControllerMappingAndAll14RoutesAndCookies(t *testing.T) {
	router, mock, uRepo, _, loader, jwtSvc, cleanup := setupAuthRouter(t, true, false)
	defer cleanup()

	// AuthControllerMappingTest parity: POST /api/v1/auth/login with {} -> 400 VALIDATION_ERROR.
	rec := doJSONReq(router, http.MethodPost, "/api/v1/auth/login", `{}`, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty login expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	var errBody map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &errBody)
	if errBody["code"] != "VALIDATION_ERROR" || errBody["success"] != false {
		t.Fatalf("unexpected validation envelope: %+v", errBody)
	}

	// 1. POST /auth/register (OTP disabled) -> 201, no data key.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register", `{"full_name":"New","email":"new@example.com","password":"password123","phone":"0911222333"}`, "")
	if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), `"data":`) {
		t.Fatalf("register expected 201 without data, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 2. POST /auth/register/send-otp -> 200.
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register/send-otp", `{"full_name":"Otp","email":"otp@example.com","password":"password123","phone":"0911222444"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("send-otp expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 3. POST /auth/register/verify -> 201.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register/verify", `{"full_name":"Otp","email":"otp@example.com","password":"password123","phone":"0911222444","otp":"123456"}`, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register/verify expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 4. POST /auth/register-staff RBAC matrix: anon 401, USER 403, STAFF 403, ADMIN 201.
	userTok, _ := jwtSvc.GenerateAccessToken("user@example.com")
	staffTok, _ := jwtSvc.GenerateAccessToken("staff@example.com")
	adminTok, _ := jwtSvc.GenerateAccessToken("admin@example.com")
	staffBody := `{"full_name":"New Staff","email":"newstaff@example.com","password":"password123","phone":"0911222555"}`

	if rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register-staff", staffBody, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("register-staff anon expected 401, got %d", rec.Code)
	}
	if rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register-staff", staffBody, userTok); rec.Code != http.StatusForbidden {
		t.Fatalf("register-staff USER expected 403, got %d", rec.Code)
	}
	if rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register-staff", staffBody, staffTok); rec.Code != http.StatusForbidden {
		t.Fatalf("register-staff STAFF expected 403, got %d", rec.Code)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/register-staff", staffBody, adminTok); rec.Code != http.StatusCreated {
		t.Fatalf("register-staff ADMIN expected 201, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 5. POST /auth/login -> 200 + Set-Cookie with Max-Age=604800, HttpOnly, Secure, SameSite=Lax, Path=/api/v1/auth.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/login", `{"email":"user@example.com","password":"password123"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	setCookie := rec.Header().Get("Set-Cookie")
	for _, attr := range []string{"refreshToken=", "Path=/api/v1/auth", "Max-Age=604800", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(setCookie, attr) {
			t.Fatalf("login Set-Cookie %q missing %q", setCookie, attr)
		}
	}
	var loginEnv struct {
		Data LoginResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &loginEnv)
	if loginEnv.Data.RefreshToken == "" || loginEnv.Data.User.DateOfBirth == nil || *loginEnv.Data.User.DateOfBirth != "1998-07-15" {
		t.Fatalf("unexpected login data: %+v", loginEnv.Data)
	}
	if loginEnv.Data.User.Gender == nil || *loginEnv.Data.User.Gender != domain.GenderMale {
		t.Fatalf("expected MALE gender, got %+v", loginEnv.Data.User.Gender)
	}

	// 6. POST /auth/google -> 200 + Set-Cookie (claims unverified LOCAL user & revokes pre-claim refresh tokens per SEC-5).
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/google", `{"id_token":"valid-google-token"}`, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=604800") {
		t.Fatalf("google expected 200 + cookie, got %d cookie=%q body=%s", rec.Code, rec.Header().Get("Set-Cookie"), rec.Body.String())
	}
	var googleEnv struct {
		Data LoginResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &googleEnv)

	// 10. POST /auth/refresh: empty body w/o cookie -> 400; malformed JSON even with cookie -> 400; cookie wins over body; camelCase alias accepted.
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/refresh", "", "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Refresh token is required") {
		t.Fatalf("empty refresh expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	freshRefresh, _ := jwtSvc.GenerateRefreshToken("user@example.com")
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/refresh", "{bad", "", &http.Cookie{Name: "refreshToken", Value: freshRefresh})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INVALID_REQUEST_BODY") {
		t.Fatalf("malformed refresh JSON expected 400 INVALID_REQUEST_BODY, got %d body=%s", rec.Code, rec.Body.String())
	}

	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/refresh", `{"refreshToken":"body-ignored"}`, "", &http.Cookie{Name: "refreshToken", Value: googleEnv.Data.RefreshToken})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=604800") {
		t.Fatalf("cookie-first refresh expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var rotEnv struct {
		Data LoginResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rotEnv)

	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/refresh", `{"refreshToken":"`+rotEnv.Data.RefreshToken+`"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("camelCase refreshToken alias expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var rotEnv2 struct {
		Data LoginResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &rotEnv2)

	// 7. POST /auth/forgot-password -> 200.
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/forgot-password", `{"email":"user@example.com"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("forgot-password expected 200, got %d", rec.Code)
	}

	// 8. POST /auth/forgot-password/verify-otp -> 200 with reset_token.
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/forgot-password/verify-otp", `{"email":"user@example.com","otp":"123456"}`, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"reset_token":"reset-tok-xyz"`) {
		t.Fatalf("verify-otp expected 200 + reset_token, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 9. POST /auth/reset-password -> 200 (and revokes outstanding refresh tokens!).
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/reset-password", `{"email":"user@example.com","reset_token":"reset-tok-xyz","new_password":"newpassword123"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("reset-password expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/refresh", `{"refresh_token":"`+rotEnv2.Data.RefreshToken+`"}`, "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "expired or revoked") {
		t.Fatalf("refresh token issued before reset-password must be revoked, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 11. POST /auth/logout with empty body always returns 200 and emits Max-Age=0!
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/logout", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("logout expected 200, got %d", rec.Code)
	}
	logoutCookie := rec.Header().Get("Set-Cookie")
	if !strings.Contains(logoutCookie, "Max-Age=0") || !strings.Contains(logoutCookie, "HttpOnly") || !strings.Contains(logoutCookie, "Path=/api/v1/auth") {
		t.Fatalf("logout cookie must emit Max-Age=0: %q", logoutCookie)
	}

	// JwtSecurityTest parity: REFRESH token as Bearer MUST fail with 401 without calling UserLoader!
	callsBefore := loader.calls.Load()
	if rec = doJSONReq(router, http.MethodGet, "/api/v1/auth/me", "", rotEnv.Data.RefreshToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh token used as Bearer expected 401, got %d", rec.Code)
	}
	if loader.calls.Load() != callsBefore {
		t.Fatal("OptionalAuth must reject REFRESH token before calling UserLoader")
	}

	// Disabled user bearer -> 401.
	disTok, _ := jwtSvc.GenerateAccessToken("inactive@example.com")
	if rec = doJSONReq(router, http.MethodGet, "/api/v1/auth/me", "", disTok); rec.Code != http.StatusUnauthorized {
		t.Fatalf("disabled user expected 401, got %d", rec.Code)
	}

	// 12. GET /auth/me preserves is_active: false when user is deactivated right after auth check.
	uRepo.users[1].IsActive = false
	rec = doJSONReq(router, http.MethodGet, "/api/v1/auth/me", "", userTok)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"is_active":false`) {
		t.Fatalf("GET /auth/me expected 200 with is_active:false preserved, got %d body=%s", rec.Code, rec.Body.String())
	}
	// Restore active status for profile/password tests (deactivated users are rejected with 403 in-tx).
	uRepo.users[1].IsActive = true

	// 13. PUT /auth/me rejects whitespace-only phone, accepts "" phone clearing to null.
	rec = doJSONReq(router, http.MethodPut, "/api/v1/auth/me", `{"full_name":"Updated","phone":"   "}`, userTok)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("whitespace-only phone expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPut, "/api/v1/auth/me", `{"full_name":"Updated","phone":""}`, userTok)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"phone":`) {
		t.Fatalf("PUT /auth/me expected 200 with phone omitted, got %d body=%s", rec.Code, rec.Body.String())
	}

	// 14. POST /auth/change-password wrong old password returns overridden 401 INVALID_CREDENTIALS message.
	mock.ExpectBegin()
	mock.ExpectRollback()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/change-password", `{"old_password":"wrongpassword","new_password":"newpassword456"}`, userTok)
	if rec.Code != http.StatusUnauthorized ||
		!strings.Contains(rec.Body.String(), `"INVALID_CREDENTIALS"`) ||
		!strings.Contains(rec.Body.String(), "Email hoặc mật khẩu không đúng") {
		t.Fatalf("change-password wrong old expected overridden 401, got %d body=%s", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doJSONReq(router, http.MethodPost, "/api/v1/auth/change-password", `{"old_password":"newpassword123","new_password":"newpassword456"}`, userTok)
	if rec.Code != http.StatusOK {
		t.Fatalf("change-password expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHandlerAuthRateLimitRegisterReturns429(t *testing.T) {
	router, _, _, _, _, _, cleanup := setupAuthRouter(t, false, true)
	defer cleanup()

	// AuditGapRemediationTest parity: /auth/register limit is 10/min per IP+path.
	for i := range 10 {
		rec := doJSONReq(router, http.MethodPost, "/api/v1/auth/register", `{"full_name":"A","email":"a@example.com","password":"password123","phone":"0912345678"}`, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("req %d expected 400 (OTP required), got %d", i+1, rec.Code)
		}
	}
	rec := doJSONReq(router, http.MethodPost, "/api/v1/auth/register", `{"full_name":"A","email":"a@example.com","password":"password123","phone":"0912345678"}`, "")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "60" {
		t.Fatalf("req 11 expected 429 Retry-After:60, got %d Retry-After=%q body=%s", rec.Code, rec.Header().Get("Retry-After"), rec.Body.String())
	}
}
