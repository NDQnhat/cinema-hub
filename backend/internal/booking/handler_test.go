package booking

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
)

type staticLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l staticLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func setupRouterTest(t *testing.T) (http.Handler, *fakeRepo, sqlmock.Sqlmock, *SeatEventHub, *security.JWTService) {
	t.Helper()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	repo := newFakeRepo()
	seedShowtimeAndSeats(repo, now)
	active := true
	repo.ssRows[1] = &ShowtimeSeatRecord{ID: 1, ShowtimeID: 100, SeatID: 1, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 1, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}
	repo.ssRows[2] = &ShowtimeSeatRecord{ID: 2, ShowtimeID: 100, SeatID: 2, Status: domain.ShowtimeSeatStatusAvailable, HasSeat: true, SeatRoomID: 10, SeatRow: "A", SeatNumber: 2, SeatTypeID: ptrI64(1), SeatExtra: 10000, SeatIsActive: &active}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "BK0000000001", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "BK0000000002", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 120000, Status: domain.BookingStatusPaid, ExpiresAt: now.Add(10 * time.Minute)}
	repo.payments[2] = &PaymentRecord{ID: 2, BookingID: 2, Status: domain.PaymentStatusSuccess, Amount: 120000}
	repo.bookings[3] = &BookingRecord{ID: 3, BookingCode: "BK0000000003", UserID: ptrI64(1), ShowtimeID: ptrI64(100), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(-1 * time.Minute)}
	repo.notifs[1] = &NotificationRecord{ID: 1, UserID: ptrI64(1), Title: "T", Message: "M", Type: domain.NotificationTypeBooking}

	svc, mock, hub, _, _ := newTestService(t, repo, now)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	loader := staticLoader{
		users: map[string]*security.AuthPrincipal{
			"alice@cinema.vn": {ID: 1, Email: "alice@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
			"bob@cinema.vn":   {ID: 2, Email: "bob@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
			"staff@cinema.vn": {ID: 3, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"admin@cinema.vn": {ID: 4, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
		},
	}
	handler := NewHandler(svc, hub, silent)
	router := server.NewRouter(server.Dependencies{
		Config:     &config.Config{CORSAllowedOrigins: config.DefaultCORSAllowedOrigins},
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  now,
		Registrars: []server.RouteRegistrar{handler},
	})
	return router, repo, mock, hub, jwtSvc
}

func TestHandlerRBACAndIDORMatrixAll21Routes(t *testing.T) {
	router, _, mock, _, jwtSvc := setupRouterTest(t)
	tok := func(email string) string {
		s, err := jwtSvc.GenerateAccessToken(email)
		if err != nil {
			t.Fatalf("token %s: %v", email, err)
		}
		return "Bearer " + s
	}

	// Unauthenticated 401 on all 19 protected routes.
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/bookings/my"},
		{http.MethodGet, "/api/v1/bookings/1"},
		{http.MethodPost, "/api/v1/bookings"},
		{http.MethodPut, "/api/v1/bookings/1/confirm"},
		{http.MethodPut, "/api/v1/bookings/1/cancel"},
		{http.MethodPut, "/api/v1/bookings/1/expire"},
		{http.MethodPost, "/api/v1/bookings/2/refund-request"},
		{http.MethodGet, "/api/v1/bookings/2/refund-request"},
		{http.MethodGet, "/api/v1/notifications"},
		{http.MethodGet, "/api/v1/notifications/unread-count"},
		{http.MethodPatch, "/api/v1/notifications/1/read"},
		{http.MethodPatch, "/api/v1/notifications/read-all"},
		{http.MethodDelete, "/api/v1/notifications/1"},
		{http.MethodGet, "/api/v1/admin/bookings"},
		{http.MethodGet, "/api/v1/admin/bookings/1"},
		{http.MethodGet, "/api/v1/admin/bookings/user/1"},
		{http.MethodPost, "/api/v1/admin/bookings"},
		{http.MethodPut, "/api/v1/admin/bookings/1"},
		{http.MethodDelete, "/api/v1/admin/bookings/1"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("anon %s %s = %d, want 401", tc.method, tc.path, rec.Code)
		}
	}

	// STAFF blocked on ALL Booking & AdminBooking routes, allowed on Notification routes.
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/api/v1/bookings/my", http.StatusForbidden},
		{http.MethodGet, "/api/v1/bookings/1", http.StatusForbidden},
		{http.MethodPost, "/api/v1/bookings", http.StatusForbidden},
		{http.MethodPut, "/api/v1/bookings/1/confirm", http.StatusForbidden},
		{http.MethodPut, "/api/v1/bookings/1/cancel", http.StatusForbidden},
		{http.MethodPut, "/api/v1/bookings/1/expire", http.StatusForbidden},
		{http.MethodPost, "/api/v1/bookings/2/refund-request", http.StatusForbidden},
		{http.MethodGet, "/api/v1/bookings/2/refund-request", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/bookings", http.StatusForbidden},
		{http.MethodGet, "/api/v1/notifications/unread-count", http.StatusOK},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", tok("staff@cinema.vn"))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("STAFF %s %s = %d, want %d (body=%s)", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}

	// USER blocked on /admin/bookings*; ADMIN blocked on USER-only routes.
	for _, tc := range []struct {
		email, method, path string
		want                int
	}{
		{"alice@cinema.vn", http.MethodGet, "/api/v1/admin/bookings", http.StatusForbidden},
		{"alice@cinema.vn", http.MethodPost, "/api/v1/admin/bookings", http.StatusForbidden},
		{"admin@cinema.vn", http.MethodGet, "/api/v1/bookings/my", http.StatusForbidden},
		{"admin@cinema.vn", http.MethodPost, "/api/v1/bookings", http.StatusForbidden},
		{"admin@cinema.vn", http.MethodPut, "/api/v1/bookings/1/cancel", http.StatusForbidden},
		{"admin@cinema.vn", http.MethodPut, "/api/v1/bookings/1/expire", http.StatusForbidden},
		{"admin@cinema.vn", http.MethodPost, "/api/v1/bookings/2/refund-request", http.StatusForbidden},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", tok(tc.email))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s %s = %d, want %d", tc.email, tc.method, tc.path, rec.Code, tc.want)
		}
	}

	// IDOR: GET /bookings/1 returns 403 WITH code=ACCESS_DENIED; service-layer IDOR returns 403 WITHOUT code.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookings/1", nil)
	req.Header.Set("Authorization", tok("bob@cinema.vn"))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"code":"ACCESS_DENIED"`) {
		t.Fatalf("GET /bookings/1 IDOR = %d body=%s", rec.Code, rec.Body.String())
	}

	mock.ExpectBegin()
	mock.ExpectRollback()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/bookings/1/cancel", nil)
	req.Header.Set("Authorization", tok("bob@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), `"code"`) {
		t.Fatalf("PUT /bookings/1/cancel IDOR = %d body=%s", rec.Code, rec.Body.String())
	}

	// Invalid status query param -> 400.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/bookings/my?status=BOGUS", nil)
	req.Header.Set("Authorization", tok("alice@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid status query = %d, want 400", rec.Code)
	}
}

func TestHandlerHappyPathsAndSSEThroughRouterMiddleware(t *testing.T) {
	router, _, mock, hub, jwtSvc := setupRouterTest(t)
	tok := func(email string) string {
		s, _ := jwtSvc.GenerateAccessToken(email)
		return "Bearer " + s
	}

	// Public GET seats
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/seats/showtime/100", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"seat_code":"A1"`) {
		t.Fatalf("GET /seats/showtime/100 = %d body=%s", rec.Code, rec.Body.String())
	}

	// POST /bookings ignores spoofed user_id and returns 201.
	mock.ExpectBegin()
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bookings", bytes.NewBufferString(`{"user_id":999,"showtime_id":100,"seat_ids":[1,2],"final_amount":1}`))
	req.Header.Set("Authorization", tok("alice@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"user_id":1`) || !strings.Contains(rec.Body.String(), `"final_amount":180000`) {
		t.Fatalf("POST /bookings = %d body=%s", rec.Code, rec.Body.String())
	}

	// POST /admin/bookings requires user_id.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/bookings", bytes.NewBufferString(`{"showtime_id":100,"seat_ids":[1]}`))
	req.Header.Set("Authorization", tok("admin@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "userId is required") {
		t.Fatalf("POST /admin/bookings missing userId = %d body=%s", rec.Code, rec.Body.String())
	}

	// PUT /bookings/3/expire returns ASCII message verbatim.
	mock.ExpectBegin()
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/bookings/3/expire", nil)
	req.Header.Set("Authorization", tok("alice@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Don dat ve da het han") {
		t.Fatalf("PUT /bookings/3/expire = %d body=%s", rec.Code, rec.Body.String())
	}

	// POST /bookings/2/refund-request returns 201 when bank details are provided.
	mock.ExpectBegin()
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bookings/2/refund-request", bytes.NewBufferString(`{"reason":"Need refund","bank_bin":"970422","bank_name":"MB Bank","bank_account_no":"0123456789","bank_account_name":"ALICE"}`))
	req.Header.Set("Authorization", tok("alice@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /bookings/2/refund-request = %d body=%s", rec.Code, rec.Body.String())
	}

	// PATCH /notifications/read-all returns updated_count.
	mock.ExpectBegin()
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/notifications/read-all", nil)
	req.Header.Set("Authorization", tok("alice@cinema.vn"))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var env struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if rec.Code != http.StatusOK || env.Data["updated_count"] == nil {
		t.Fatalf("PATCH /notifications/read-all = %d body=%s", rec.Code, rec.Body.String())
	}

	// SSE stream through full server.NewRouter middleware (Compress + NoCacheAPI + Recoverer) with Accept-Encoding: gzip!
	ts := httptest.NewServer(router)
	defer ts.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sseReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/v1/seats/showtime/100/stream", nil)
	sseReq.Header.Set("Accept-Encoding", "gzip")
	resp, err := ts.Client().Do(sseReq)
	if err != nil {
		t.Fatalf("SSE through router failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if ce := resp.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("SSE MUST bypass gzip compression, got Content-Encoding=%q", ce)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("SSE MUST override NoCacheAPI Cache-Control to no-cache, got %q", cc)
	}
	rd := bufio.NewReader(resp.Body)
	line1, _ := rd.ReadString('\n')
	line2, _ := rd.ReadString('\n')
	_, _ = rd.ReadString('\n')
	if line1 != "event: connected\n" || line2 != "data: OK\n" {
		t.Fatalf("unexpected initial SSE lines: %q %q", line1, line2)
	}
	hub.Publish(100, 1, domain.ShowtimeSeatStatusBooked)
	line3, _ := rd.ReadString('\n')
	line4, _ := rd.ReadString('\n')
	if line3 != "event: seat-update\n" || !strings.Contains(line4, `"BOOKED"`) {
		t.Fatalf("unexpected SSE update through router: %q %q", line3, line4)
	}
	cancel()
}
