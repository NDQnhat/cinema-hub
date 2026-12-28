package staff

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/adminops"
	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/payment"
	"cinema-hub-backend-go/internal/security"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
)

type fakePaymentService struct {
	allResp      []payment.PaymentResponse
	getResp      *payment.PaymentResponse
	byBkResp     []payment.PaymentResponse
	createReq    *payment.PaymentRequest
	createResp   *payment.PaymentResponse
	createErr    error
	partialID    int64
	partialReq   *payment.PaymentRequest
	partialCalls int
	partialResp  *payment.PaymentResponse
}

func (f *fakePaymentService) GetAllPayments(_ context.Context) ([]payment.PaymentResponse, error) {
	return f.allResp, nil
}
func (f *fakePaymentService) GetPaymentByID(_ context.Context, id int64) (*payment.PaymentResponse, error) {
	if f.getResp != nil {
		return f.getResp, nil
	}
	return &payment.PaymentResponse{ID: id, Provider: domain.PaymentProviderCash, Amount: 0}, nil
}
func (f *fakePaymentService) GetPaymentsByBookingID(_ context.Context, _ int64) ([]payment.PaymentResponse, error) {
	return f.byBkResp, nil
}
func (f *fakePaymentService) CreateStaffCounterPayment(_ context.Context, req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	f.createReq = req
	if f.createErr != nil {
		return nil, f.createErr
	}
	if req.Status != nil && *req.Status == domain.PaymentStatusRefunded {
		return nil, domain.NewForbiddenException("Chỉ ADMIN mới có quyền hoàn tiền")
	}
	if f.createResp != nil {
		return f.createResp, nil
	}
	st := domain.PaymentStatusSuccess
	return &payment.PaymentResponse{ID: 42, Provider: domain.PaymentProviderCash, Amount: 90000, Status: &st}, nil
}
func (f *fakePaymentService) UpdateStaffCounterPayment(_ context.Context, id int64, req *payment.PaymentRequest) (*payment.PaymentResponse, error) {
	f.partialCalls++
	f.partialID = id
	f.partialReq = req
	if f.partialResp != nil {
		return f.partialResp, nil
	}
	st := domain.PaymentStatusSuccess
	return &payment.PaymentResponse{ID: id, Provider: domain.PaymentProviderCash, Amount: 90000, Status: &st}, nil
}

func newTestRouter(t *testing.T) (chi.Router, *fakeStaffRepo, *fakeBookingService, *fakePaymentService, *fakeUserService, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	future := now.Add(2 * time.Hour)
	repo := newFakeStaffRepo()
	repo.usersExist[2] = true
	repo.usersExist[1] = true
	repo.bookings[10] = &LockedBooking{ID: 10, ShowtimeID: ptrI64(55), Status: domain.BookingStatusPaid, ExpiresAt: future}
	repo.bookings[500] = &LockedBooking{ID: 500, Status: domain.BookingStatusPending, FinalAmount: 90000, ExpiresAt: future}
	repo.concessions[3] = &LockedConcession{ID: 3, Name: "Combo 1", Price: 50000, Stock: 10, IsActive: ptrBool(true)}
	repo.showtimes[55] = &ShowtimeCheckInfo{Status: domain.ShowtimeStatusScheduled, EndTime: &future}
	repo.detailBooking[20] = ptrI64(10)
	repo.tickets[100] = &LockedTicket{ID: 100, BookingDetailID: ptrI64(20), TicketCode: "TK-100", QRToken: "tok-100", Status: domain.TicketStatusValid, CheckedIn: ptrBool(false)}
	repo.ticketsByToken["tok-100"] = &TicketScanTarget{TicketID: 100, BookingID: ptrI64(10)}

	bookingSvc := &fakeBookingService{}
	paymentSvc := &fakePaymentService{}
	userSvc := &fakeUserService{}
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := NewService(db, repo, bookingSvc, userSvc, security.NewBCryptEncoder(4), WithNow(func() time.Time { return now }), WithLogger(silent))
	h := NewHandler(svc, bookingSvc, paymentSvc, userSvc, silent)

	r := chi.NewRouter()
	r.Route("/api/v1", func(sub chi.Router) {
		h.RegisterRoutes(sub)
	})
	return r, repo, bookingSvc, paymentSvc, userSvc, mock, func() { _ = db.Close() }
}

func withPrincipal(req *http.Request, p *security.AuthPrincipal) *http.Request {
	if p == nil {
		return req
	}
	return req.WithContext(security.ContextWithPrincipal(req.Context(), p))
}

