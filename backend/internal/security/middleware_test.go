package security

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeUserLoader struct {
	users map[string]*AuthPrincipal
	err   error
}

func (f *fakeUserLoader) LoadByEmail(_ context.Context, email string) (*AuthPrincipal, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.users[email], nil
}

func TestOptionalAuthRequireAuthAndRBACEnvelopes(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	jwtSvc, err := NewJWTService(testJWTSecret, time.Minute*15, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	loader := &fakeUserLoader{
		users: map[string]*AuthPrincipal{
			"admin@cinema.vn":    {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@cinema.vn":    {ID: 2, Email: "staff@cinema.vn", Roles: []string{"STAFF"}, Active: true},
			"inactive@cinema.vn": {ID: 3, Email: "inactive@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: false},
		},
	}

	adminTok, _ := jwtSvc.GenerateAccessToken("admin@cinema.vn")
	staffTok, _ := jwtSvc.GenerateAccessToken("staff@cinema.vn")
	inactiveTok, _ := jwtSvc.GenerateAccessToken("inactive@cinema.vn")
	refTok, _ := jwtSvc.GenerateRefreshToken("admin@cinema.vn")

	mux := http.NewServeMux()
	mux.Handle("/public", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := PrincipalFromContext(r.Context())
		if p != nil {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("auth:" + p.Email))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("anon"))
	}))
	mux.Handle("/protected", RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	mux.Handle("/admin", RequireRole("ADMIN")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	mux.Handle("/staff", RequireAnyRole("STAFF", "ADMIN")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	handler := OptionalAuth(jwtSvc, loader, silent)(mux)

	// Invalid / refresh / inactive tokens pass through public routes as anon.
	for _, tok := range []string{"", "garbage", refTok, inactiveTok} {
		req := httptest.NewRequest(http.MethodGet, "/public", nil)
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 200 || rec.Body.String() != "anon" {
			t.Errorf("tok=%q: got %d %q, want 200 anon", tok, rec.Code, rec.Body.String())
		}
	}

	// Unauthenticated /protected -> 401 with explicit data:null matching JwtAuthEntryPoint.
	rec401 := httptest.NewRecorder()
	handler.ServeHTTP(rec401, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if rec401.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec401.Code)
	}
	var m401 map[string]any
	_ = json.Unmarshal(rec401.Body.Bytes(), &m401)
	if val, exists := m401["data"]; !exists || val != nil || m401["success"] != false {
		t.Fatalf("401 envelope mismatch: %s", rec401.Body.String())
	}

	// STAFF accessing /admin -> 403 with explicit data:null matching JwtAccessDeniedHandler.
	req403 := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req403.Header.Set("Authorization", "Bearer "+staffTok)
	rec403 := httptest.NewRecorder()
	handler.ServeHTTP(rec403, req403)
	if rec403.Code != http.StatusForbidden {
		t.Fatalf("STAFF on /admin got %d, want 403", rec403.Code)
	}
	var m403 map[string]any
	_ = json.Unmarshal(rec403.Body.Bytes(), &m403)
	if val, exists := m403["data"]; !exists || val != nil || m403["success"] != false {
		t.Fatalf("403 envelope mismatch: %s", rec403.Body.String())
	}

	// ADMIN accessing /admin and /staff -> 200.
	for _, path := range []string{"/admin", "/staff"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "bearer "+adminTok)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("ADMIN on %s got %d, want 200", path, rec.Code)
		}
	}
}
