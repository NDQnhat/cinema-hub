package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"

	"github.com/go-chi/chi/v5"
)

type fakeDB struct {
	pingErr error
}

func (f *fakeDB) PingContext(_ context.Context) error { return f.pingErr }
func (f *fakeDB) Stats() sql.DBStats                  { return sql.DBStats{OpenConnections: 2, Idle: 1, InUse: 1} }

type fakeLoader struct {
	users map[string]*security.AuthPrincipal
}

func (f *fakeLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return f.users[email], nil
}

type hookRegistrar struct{}

func (hookRegistrar) RegisterRoutes(r chi.Router) {
	r.Post("/auth/login", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func newTestRouter(t *testing.T, db DBHealthPinger, registrars ...RouteRegistrar) (http.Handler, *security.JWTService) {
	t.Helper()
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	cfg := &config.Config{
		CORSAllowedOrigins: append([]string(nil), config.DefaultCORSAllowedOrigins...),
	}
	loader := &fakeLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn": {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@cinema.vn": {ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":  {ID: 3, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	router := NewRouter(Dependencies{
		Config:       cfg,
		DB:           db,
		Cache:        cache.NewManager(),
		Mail:         mail.NewService(&config.Config{}, silent),
		JWT:          jwtSvc,
		UserLoader:   loader,
		Logger:       silent,
		StartedAt:    now,
		RateLimitNow: func() time.Time { return now },
		Registrars:   registrars,
	})
	return router, jwtSvc
}

func TestRouterNotFoundMethodNotAllowedAndRateLimitWiring(t *testing.T) {
	router, _ := newTestRouter(t, &fakeDB{}, hookRegistrar{})

	// Unmatched routes both outside and inside /api/v1 return exact JSON 404.
	for _, path := range []string{"/unknown", "/api/v1/unknown"} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", path, rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal 404: %v", err)
		}
		if body["code"] != "NOT_FOUND" || body["message"] != "Endpoint khong ton tai. Vui long kiem tra dung context path /api/v1." {
			t.Fatalf("unexpected 404 body for %s: %s", path, rec.Body.String())
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("missing security headers on 404 for %s", path)
		}
		if rec.Header().Get("Cache-Control") != "no-store, no-cache, must-revalidate, max-age=0" {
			t.Errorf("missing NoCache headers on GET 404 for %s", path)
		}
	}

	// Wrong HTTP method -> JSON 405.
	rec405 := httptest.NewRecorder()
	router.ServeHTTP(rec405, httptest.NewRequest(http.MethodPost, "/api/v1/actuator/health", nil))
	if rec405.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /actuator/health status = %d, want 405", rec405.Code)
	}

	// AuthRateLimit wired with /api/v1 prefix stripping caps POST /api/v1/auth/login at 20.
	for i := range 20 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("login %d got %d, want 200", i+1, rec.Code)
		}
	}
	reqOver := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	reqOver.RemoteAddr = "192.0.2.10:5678"
	recOver := httptest.NewRecorder()
	router.ServeHTTP(recOver, reqOver)
	if recOver.Code != http.StatusTooManyRequests || recOver.Header().Get("Retry-After") != "60" {
		t.Fatalf("expected 429 + Retry-After:60, got %d %q", recOver.Code, recOver.Header().Get("Retry-After"))
	}
}
