package adminops

import (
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

	"cinema-hub-backend-go/internal/cache"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type staticUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l staticUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func newTestRouter(t *testing.T, repo Repository, now time.Time) (http.Handler, *security.JWTService, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &config.Config{CORSAllowedOrigins: append([]string(nil), config.DefaultCORSAllowedOrigins...)}
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	enc := security.NewBCryptEncoder(bcrypt.MinCost)
	svc := NewService(db, repo, enc, WithClock(func() time.Time { return now }))
	h := NewHandler(svc, silent)

	loader := staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn":    {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"disabled@cinema.vn": {ID: 4, Email: "disabled@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: false},
			"staff@cinema.vn":    {ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":     {ID: 3, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}

	router := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		Cache:      cache.NewManager(),
		Mail:       mail.NewService(cfg, silent),
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  now,
		Registrars: []server.RouteRegistrar{h},
	})
	return router, jwtSvc, mock, func() { _ = db.Close() }
}

func bearer(t *testing.T, jwtSvc *security.JWTService, email string) string {
	t.Helper()
	tok, err := jwtSvc.GenerateAccessToken(email)
	if err != nil {
		t.Fatalf("GenerateAccessToken(%s): %v", email, err)
	}
	return "Bearer " + tok
}

func TestHandler_All24RoutesRegisteredAndFailClosedRBAC(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	active := true
	stID := int64(2)
	surcharge := int64(25000)
	stock := 10
	used := 0
	repo := &fakeRepo{
		listPriceConfigsFn: func(_ context.Context) ([]PriceConfigRecord, error) {
			return []PriceConfigRecord{{ID: 1, DayType: domain.PriceDayTypeWeekday, TimeSlot: domain.TimeSlotMorning, SeatTypeID: &stID, HallType: domain.HallTypeTwoD, SurchargeAmount: &surcharge}}, nil
		},
		getPriceConfigFn: func(_ context.Context, _ int32) (*PriceConfigRecord, error) {
			return &PriceConfigRecord{ID: 1, DayType: domain.PriceDayTypeWeekday, TimeSlot: domain.TimeSlotMorning, SeatTypeID: &stID, HallType: domain.HallTypeTwoD, SurchargeAmount: &surcharge}, nil
		},
		getPriceConfigForUpdateFn: func(_ context.Context, _ int32) (*PriceConfigRecord, error) {
			return &PriceConfigRecord{ID: 1, DayType: domain.PriceDayTypeWeekday, TimeSlot: domain.TimeSlotMorning, SeatTypeID: &stID, HallType: domain.HallTypeTwoD, SurchargeAmount: &surcharge}, nil
		},
		listConcessionsFn: func(_ context.Context) ([]ConcessionRecord, error) {
			return []ConcessionRecord{{ID: 1, Name: "Combo", Price: 100000, Category: domain.ConcessionCategoryCombo, IsActive: &active, Stock: &stock}}, nil
		},
		getConcessionForUpdateFn: func(_ context.Context, _ int64) (*ConcessionRecord, error) {
			return &ConcessionRecord{ID: 1, Name: "Combo", Price: 100000, Category: domain.ConcessionCategoryCombo, IsActive: &active, Stock: &stock}, nil
		},
		listPromotionsFn: func(_ context.Context) ([]PromotionRecord, error) {
			return []PromotionRecord{{ID: 1, Code: "SALE", DiscountType: domain.DiscountTypePercent, DiscountValue: 10, UsedCount: &used, StartTime: now, EndTime: now.Add(time.Hour), IsActive: &active}}, nil
		},
		getPromotionFn: func(_ context.Context, _ int64) (*PromotionRecord, error) {
			return &PromotionRecord{ID: 1, Code: "SALE", DiscountType: domain.DiscountTypePercent, DiscountValue: 10, UsedCount: &used, StartTime: now, EndTime: now.Add(time.Hour), IsActive: &active}, nil
		},
		getPromotionForUpdateFn: func(_ context.Context, _ int64) (*PromotionRecord, error) {
			return &PromotionRecord{ID: 1, Code: "SALE", DiscountType: domain.DiscountTypePercent, DiscountValue: 10, UsedCount: &used, StartTime: now, EndTime: now.Add(time.Hour), IsActive: &active}, nil
		},
		listUsersFn: func(_ context.Context) ([]UserRecord, error) {
			return []UserRecord{{ID: 2, Email: "u@cinema.vn", FullName: "User", IsActive: &active}}, nil
		},
		getUserFn: func(_ context.Context, _ int64) (*UserRecord, error) {
			return &UserRecord{ID: 2, Email: "u@cinema.vn", FullName: "User", IsActive: &active}, nil
		},
		getUserForUpdateFn: func(_ context.Context, _ int64) (*UserRecord, error) {
			return &UserRecord{ID: 2, Email: "u@cinema.vn", FullName: "User", IsActive: &active}, nil
		},
	}

	router, jwtSvc, mock, closeFn := newTestRouter(t, repo, now)
	defer closeFn()

	routes := make(map[string]bool)
	if err := chi.Walk(router.(chi.Routes), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/api/v1/admin/") {
			routes[method+" "+route] = true
		}
		return nil
	}); err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}
	if len(routes) != 24 {
		t.Fatalf("registered adminops routes = %d, want 24 (%v)", len(routes), routes)
	}

	adminTok := bearer(t, jwtSvc, "admin@cinema.vn")
	disabledTok := bearer(t, jwtSvc, "disabled@cinema.vn")
	staffTok := bearer(t, jwtSvc, "staff@cinema.vn")
	userTok := bearer(t, jwtSvc, "user@cinema.vn")

	priceBody := `{"day_type":"WEEKDAY","time_slot":"MORNING","seat_type_id":2,"hall_type":"TWO_D","surcharge_amount":0}`
	comboBody := `{"name":"Combo 1","price":50000,"category":"COMBO"}`
	stockBody := `{"delta":5}`
	promoBody := `{"code":"NEW10","discount_type":"PERCENT","discount_value":10,"start_time":"2026-12-26T00:00:00","end_time":"2026-12-31T00:00:00"}`
	userBody := `{"email":"new@cinema.vn","password":"Secret123!","full_name":"New User"}`

	cases := []struct {
		method string
		path   string
		body   string
		status int
		tx     bool
	}{
		{"GET", "/api/v1/admin/price-tickets", "", 200, false},
		{"GET", "/api/v1/admin/price-tickets/1", "", 200, false},
		{"POST", "/api/v1/admin/price-tickets", priceBody, 201, true},
		{"PUT", "/api/v1/admin/price-tickets/1", priceBody, 200, true},
		{"DELETE", "/api/v1/admin/price-tickets/1", "", 200, true},
		{"GET", "/api/v1/admin/combos", "", 200, false},
		{"POST", "/api/v1/admin/combos", comboBody, 201, true},
		{"PUT", "/api/v1/admin/combos/1", comboBody, 200, true},
		{"PATCH", "/api/v1/admin/combos/1/stock", stockBody, 200, true},
		{"DELETE", "/api/v1/admin/combos/1", "", 200, true},
		{"GET", "/api/v1/admin/promotions", "", 200, false},
		{"GET", "/api/v1/admin/promotions/1", "", 200, false},
		{"POST", "/api/v1/admin/promotions", promoBody, 201, true},
		{"PUT", "/api/v1/admin/promotions/1", promoBody, 200, true},
		{"DELETE", "/api/v1/admin/promotions/1", "", 200, true},
		{"GET", "/api/v1/admin/users", "", 200, false},
		{"GET", "/api/v1/admin/users/2", "", 200, false},
		{"POST", "/api/v1/admin/users", userBody, 201, true},
		{"PUT", "/api/v1/admin/users/2", userBody, 200, true},
		{"DELETE", "/api/v1/admin/users/2", "", 200, true},
		{"PUT", "/api/v1/admin/users/2/ban", "", 200, true},
		{"PUT", "/api/v1/admin/users/2/unban", "", 200, true},
		{"GET", "/api/v1/admin/dashboard/revenue-7days", "", 200, false},
		{"GET", "/api/v1/admin/dashboard/top-movies", "", 200, false},
	}

	for _, tc := range cases {
		for _, auth := range []struct {
			name string
			hdr  string
			want int
		}{
			{"anon", "", http.StatusUnauthorized},
			{"invalid", "Bearer not-a-jwt", http.StatusUnauthorized},
			{"disabled_admin", disabledTok, http.StatusUnauthorized},
			{"user", userTok, http.StatusForbidden},
			{"staff", staffTok, http.StatusForbidden},
		} {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if auth.hdr != "" {
				req.Header.Set("Authorization", auth.hdr)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != auth.want {
				t.Errorf("%s %s [%s] = %d, want %d (body=%s)", tc.method, tc.path, auth.name, rec.Code, auth.want, rec.Body.String())
			}
		}

		if tc.tx {
			mock.ExpectBegin()
			mock.ExpectCommit()
		}
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", adminTok)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Errorf("%s %s [admin] = %d, want %d (body=%s)", tc.method, tc.path, rec.Code, tc.status, rec.Body.String())
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHandler_ContractDetailsVietnameseMessagesAndErrorMapping(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	active := true
	repo := &fakeRepo{
		getConcessionForUpdateFn: func(_ context.Context, _ int64) (*ConcessionRecord, error) {
			s := 1
			return &ConcessionRecord{ID: 2, Name: "Coke", Price: 30000, Category: domain.ConcessionCategoryDrink, IsActive: &active, Stock: &s}, nil
		},
		hasBookingConcessionsFn: func(_ context.Context, _ int64) (bool, error) { return true, nil },
		listUsersFn: func(_ context.Context) ([]UserRecord, error) {
			return []UserRecord{{ID: 2, Email: "a@b.com", FullName: "A", IsActive: &active}}, nil
		},
		getPromotionForUpdateFn: func(_ context.Context, _ int64) (*PromotionRecord, error) {
			return &PromotionRecord{ID: 5, Code: "USED", DiscountType: domain.DiscountTypeFixedAmount, DiscountValue: 5000, StartTime: now, EndTime: now.Add(time.Hour)}, nil
		},
		deletePromotionFn: func(_ context.Context, _ int64) error {
			return &mysql.MySQLError{Number: 1451, Message: "fk constraint"}
		},
		findTopMoviesByTicketCountFn: func(_ context.Context, _ int) ([]TopMovieRow, error) {
			return []TopMovieRow{{MovieID: 7, Title: "Flow", TicketCount: 0, Revenue: 0}}, nil
		},
	}

	router, jwtSvc, mock, closeFn := newTestRouter(t, repo, now)
	defer closeFn()
	adminTok := bearer(t, jwtSvc, "admin@cinema.vn")

	// Soft-delete combo returns exact Vietnamese message and both booleans.
	mock.ExpectBegin()
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/combos/2", nil)
	req.Header.Set("Authorization", adminTok)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 ||
		!strings.Contains(rec.Body.String(), `"deleted":false,"deactivated":true`) ||
		!strings.Contains(rec.Body.String(), "Combo đã có lịch sử đặt vé nên đã chuyển sang trạng thái ngừng bán") {
		t.Fatalf("soft delete combo resp = %d %s", rec.Code, rec.Body.String())
	}

	// Non-combo DELETE omits data field.
	mock.ExpectBegin()
	mock.ExpectRollback()
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/admin/promotions/5", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "Cannot complete request because related data still exists.") {
		t.Fatalf("FK 1451 delete promo resp = %d %s", rec.Code, rec.Body.String())
	}

	// int32 overflow on price-tickets/{id} -> 400 VALIDATION_ERROR.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/price-tickets/2147483648", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "VALIDATION_ERROR") {
		t.Fatalf("int32 overflow resp = %d %s", rec.Code, rec.Body.String())
	}

	// Non-integer limit on top-movies -> 400 VALIDATION_ERROR.
	for _, bad := range []string{"abc", "1.5", ""} {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard/top-movies?limit="+bad, nil)
		req.Header.Set("Authorization", adminTok)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "VALIDATION_ERROR") {
			t.Errorf("limit=%q resp = %d %s", bad, rec.Code, rec.Body.String())
		}
	}

	// top-movies emits exact camelCase Java Map keys including 0.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard/top-movies?limit=5", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"movieId":7,"title":"Flow","ticketCount":0,"revenue":0`) {
		t.Fatalf("top-movies resp = %d %s", rec.Code, rec.Body.String())
	}

	// revenue-7days emits revenue:0 on empty days.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard/revenue-7days", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var revEnv struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &revEnv); err != nil {
		t.Fatalf("unmarshal revenue: %v", err)
	}
	if rec.Code != 200 || len(revEnv.Data) != 7 || revEnv.Data[0]["revenue"].(float64) != 0 {
		t.Fatalf("revenue-7days resp = %d %s", rec.Code, rec.Body.String())
	}

	// Users list never leaks password_hash or provider_id.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "password_hash") || strings.Contains(rec.Body.String(), "provider_id") {
		t.Fatalf("users resp leaked fields or failed: %d %s", rec.Code, rec.Body.String())
	}

	// Delete price config omits data field.
	repo.deletePriceConfigFn = func(_ context.Context, _ int32) error { return nil }
	stID := int64(1)
	repo.getPriceConfigForUpdateFn = func(_ context.Context, _ int32) (*PriceConfigRecord, error) {
		return &PriceConfigRecord{ID: 1, DayType: domain.PriceDayTypeWeekday, TimeSlot: domain.TimeSlotMorning, SeatTypeID: &stID, HallType: domain.HallTypeTwoD}, nil
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/admin/price-tickets/1", nil)
	req.Header.Set("Authorization", adminTok)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"data"`) || !strings.Contains(rec.Body.String(), `"Deleted successfully"`) {
		t.Fatalf("delete price config resp = %d %s", rec.Code, rec.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
