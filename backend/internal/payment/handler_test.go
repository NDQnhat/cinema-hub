package payment

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/mail"
	"cinema-hub-backend-go/internal/security"
	"cinema-hub-backend-go/internal/server"

	"github.com/DATA-DOG/go-sqlmock"
)

type staticUserLoader struct {
	users map[string]*security.AuthPrincipal
}

func (l staticUserLoader) LoadByEmail(_ context.Context, email string) (*security.AuthPrincipal, error) {
	return l.users[email], nil
}

func newTestPaymentRouter(t *testing.T, mockEnabled bool, now time.Time) (http.Handler, *fakeRepo, *fakeHooks, sqlmock.Sqlmock, *security.JWTService, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &config.Config{
		CORSAllowedOrigins:   append([]string(nil), config.DefaultCORSAllowedOrigins...),
		PayOSChecksumKey:     "payos-test-secret",
		PaymentWebhookSecret: "legacy-test-secret",
		PaymentMockEnabled:   mockEnabled,
		SepayBankCode:        "MB",
		SepayAccountNo:       "0123456789",
	}
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	mailSvc := mail.NewService(cfg, silent)
	templates := mail.NewTemplateRenderer("Cinema Hub", "support@cinema.vn")
	payOSClient := NewPayOSClient(cfg, silent)
	sePayClient := NewSePayClient(cfg, silent)

	paymentSvc := NewPaymentService(db, repo, hooks, payOSClient, sePayClient, cfg, silent, WithPaymentNow(func() time.Time { return now }))
	refundSvc := NewRefundService(db, repo, hooks, mailSvc, templates, silent, WithRefundNow(func() time.Time { return now }))
	loyaltySvc := NewLoyaltyService(db, repo, silent, WithLoyaltyNow(func() time.Time { return now }))
	h := NewHandler(paymentSvc, refundSvc, loyaltySvc, silent)

	loader := staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn": {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@cinema.vn": {ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":  {ID: 5, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
			"other@cinema.vn": {ID: 6, Email: "other@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}

	router := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  now,
		Registrars: []server.RouteRegistrar{h},
	})
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = mailSvc.Close(ctx)
		_ = db.Close()
	}
	return router, repo, hooks, mock, jwtSvc, cleanup
}