func TestStaffRoutesCountAndForbiddenRoutesAbsent(t *testing.T) {
	r, _, _, _, _, _, done := newTestRouter(t)
	defer done()

	routes := make(map[string]bool)
	if err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		routes[method+" "+route] = true
		return nil
	}); err != nil {
		t.Fatalf("chi.Walk: %v", err)
	}
	if len(routes) != 15 {
		t.Fatalf("expected 15 staff routes, got %d: %v", len(routes), routes)
	}
	for _, forbidden := range []string{
		"POST /api/v1/staff/payments/{id}/refund",
		"DELETE /api/v1/staff/payments/{id}",
		"DELETE /api/v1/staff/bookings/{id}",
		"PUT /api/v1/staff/users/{id}",
		"DELETE /api/v1/staff/users/{id}",
	} {
		if routes[forbidden] {
			t.Errorf("forbidden route %q MUST NOT exist", forbidden)
		}
	}
}

func TestStaffPortalSecurityAndAll15Endpoints(t *testing.T) {
	r, repo, bookingSvc, paymentSvc, userSvc, mock, done := newTestRouter(t)
	defer done()

	staffP := &security.AuthPrincipal{ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true}
	adminP := &security.AuthPrincipal{ID: 1, Email: "admin@cinema.vn", Roles: []string{"ROLE_ADMIN"}, Active: true}
	userP := &security.AuthPrincipal{ID: 3, Email: "user@cinema.vn", Roles: []string{"ROLE_USER"}, Active: true}

	// RBAC fail-closed sweep across all 15 routes: anon -> 401, USER -> 403.
	allRoutes := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/staff/checkin?qrCode=tok-100"},
		{http.MethodPost, "/api/v1/staff/checkin/upload"},
		{http.MethodGet, "/api/v1/staff/bookings"},
		{http.MethodGet, "/api/v1/staff/bookings/1"},
		{http.MethodPost, "/api/v1/staff/bookings"},
		{http.MethodPost, "/api/v1/staff/bookings/1/combos?concessionId=3&quantity=1"},
		{http.MethodPut, "/api/v1/staff/bookings/1"},
		{http.MethodGet, "/api/v1/staff/payments"},
		{http.MethodGet, "/api/v1/staff/payments/1"},
		{http.MethodGet, "/api/v1/staff/payments/booking/1"},
		{http.MethodPost, "/api/v1/staff/payments"},
		{http.MethodPut, "/api/v1/staff/payments/1"},
		{http.MethodGet, "/api/v1/staff/users"},
		{http.MethodGet, "/api/v1/staff/users/1"},
		{http.MethodPost, "/api/v1/staff/users"},
	}
	for _, rt := range allRoutes {
		recAnon := httptest.NewRecorder()
		r.ServeHTTP(recAnon, httptest.NewRequest(rt.method, rt.path, nil))
		if recAnon.Code != http.StatusUnauthorized {
			t.Errorf("%s %s [anon] = %d, want 401", rt.method, rt.path, recAnon.Code)
		}
		recUser := httptest.NewRecorder()
		r.ServeHTTP(recUser, withPrincipal(httptest.NewRequest(rt.method, rt.path, nil), userP))
		if recUser.Code != http.StatusForbidden {
			t.Errorf("%s %s [USER] = %d, want 403", rt.method, rt.path, recUser.Code)
		}
	}

	// StaffPortalSecurityTest: PUT /staff/payments/{id} REFUNDED with null booking_id/transaction_code -> 403 before validation!
	rec := httptest.NewRecorder()
	req := withPrincipal(httptest.NewRequest(http.MethodPut, "/api/v1/staff/payments/1", strings.NewReader(`{"status":"REFUNDED","booking_id":null,"transaction_code":null}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), MsgStaffPaymentRefundBlocked) {
		t.Fatalf("PUT /staff/payments/1 REFUNDED = %d body=%s", rec.Code, rec.Body.String())
	}
	if paymentSvc.partialCalls != 0 {
		t.Fatalf("payment service must NOT be called on REFUNDED block")
	}

	// Partial non-refund update works without booking_id/transaction_code.
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPut, "/api/v1/staff/payments/1", strings.NewReader(`{"status":"SUCCESS"}`)), adminP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || paymentSvc.partialCalls != 1 || paymentSvc.partialID != 1 {
		t.Fatalf("PUT /staff/payments/1 partial = %d calls=%d body=%s", rec.Code, paymentSvc.partialCalls, rec.Body.String())
	}

	// POST /staff/payments REFUNDED -> 403 (fail-closed, consistent with PUT /staff/payments/{id}).
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/payments", strings.NewReader(`{"booking_id":10,"transaction_code":"T1","status":"REFUNDED"}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /staff/payments REFUNDED = %d, want 403 body=%s", rec.Code, rec.Body.String())
	}

	// POST /staff/payments CASH/SEPAY -> 201.
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/payments", strings.NewReader(`{"booking_id":10,"provider":"SEPAY","transaction_code":"POS-1","amount":90000,"status":"SUCCESS"}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"Created successfully"`) {
		t.Fatalf("POST /staff/payments = %d body=%s", rec.Code, rec.Body.String())
	}

	// GET empty lists emit [] (never null/omitted).
	for _, path := range []string{"/api/v1/staff/bookings", "/api/v1/staff/payments", "/api/v1/staff/payments/booking/99", "/api/v1/staff/users"} {
		rec = httptest.NewRecorder()
		r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodGet, path, nil), staffP))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":[]`) {
			t.Errorf("GET %s expected 200 with data:[], got %d body=%s", path, rec.Code, rec.Body.String())
		}
	}

	// GET /staff/payments/{id} preserves amount: 0.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodGet, "/api/v1/staff/payments/5", nil), staffP))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"amount":0`) {
		t.Fatalf("GET /staff/payments/5 expected amount:0 preserved, got %d body=%s", rec.Code, rec.Body.String())
	}

	// StaffPortalSecurityTest: PUT /staff/bookings/{id} REFUNDED -> 403 without service call!
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPut, "/api/v1/staff/bookings/10", strings.NewReader(`{"status":"REFUNDED"}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), MsgStaffBookingRefundBlocked) {
		t.Fatalf("PUT /staff/bookings/10 REFUNDED = %d body=%s", rec.Code, rec.Body.String())
	}
	if len(bookingSvc.updateCalls) != 0 {
		t.Fatalf("bookingService.UpdateBookingStatus must NOT be called on REFUNDED")
	}

	// PUT /staff/bookings/{id} non-REFUNDED omits data field.
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPut, "/api/v1/staff/bookings/10", strings.NewReader(`{"status":"CONFIRMED"}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"data":`) {
		t.Fatalf("PUT /staff/bookings/10 CONFIRMED expected 200 without data, got %d body=%s", rec.Code, rec.Body.String())
	}

	// POST /staff/bookings walk-in (user_id null) -> 201.
	repo.usersByEmail[WalkInEmail] = 77
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/bookings", strings.NewReader(`{"user_id":null,"showtime_id":1,"seat_ids":[10]}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated || bookingSvc.lastCreateUserID != 77 {
		t.Fatalf("POST /staff/bookings walk-in = %d userID=%d body=%s", rec.Code, bookingSvc.lastCreateUserID, rec.Body.String())
	}

	// POST /staff/bookings/{id}/combos query param validation & happy path.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/bookings/500/combos", nil), staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"MISSING_PARAMETER"`) {
		t.Fatalf("expected MISSING_PARAMETER, got %d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/bookings/500/combos?concessionId=3&quantity=0", nil), staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"VALIDATION_ERROR"`) {
		t.Fatalf("expected VALIDATION_ERROR for quantity=0, got %d body=%s", rec.Code, rec.Body.String())
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/bookings/500/combos?concessionId=3&quantity=2", nil), staffP))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Thêm combo vào đơn vé thành công"`) {
		t.Fatalf("POST /staff/bookings/500/combos = %d body=%s", rec.Code, rec.Body.String())
	}

	// StaffPortalSecurityTest: POST /staff/users sanitizes role_id=1 and is_active=false and generates password.
	rec = httptest.NewRecorder()
	req = withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/users", strings.NewReader(`{"email":"new@test.com","phone":"0901112222","password":null,"full_name":"Khách Mới","role_id":1,"is_active":false}`)), staffP)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /staff/users = %d body=%s", rec.Code, rec.Body.String())
	}
	if userSvc.capturedCreate.RoleID != nil || userSvc.capturedCreate.IsActive == nil || !*userSvc.capturedCreate.IsActive || userSvc.capturedCreate.Password == nil || *userSvc.capturedCreate.Password == "" {
		t.Fatalf("POST /staff/users did not sanitize payload: %+v", userSvc.capturedCreate)
	}

	// GET /staff/users/{id} preserves is_active: false.
	userSvc.getByIDResp = adminops.UserResponse{ID: 88, Email: "c@test.com", FullName: "C", IsActive: ptrBool(false)}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodGet, "/api/v1/staff/users/88", nil), staffP))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"is_active":false`) {
		t.Fatalf("GET /staff/users/88 expected is_active:false preserved, got %d body=%s", rec.Code, rec.Body.String())
	}

	// POST /staff/checkin via query param missing / blank / form / valid.
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin", nil), staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"MISSING_PARAMETER"`) {
		t.Fatalf("POST /staff/checkin missing qrCode = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin?qrCode=%20", nil), staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"VALIDATION_ERROR"`) {
		t.Fatalf("POST /staff/checkin blank qrCode = %d body=%s", rec.Code, rec.Body.String())
	}

	mock.ExpectBegin()
	mock.ExpectCommit()
	formBody := url.Values{"qrCode": {"tok-100"}}.Encode()
	formReq := httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin", strings.NewReader(formBody))
	formReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(formReq, staffP))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Check-in successfully"`) {
		t.Fatalf("POST /staff/checkin form = %d body=%s", rec.Code, rec.Body.String())
	}
	var env struct {
		Data booking.TicketResponse `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Data.Status != domain.TicketStatusUsed {
		t.Fatalf("unexpected checkin response JSON: %s err=%v", rec.Body.String(), err)
	}
}

func TestStaffCheckInUploadMultipartHandler(t *testing.T) {
	r, repo, _, _, _, mock, done := newTestRouter(t)
	defer done()
	staffP := &security.AuthPrincipal{ID: 2, Email: "staff@cinema.vn", Roles: []string{"ROLE_STAFF"}, Active: true}

	makeMultipart := func(fieldName, fileName string, content []byte) (*bytes.Buffer, string) {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		if fieldName != "" {
			part, err := w.CreateFormFile(fieldName, fileName)
			if err != nil {
				t.Fatalf("CreateFormFile: %v", err)
			}
			_, _ = part.Write(content)
		}
		_ = w.Close()
		return &body, w.FormDataContentType()
	}

	// Missing Content-Type / non-multipart -> 400 MsgQRImageRequired.
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin/upload", nil), staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), MsgQRImageRequired) {
		t.Fatalf("missing Content-Type = %d body=%s", rec.Code, rec.Body.String())
	}

	// Missing qrImage field -> 400.
	body, ct := makeMultipart("wrong", "qr.png", []byte("x"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin/upload", body)
	req.Header.Set("Content-Type", ct)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(req, staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), MsgQRImageRequired) {
		t.Fatalf("missing qrImage = %d body=%s", rec.Code, rec.Body.String())
	}

	// Oversized multipart body (> 6 MiB envelope) -> 400.
	bigBody, bigCT := makeMultipart("qrImage", "big.png", make([]byte, MaxQRImageEnvelopeBytes+100))
	req = httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin/upload", bigBody)
	req.Header.Set("Content-Type", bigCT)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(req, staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), MsgQRImageTooLarge) {
		t.Fatalf("oversized envelope = %d body=%s", rec.Code, rec.Body.String())
	}

	// Oversized file payload inside envelope (5 MiB + 1 byte) -> 400.
	midBody, midCT := makeMultipart("qrImage", "mid.png", make([]byte, MaxQRImageBytes+1))
	req = httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin/upload", midBody)
	req.Header.Set("Content-Type", midCT)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(req, staffP))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), MsgQRImageTooLarge) {
		t.Fatalf("oversized file = %d body=%s", rec.Code, rec.Body.String())
	}

	// Valid QR PNG upload -> 200 Check-in successfully.
	mock.ExpectBegin()
	mock.ExpectCommit()
	qrPNG := newQRCodeImage(t, "tok-100", "png")
	okBody, okCT := makeMultipart("qrImage", "qr.png", qrPNG)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/staff/checkin/upload", okBody)
	req.Header.Set("Content-Type", okCT)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, withPrincipal(req, staffP))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Check-in successfully"`) {
		t.Fatalf("valid QR PNG upload = %d body=%s", rec.Code, rec.Body.String())
	}
	if repo.tickets[100].Status != domain.TicketStatusUsed {
		t.Fatalf("expected ticket marked USED")
	}
}
