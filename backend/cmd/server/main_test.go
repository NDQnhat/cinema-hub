package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/scheduler"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
)

type recordedShutdown struct {
	label string
	order *[]string
}

func (r recordedShutdown) Shutdown(_ context.Context) error {
	*r.order = append(*r.order, r.label)
	return nil
}

type recordedStop struct {
	label string
	order *[]string
}

func (r recordedStop) Stop(_ context.Context) error {
	*r.order = append(*r.order, r.label)
	return nil
}

type recordedClose struct {
	label string
	order *[]string
}

func (r recordedClose) Close(_ context.Context) error {
	*r.order = append(*r.order, r.label)
	return nil
}

func TestShutdownSequenceStrictOrdering(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	var order []string

	err := shutdownSequence(
		silent,
		recordedShutdown{label: "http", order: &order},
		recordedStop{label: "scheduler", order: &order},
		recordedClose{label: "mail", order: &order},
		func() error {
			order = append(order, "db")
			return nil
		},
	)
	if err != nil {
		t.Fatalf("shutdownSequence error: %v", err)
	}

	want := []string{"http", "scheduler", "mail", "db"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("shutdown order = %v, want %v", order, want)
	}
}

func TestServeUntilShutdownHandlesSignalCleanly(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	var order []string
	httpSrv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(40 * time.Millisecond)
		cancel()
	}()

	err = serveUntilShutdown(
		ctx,
		silent,
		ln,
		httpSrv,
		recordedStop{label: "scheduler", order: &order},
		recordedClose{label: "mail", order: &order},
		func() error {
			order = append(order, "db")
			return nil
		},
	)
	if err != nil {
		t.Fatalf("serveUntilShutdown error: %v", err)
	}

	want := []string{"scheduler", "mail", "db"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("post-http shutdown order = %v, want %v", order, want)
	}
}

type staticUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l staticUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func TestProductionRouterCompositionNoPanicAndRBAC(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &config.Config{
		CORSAllowedOrigins: append([]string(nil), config.DefaultCORSAllowedOrigins...),
	}
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	cacheMgr := cache.NewManager()
	mailSvc := mail.NewService(cfg, silent)
	mailTemplates := mail.NewTemplateRenderer(cfg.MailFromName, cfg.MailSupportEmail)
	passwordEnc := security.NewBCryptEncoder(0)

	authSvc, otpSvc, bookingSvc, seatHub, registrars := buildRegistrars(db, cfg, silent, cacheMgr, mailSvc, mailTemplates, passwordEnc, jwtSvc)
	defer seatHub.Close()
	if len(registrars) != 9 {
		t.Fatalf("expected 9 production registrars, got %d", len(registrars))
	}

	shedLock := database.NewShedLock(db, "", database.DefaultLockAtMostFor)
	sched := scheduler.New(shedLock, silent)
	if err := registerScheduledJobs(sched, authSvc, otpSvc, bookingSvc); err != nil {
		t.Fatalf("registerScheduledJobs: %v", err)
	}

	loader := staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn": {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@cinema.vn": {ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":  {ID: 3, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}

	// Must not panic when mounting all production registrars together (e.g., admincatalog + adminvenue).
	router := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		Cache:      cacheMgr,
		Mail:       mailSvc,
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  time.Now(),
		Registrars: registrars,
	})

	routes := make(map[string]bool)
	if err := chi.Walk(router.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes[method+" "+route] = true
		return nil
	}); err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}

	// 3 actuator + 14 auth + 27 catalog + 32 admincatalog + 25 adminvenue + 24 adminops + 21 booking + 26 payment + 15 staff + 9 Go extensions = 196 routes.
	if len(routes) != 196 {
		t.Fatalf("total registered routes = %d, want 196", len(routes))
	}
	for _, mustExist := range []string{
		"GET /api/v1/actuator/health",
		"POST /api/v1/auth/login",
		"GET /api/v1/movies",
		"GET /api/v1/admin/actors",
		"GET /api/v1/admin/movies/now-playing",
		"GET /api/v1/admin/cinemas",
		"GET /api/v1/admin/cinemas/city/{city}",
		"GET /api/v1/admin/screen-seats/room/{roomId}",
		"POST /api/v1/admin/showtimes",
		"GET /api/v1/admin/price-tickets",
		"PATCH /api/v1/admin/combos/{id}/stock",
		"GET /api/v1/admin/promotions",
		"PUT /api/v1/admin/users/{id}/ban",
		"GET /api/v1/admin/dashboard/revenue-7days",
		"GET /api/v1/admin/dashboard/top-movies",
		"GET /api/v1/seats/showtime/{showtimeId}/stream",
		"GET /api/v1/seats/showtime/{showtimeId}",
		"GET /api/v1/bookings/my",
		"GET /api/v1/bookings/{id}",
		"POST /api/v1/bookings",
		"PUT /api/v1/bookings/{id}/confirm",
		"PUT /api/v1/bookings/{id}/cancel",
		"PUT /api/v1/bookings/{id}/expire",
		"POST /api/v1/bookings/{id}/refund-request",
		"GET /api/v1/bookings/{id}/refund-request",
		"GET /api/v1/notifications",
		"GET /api/v1/notifications/unread-count",
		"PATCH /api/v1/notifications/{id}/read",
		"PATCH /api/v1/notifications/read-all",
		"DELETE /api/v1/notifications/{id}",
		"GET /api/v1/admin/bookings",
		"GET /api/v1/admin/bookings/{id}",
		"GET /api/v1/admin/bookings/user/{userId}",
		"POST /api/v1/admin/bookings",
		"PUT /api/v1/admin/bookings/{id}",
		"DELETE /api/v1/admin/bookings/{id}",
		// Wave 5A: Payments (8), Loyalty (4), AdminPayment (7), AdminRefund (3), AdminLoyalty (4)
		"POST /api/v1/payments/initiate",
		"POST /api/v1/payments/sepay/create",
		"POST /api/v1/payments/payos/create",
		"GET /api/v1/payments/sepay/check-status/{orderCode}",
		"GET /api/v1/payments/payos/check-status/{orderCode}",
		"POST /api/v1/payments/mock-success/{bookingId}",
		"POST /api/v1/payments/webhook",
		"POST /api/v1/payments/payos/webhook",
		"GET /api/v1/loyalty/me",
		"GET /api/v1/loyalty/history",
		"GET /api/v1/loyalty/tiers",
		"POST /api/v1/loyalty/redeem/{bookingId}",
		"GET /api/v1/admin/payments",
		"GET /api/v1/admin/payments/{id}",
		"GET /api/v1/admin/payments/booking/{bookingId}",
		"POST /api/v1/admin/payments",
		"PUT /api/v1/admin/payments/{id}",
		"POST /api/v1/admin/payments/{id}/refund",
		"DELETE /api/v1/admin/payments/{id}",
		"GET /api/v1/admin/refunds",
		"POST /api/v1/admin/refunds/{id}/approve",
		"POST /api/v1/admin/refunds/{id}/reject",
		"GET /api/v1/admin/loyalty/config",
		"PUT /api/v1/admin/loyalty/config",
		"GET /api/v1/admin/loyalty/members",
		"POST /api/v1/admin/loyalty/members/{userId}/adjust",
		// Wave 5B: Staff (2), StaffBooking (5), StaffPayment (5), StaffUser (3)
		"POST /api/v1/staff/checkin",
		"POST /api/v1/staff/checkin/upload",
		"GET /api/v1/staff/bookings",
		"GET /api/v1/staff/bookings/{id}",
		"POST /api/v1/staff/bookings",
		"POST /api/v1/staff/bookings/{id}/combos",
		"PUT /api/v1/staff/bookings/{id}",
		"GET /api/v1/staff/payments",
		"GET /api/v1/staff/payments/{id}",
		"GET /api/v1/staff/payments/booking/{bookingId}",
		"POST /api/v1/staff/payments",
		"PUT /api/v1/staff/payments/{id}",
		"GET /api/v1/staff/users",
		"GET /api/v1/staff/users/{id}",
		"POST /api/v1/staff/users",
	} {
		if !routes[mustExist] {
			t.Errorf("missing expected route %q", mustExist)
		}
	}
	for _, forbidden := range []string{
		"GET /api/v1/admin/festivals/{id}",
		"POST /api/v1/staff/payments/{id}/refund",
		"DELETE /api/v1/staff/payments/{id}",
		"DELETE /api/v1/staff/bookings/{id}",
		"PUT /api/v1/staff/users/{id}",
		"DELETE /api/v1/staff/users/{id}",
	} {
		if routes[forbidden] {
			t.Errorf("%s must not be registered", forbidden)
		}
	}

	tokFor := func(email string) string {
		tok, tokErr := jwtSvc.GenerateAccessToken(email)
		if tokErr != nil {
			t.Fatalf("GenerateAccessToken(%s): %v", email, tokErr)
		}
		return "Bearer " + tok
	}

	// Confirm RequireRole("ADMIN") remains attached to admincatalog, adminvenue, and adminops groups.
	for _, path := range []string{
		"/api/v1/admin/actors",
		"/api/v1/admin/cinemas",
		"/api/v1/admin/price-tickets",
		"/api/v1/admin/combos",
		"/api/v1/admin/promotions",
		"/api/v1/admin/users",
		"/api/v1/admin/dashboard/revenue-7days",
		"/api/v1/admin/bookings",
		"/api/v1/admin/payments",
		"/api/v1/admin/refunds",
		"/api/v1/admin/loyalty/config",
		"/api/v1/admin/loyalty/members",
	} {
		for _, tc := range []struct {
			name   string
			header string
			want   int
		}{
			{"anonymous", "", http.StatusUnauthorized},
			{"role_user", tokFor("user@cinema.vn"), http.StatusForbidden},
			{"role_staff", tokFor("staff@cinema.vn"), http.StatusForbidden},
		} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("GET %s [%s] = %d, want %d (body=%s)", path, tc.name, rec.Code, tc.want, rec.Body.String())
			}
		}
	}

	// Confirm Wave 4 USER/auth routes reject anonymous (401) and USER-only routes reject STAFF (403).
	for _, tc := range []struct {
		method string
		path   string
		header string
		want   int
	}{
		{http.MethodGet, "/api/v1/bookings/my", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/bookings/my", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/bookings", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/bookings", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/notifications", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/notifications/unread-count", "", http.StatusUnauthorized},
		// Wave 5A RBAC smoke checks
		{http.MethodPost, "/api/v1/payments/initiate?bookingId=1", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/payments/initiate?bookingId=1", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/payments/initiate?bookingId=1", tokFor("admin@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/payments/sepay/create?bookingId=1", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/payments/payos/check-status/1", tokFor("admin@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/payments/mock-success/1", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/loyalty/redeem/1", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/loyalty/redeem/1", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/loyalty/redeem/1", tokFor("admin@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/loyalty/me", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/loyalty/history", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/loyalty/tiers", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/admin/refunds/1/approve", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/payments/1/refund", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPut, "/api/v1/admin/loyalty/config", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/loyalty/members/3/adjust", tokFor("user@cinema.vn"), http.StatusForbidden},
		// Wave 5B RBAC smoke checks (STAFF/ADMIN allowed; anon 401; USER 403; STAFF blocked on admin mutations)
		{http.MethodPost, "/api/v1/staff/checkin?qrCode=x", "", http.StatusUnauthorized},
		{http.MethodPost, "/api/v1/staff/checkin?qrCode=x", tokFor("user@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/staff/bookings", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/staff/bookings", tokFor("user@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/staff/payments", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/staff/payments", tokFor("user@cinema.vn"), http.StatusForbidden},
		{http.MethodGet, "/api/v1/staff/users", "", http.StatusUnauthorized},
		{http.MethodGet, "/api/v1/staff/users", tokFor("user@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/combos", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/price-tickets", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/admin/users", tokFor("staff@cinema.vn"), http.StatusForbidden},
		{http.MethodPost, "/api/v1/auth/register-staff", tokFor("staff@cinema.vn"), http.StatusForbidden},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d, want %d (body=%s)", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}