func TestHandlerAll26RoutesMockToggleOptionalBodiesAndUseNumber(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	router, repo, _, mock, jwtSvc, cleanup := newTestPaymentRouter(t, false, now)
	defer cleanup()

	tok := func(email string) string {
		s, err := jwtSvc.GenerateAccessToken(email)
		if err != nil {
			t.Fatalf("GenerateAccessToken: %v", err)
		}
		return "Bearer " + s
	}
	doReq := func(method, path, auth, body string) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, rdr)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	repo.users[1] = &UserRecord{ID: 1, Email: "admin@cinema.vn", FullName: "Admin"}
	repo.users[2] = &UserRecord{ID: 2, Email: "staff@cinema.vn", FullName: "Staff Two"}
	repo.users[5] = &UserRecord{ID: 5, Email: "user@cinema.vn", FullName: "User Five"}
	repo.bookings[10] = &BookingRecord{ID: 10, BookingCode: "BK10", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	repo.bookings[11] = &BookingRecord{ID: 11, BookingCode: "BK11", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPaid, ExpiresAt: now.Add(10 * time.Minute)}
	repo.payments[1] = &PaymentRecord{ID: 1, BookingID: 11, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_1000000000012"), Amount: 100000, Status: domain.PaymentStatusPending}
	repo.payments[20] = &PaymentRecord{ID: 20, BookingID: 11, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_BK11"), Amount: 100000, Status: domain.PaymentStatusSuccess}
	repo.refundReqs[1] = &booking.RefundRequestRecord{ID: 1, BookingID: ptrI64(11), UserID: ptrI64(5), PaymentID: ptrI64(20), Amount: 100000, Reason: "r", Status: domain.RefundRequestStatusPending, CreatedAt: now}
	repo.loyaltyCfg = &LoyaltyConfigRecord{LoyaltyConfigRecord: booking.DefaultLoyaltyConfig()}
	repo.loyaltyProfs[5] = &LoyaltyMemberRecord{UserID: 5, CurrentPoints: 100, TotalEarned: 100, TotalSpend: 100000, TotalTickets: 1, Tier: domain.LoyaltyTierBronze}

	// Missing bookingId query param -> 400 MISSING_PARAMETER.
	rec := doReq(http.MethodPost, "/api/v1/payments/sepay/create", tok("user@cinema.vn"), "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "MISSING_PARAMETER") {
		t.Fatalf("expected 400 MISSING_PARAMETER, got %d %s", rec.Code, rec.Body.String())
	}

	// Invalid status enum on GET /admin/refunds -> 400 VALIDATION_ERROR.
	rec = doReq(http.MethodGet, "/api/v1/admin/refunds?status=BOGUS", tok("admin@cinema.vn"), "")
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "VALIDATION_ERROR") {
		t.Fatalf("expected 400 VALIDATION_ERROR, got %d %s", rec.Code, rec.Body.String())
	}

	// Mock disabled -> 404 with success:true and NO data field (PaymentController.java:104-107).
	rec = doReq(http.MethodPost, "/api/v1/payments/mock-success/10", tok("user@cinema.vn"), "")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"success":true`) ||
		!strings.Contains(rec.Body.String(), "Endpoint not available") || strings.Contains(rec.Body.String(), `"data"`) {
		t.Fatalf("expected 404 success:true no-data, got %d %s", rec.Code, rec.Body.String())
	}

	// SePay create with camelCase query param bookingId.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/payments/sepay/create?bookingId=10", tok("user@cinema.vn"), "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"transfer_content":"MOVBK10"`) {
		t.Fatalf("sepay create failed: %d %s", rec.Code, rec.Body.String())
	}

	// PayOS webhook with huge integer orderCode preserves digits via UseNumber().
	data := map[string]any{"orderCode": json.Number("1000000000012"), "amount": json.Number("100000"), "code": "00"}
	canon, _ := buildPayOSSignatureData(data)
	sig := hmacSHA256Hex("payos-test-secret", canon)
	whBody := `{"success":true,"data":{"orderCode":1000000000012,"amount":100000,"code":"00"},"signature":"` + sig + `"}`
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/payments/payos/webhook", "", whBody)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "payOS webhook processed") {
		t.Fatalf("payOS webhook UseNumber failed: %d %s", rec.Code, rec.Body.String())
	}

	// Loyalty history emits empty [] (never null).
	rec = doReq(http.MethodGet, "/api/v1/loyalty/history?page=0&size=20", tok("user@cinema.vn"), "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("loyalty history empty array failed: %d %s", rec.Code, rec.Body.String())
	}

	// STAFF allowed on GET /loyalty/me, blocked (403) on /loyalty/redeem & /admin/*.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec = doReq(http.MethodGet, "/api/v1/loyalty/me", tok("staff@cinema.vn"), ""); rec.Code != http.StatusOK {
		t.Fatalf("STAFF GET /loyalty/me = %d %s", rec.Code, rec.Body.String())
	}
	for _, path := range []string{"/api/v1/admin/payments", "/api/v1/admin/refunds", "/api/v1/admin/loyalty/config"} {
		if rec = doReq(http.MethodGet, path, tok("staff@cinema.vn"), ""); rec.Code != http.StatusForbidden {
			t.Fatalf("STAFF GET %s = %d, want 403", path, rec.Code)
		}
	}

	// Admin POST /admin/payments returns 201 Created.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/admin/payments", tok("admin@cinema.vn"), `{"booking_id":10,"transaction_code":"ADM_HTTP_1","amount":100000,"status":"PENDING"}`)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "Created successfully") {
		t.Fatalf("POST /admin/payments = %d %s", rec.Code, rec.Body.String())
	}

	// Admin refund approve accepts empty HTTP body.
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/admin/refunds/1/approve", tok("admin@cinema.vn"), "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"APPROVED"`) {
		t.Fatalf("POST /admin/refunds/1/approve empty body = %d %s", rec.Code, rec.Body.String())
	}

	// Admin direct refund accepts {"admin_note": null}.
	repo.bookings[12] = &BookingRecord{ID: 12, BookingCode: "BK12", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPaid}
	repo.payments[3] = &PaymentRecord{ID: 3, BookingID: 12, Provider: domain.PaymentProviderCash, TransactionCode: strPtr("CASH_12"), Amount: 100000, Status: domain.PaymentStatusSuccess}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/admin/payments/3/refund", tok("admin@cinema.vn"), `{"admin_note":null}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Refunded successfully") {
		t.Fatalf("POST /admin/payments/3/refund null note = %d %s", rec.Code, rec.Body.String())
	}

	// Admin reject accepts {} empty object.
	repo.refundReqs[2] = &booking.RefundRequestRecord{ID: 2, BookingID: ptrI64(11), UserID: ptrI64(5), PaymentID: ptrI64(2), Amount: 100000, Reason: "r2", Status: domain.RefundRequestStatusPending, CreatedAt: now}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = doReq(http.MethodPost, "/api/v1/admin/refunds/2/reject", tok("admin@cinema.vn"), `{}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"REJECTED"`) {
		t.Fatalf("POST /admin/refunds/2/reject {} = %d %s", rec.Code, rec.Body.String())
	}

	// Mock enabled -> 200 OK.
	routerMockOn, repoOn, _, mockOn, jwtOn, cleanupOn := newTestPaymentRouter(t, true, now)
	defer cleanupOn()
	repoOn.bookings[10] = &BookingRecord{ID: 10, BookingCode: "MK10", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	tokOn, _ := jwtOn.GenerateAccessToken("user@cinema.vn")
	mockOn.ExpectBegin()
	mockOn.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/payments/mock-success/"+strconv.Itoa(10), nil)
	req.Header.Set("Authorization", "Bearer "+tokOn)
	recOn := httptest.NewRecorder()
	routerMockOn.ServeHTTP(recOn, req)
	if recOn.Code != http.StatusOK || !strings.Contains(recOn.Body.String(), "Payment marked as SUCCESS") {
		t.Fatalf("mock enabled failed: %d %s", recOn.Code, recOn.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
	if err := mockOn.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock(on) unmet: %v", err)
	}
}

func TestHandlerAll16PreviouslyUncoveredRoutes(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	payOSSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"code":"00","desc":"ok","data":{"status":"PAID","orderCode":700}}`)
			return
		}
		_, _ = io.WriteString(w, `{"code":"00","desc":"ok","data":{"checkoutUrl":"https://pay.payos.vn/h","orderCode":701,"paymentLinkId":"pl_h","status":"PENDING"}}`)
	}))
	defer payOSSrv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	cfg := &config.Config{
		CORSAllowedOrigins:   append([]string(nil), config.DefaultCORSAllowedOrigins...),
		PayOSAPIURL:          payOSSrv.URL,
		PayOSClientID:        "cid",
		PayOSAPIKey:          "key",
		PayOSChecksumKey:     "payos-test-secret",
		PayOSReturnURL:       "https://cinemahub.vn/payment/result",
		PayOSCancelURL:       "https://cinemahub.vn/payment/result",
		PaymentWebhookSecret: "legacy-test-secret",
		SepayBankCode:        "MB",
		SepayAccountNo:       "0123456789",
	}
	jwtSvc, err := security.NewJWTService(config.DevFallbackJWTSecret, 15*time.Minute, time.Hour)
	if err != nil {
		t.Fatalf("NewJWTService: %v", err)
	}
	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	mailSvc := mail.NewService(cfg, silent)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = mailSvc.Close(ctx)
	}()
	templates := mail.NewTemplateRenderer("Cinema Hub", "support@cinema.vn")
	payOSClient := NewPayOSClient(cfg, silent)
	sePayClient := NewSePayClient(cfg, silent)

	paymentSvc := NewPaymentService(db, repo, hooks, payOSClient, sePayClient, cfg, silent, WithPaymentNow(func() time.Time { return now }))
	refundSvc := NewRefundService(db, repo, hooks, mailSvc, templates, silent, WithRefundNow(func() time.Time { return now }))
	loyaltySvc := NewLoyaltyService(db, repo, silent, WithLoyaltyNow(func() time.Time { return now }))
	h := NewHandler(paymentSvc, refundSvc, loyaltySvc, silent)

	loader := staticUserLoader{
		users: map[string]*security.AuthPrincipal{
			"admin@cinema.vn": {ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true},
			"staff@cinema.vn": {ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true},
			"user@cinema.vn":  {ID: 5, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
			"other@cinema.vn": {ID: 6, Email: "other@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true},
		},
	}
	router := server.NewRouter(server.Dependencies{
		Config:     cfg,
		DB:         db,
		JWT:        jwtSvc,
		UserLoader: loader,
		Logger:     silent,
		StartedAt:  now,
		Registrars: []server.RouteRegistrar{h},
	})

	tok := func(email string) string {
		s, err := jwtSvc.GenerateAccessToken(email)
		if err != nil {
			t.Fatalf("GenerateAccessToken: %v", err)
		}
		return "Bearer " + s
	}
	doReq := func(method, path, auth, body string) *httptest.ResponseRecorder {
		var rdr io.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, rdr)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	repo.users[5] = &UserRecord{ID: 5, Email: "user@cinema.vn", FullName: "User Five"}
	repo.bookings[10] = &BookingRecord{ID: 10, BookingCode: "H10", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.bookings[11] = &BookingRecord{ID: 11, BookingCode: "H11", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.bookings[12] = &BookingRecord{ID: 12, BookingCode: "H12", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	existingPayOSRaw := `{"payOsPaymentLink":{"checkoutUrl":"https://pay.payos.vn/reused10"}}`
	repo.payments[10] = &PaymentRecord{ID: 10, BookingID: 10, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_10"), Amount: 100000, Status: domain.PaymentStatusPending, RawResponse: &existingPayOSRaw}
	repo.payments[11] = &PaymentRecord{ID: 11, BookingID: 11, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_700"), Amount: 100000, Status: domain.PaymentStatusPending}
	repo.payments[12] = &PaymentRecord{ID: 12, BookingID: 12, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_H12"), Amount: 100000, Status: domain.PaymentStatusPending, CreatedAt: &now, UpdatedAt: &now}
	repo.payments[13] = &PaymentRecord{ID: 13, BookingID: 12, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("LG_H13"), Amount: 100000, Status: domain.PaymentStatusPending}
	repo.payments[14] = &PaymentRecord{ID: 14, BookingID: 12, Provider: domain.PaymentProviderCash, TransactionCode: strPtr("DEL_14"), Amount: 100000, Status: domain.PaymentStatusPending}
	repo.refundReqs[1] = &booking.RefundRequestRecord{ID: 1, BookingID: ptrI64(10), UserID: ptrI64(5), PaymentID: ptrI64(10), Amount: 100000, Reason: "r", Status: domain.RefundRequestStatusPending, CreatedAt: now}
	repo.loyaltyCfg = &LoyaltyConfigRecord{LoyaltyConfigRecord: booking.DefaultLoyaltyConfig()}
	repo.loyaltyProfs[5] = &LoyaltyMemberRecord{UserID: 5, CurrentPoints: 100, TotalEarned: 100, TotalSpend: 100000, TotalTickets: 1, Tier: domain.LoyaltyTierBronze}

	// #1 POST /payments/initiate (reused link)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPost, "/api/v1/payments/initiate?bookingId=10", tok("user@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "reused10") {
		t.Fatalf("#1 initiatePayment = %d %s", rec.Code, rec.Body.String())
	}

	// #3 POST /payments/payos/create (calls PayOS httptest server)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPost, "/api/v1/payments/payos/create?bookingId=11", tok("user@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "https://pay.payos.vn/h") {
		t.Fatalf("#3 createPayOSPayment = %d %s", rec.Code, rec.Body.String())
	}

	// #4 GET /payments/sepay/check-status/{orderCode} (throttled PENDING)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodGet, "/api/v1/payments/sepay/check-status/H12", tok("user@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":"PENDING"`) {
		t.Fatalf("#4 checkSePayStatus = %d %s", rec.Code, rec.Body.String())
	}

	// #5 GET /payments/payos/check-status/{orderCode}: IDOR 403 then owner 200 SUCCESS
	mock.ExpectBegin()
	mock.ExpectRollback()
	if rec := doReq(http.MethodGet, "/api/v1/payments/payos/check-status/700", tok("other@cinema.vn"), ""); rec.Code != http.StatusForbidden {
		t.Fatalf("#5 IDOR = %d %s, want 403", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodGet, "/api/v1/payments/payos/check-status/700", tok("user@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":"SUCCESS"`) {
		t.Fatalf("#5 checkPayOSStatus = %d %s", rec.Code, rec.Body.String())
	}

	// #7 POST /payments/webhook (legacy HMAC-SHA512 invalid 403 then valid 200)
	if rec := doReq(http.MethodPost, "/api/v1/payments/webhook", "", `{"transactionCode":"LG_H13","vnp_ResponseCode":"00","vnp_SecureHash":"bad"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("#7 bad sig = %d, want 403", rec.Code)
	}
	legacySig := hmacSHA512Hex("legacy-test-secret", "transactionCode=LG_H13&vnp_Amount=100000&vnp_ResponseCode=00")
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPost, "/api/v1/payments/webhook", "", `{"transactionCode":"LG_H13","vnp_Amount":"100000","vnp_ResponseCode":"00","vnp_SecureHash":"`+legacySig+`"}`); rec.Code != http.StatusOK {
		t.Fatalf("#7 legacy webhook = %d %s", rec.Code, rec.Body.String())
	}

	// #11 GET /loyalty/tiers
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodGet, "/api/v1/loyalty/tiers", tok("staff@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"silver_multiplier":1.10`) {
		t.Fatalf("#11 getLoyaltyTiers = %d %s", rec.Code, rec.Body.String())
	}

	// #12 POST /loyalty/redeem/{bookingId} (STAFF 403, USER 200)
	if rec := doReq(http.MethodPost, "/api/v1/loyalty/redeem/10", tok("staff@cinema.vn"), `{"points":10}`); rec.Code != http.StatusForbidden {
		t.Fatalf("#12 STAFF redeem = %d, want 403", rec.Code)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPost, "/api/v1/loyalty/redeem/10", tok("user@cinema.vn"), `{"points":10}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"points_used":10`) {
		t.Fatalf("#12 redeemPoints = %d %s", rec.Code, rec.Body.String())
	}

	// #13 GET /admin/payments, #14 GET /admin/payments/{id}, #15 GET /admin/payments/booking/{bookingId}
	if rec := doReq(http.MethodGet, "/api/v1/admin/payments", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PAYOS_10") {
		t.Fatalf("#13 adminGetAllPayments = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodGet, "/api/v1/admin/payments/10", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":10`) {
		t.Fatalf("#14 adminGetPaymentByID = %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodGet, "/api/v1/admin/payments/booking/12", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "SEPAY_H12") {
		t.Fatalf("#15 adminGetPaymentsByBooking = %d %s", rec.Code, rec.Body.String())
	}

	// #17 PUT /admin/payments/{id}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPut, "/api/v1/admin/payments/14", tok("admin@cinema.vn"), `{"booking_id":12,"transaction_code":"DEL_14_UPD","amount":100000,"status":"PENDING"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "DEL_14_UPD") {
		t.Fatalf("#17 adminUpdatePayment = %d %s", rec.Code, rec.Body.String())
	}

	// #19 DELETE /admin/payments/{id}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodDelete, "/api/v1/admin/payments/14", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Deleted successfully") {
		t.Fatalf("#19 adminDeletePayment = %d %s", rec.Code, rec.Body.String())
	}

	// #20 GET /admin/refunds (valid status=PENDING)
	if rec := doReq(http.MethodGet, "/api/v1/admin/refunds?status=PENDING", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"PENDING"`) {
		t.Fatalf("#20 adminGetRefundRequests = %d %s", rec.Code, rec.Body.String())
	}

	// #23 GET /admin/loyalty/config, #24 PUT /admin/loyalty/config
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodGet, "/api/v1/admin/loyalty/config", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"platinum_multiplier":1.50`) {
		t.Fatalf("#23 adminGetLoyaltyConfig = %d %s", rec.Code, rec.Body.String())
	}
	cfgBody := `{"vnd_per_point":10000,"point_redeem_value_vnd":1000,"max_redeem_percent":50,"silver_min_points":100,"silver_min_spend":0,"silver_min_tickets":5,"silver_multiplier":1.10,"gold_min_points":500,"gold_min_spend":1000000,"gold_min_tickets":20,"gold_multiplier":1.25,"platinum_min_points":1000,"platinum_min_spend":3000000,"platinum_min_tickets":50,"platinum_multiplier":1.50}`
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPut, "/api/v1/admin/loyalty/config", tok("admin@cinema.vn"), cfgBody); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Cập nhật cấu hình thành viên thành công") {
		t.Fatalf("#24 adminUpdateLoyaltyConfig = %d %s", rec.Code, rec.Body.String())
	}

	// #25 GET /admin/loyalty/members
	if rec := doReq(http.MethodGet, "/api/v1/admin/loyalty/members", tok("admin@cinema.vn"), ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"email":"user@cinema.vn"`) {
		t.Fatalf("#25 adminGetLoyaltyMembers = %d %s", rec.Code, rec.Body.String())
	}

	// #26 POST /admin/loyalty/members/{userId}/adjust (STAFF 403, 248-rune 400, valid 200)
	if rec := doReq(http.MethodPost, "/api/v1/admin/loyalty/members/5/adjust", tok("staff@cinema.vn"), `{"delta":5,"reason":"ok"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("#26 STAFF adjust = %d, want 403", rec.Code)
	}
	tooLong := strings.Repeat("ă", 248)
	if rec := doReq(http.MethodPost, "/api/v1/admin/loyalty/members/5/adjust", tok("admin@cinema.vn"), `{"delta":5,"reason":"`+tooLong+`"}`); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "247") {
		t.Fatalf("#26 248-rune adjust = %d %s, want 400", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if rec := doReq(http.MethodPost, "/api/v1/admin/loyalty/members/5/adjust", tok("admin@cinema.vn"), `{"delta":15,"reason":"Bonus"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"current_points":105`) {
		t.Fatalf("#26 adminAdjustPoints = %d %s", rec.Code, rec.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}
