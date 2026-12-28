package payment

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

type fakeRepo struct {
	mu sync.Mutex

	users         map[int64]*UserRecord
	bookings      map[int64]*BookingRecord
	payments      map[int64]*PaymentRecord
	nextPayID     int64
	refundReqs    map[int64]*booking.RefundRequestRecord
	auditLogs     []AuditLogRecord
	loyaltyCfg    *LoyaltyConfigRecord
	loyaltyProfs  map[int64]*LoyaltyMemberRecord
	pointLogs     []PointLogRecord
	nextLogID     int64
	lockOrder     []string
	onBeforeTx    func()
	onInsertAudit func()
	sePayLocks    map[int64]*sync.Mutex
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:        make(map[int64]*UserRecord),
		bookings:     make(map[int64]*BookingRecord),
		payments:     make(map[int64]*PaymentRecord),
		nextPayID:    1,
		refundReqs:   make(map[int64]*booking.RefundRequestRecord),
		loyaltyProfs: make(map[int64]*LoyaltyMemberRecord),
		nextLogID:    1,
		sePayLocks:   make(map[int64]*sync.Mutex),
	}
}

func (f *fakeRepo) FindUserByID(_ context.Context, id int64) (*UserRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	u := f.users[id]
	if u == nil {
		return nil, nil
	}
	cp := *u
	return &cp, nil
}

func (f *fakeRepo) LockBookingByID(_ context.Context, id int64) (*BookingRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "booking")
	b := f.bookings[id]
	if b == nil {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (f *fakeRepo) UpdateBookingStatus(_ context.Context, id int64, status domain.BookingStatus) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.bookings[id]; b != nil {
		b.Status = status
	}
	return nil
}

func (f *fakeRepo) UpdateBookingRedemption(_ context.Context, id int64, pointsUsed int, pointsDiscount, finalAmount int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if b := f.bookings[id]; b != nil {
		b.PointsUsed = pointsUsed
		b.PointsDiscount = pointsDiscount
		b.FinalAmount = finalAmount
	}
	return nil
}

func (f *fakeRepo) FailPendingPaymentsByBookingID(_ context.Context, bookingID int64, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.payments {
		if p.BookingID == bookingID && p.Status == domain.PaymentStatusPending {
			p.Status = domain.PaymentStatusFailed
			t := now
			p.UpdatedAt = &t
		}
	}
	return nil
}

func (f *fakeRepo) FindPaymentBookingID(_ context.Context, id int64) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.payments[id]
	if p == nil {
		return nil, nil
	}
	bid := p.BookingID
	return &bid, nil
}

func (f *fakeRepo) FindPaymentBookingIDByTxCode(_ context.Context, txCode string) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.payments {
		if p.TransactionCode != nil && *p.TransactionCode == txCode {
			bid := p.BookingID
			return &bid, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) FindSePayCandidateByBookingCode(_ context.Context, bookingCode string) (*SePayCandidate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var bestSePay *PaymentRecord
	for _, p := range f.payments {
		b := f.bookings[p.BookingID]
		if b == nil || b.BookingCode != bookingCode {
			continue
		}
		if p.Provider == domain.PaymentProviderSePay {
			if bestSePay == nil || p.ID > bestSePay.ID {
				bestSePay = p
			}
		}
	}
	if bestSePay == nil {
		return nil, nil
	}
	return &SePayCandidate{PaymentID: bestSePay.ID, BookingID: bestSePay.BookingID}, nil
}

func (f *fakeRepo) HasOtherPendingPayment(_ context.Context, bookingID, excludePaymentID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.payments {
		if p.BookingID == bookingID && p.ID != excludePaymentID && p.Status == domain.PaymentStatusPending {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) FindPendingRefundRequestIDByBookingID(_ context.Context, bookingID int64) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var bestID int64
	for _, rr := range f.refundReqs {
		if rr.BookingID != nil && *rr.BookingID == bookingID && rr.Status == domain.RefundRequestStatusPending {
			if rr.ID > bestID {
				bestID = rr.ID
			}
		}
	}
	if bestID == 0 {
		return nil, nil
	}
	return &bestID, nil
}

func (f *fakeRepo) FindPaymentByTxCode(_ context.Context, txCode string) (*PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.payments {
		if p.TransactionCode != nil && *p.TransactionCode == txCode {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) LockPaymentByID(_ context.Context, id int64) (*PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "payment")
	p := f.payments[id]
	if p == nil {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) LockPaymentByTxCode(_ context.Context, txCode string) (*PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "payment")
	for _, p := range f.payments {
		if p.TransactionCode != nil && *p.TransactionCode == txCode {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (f *fakeRepo) ExistsTransactionCode(_ context.Context, txCode string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.payments {
		if p.TransactionCode != nil && *p.TransactionCode == txCode {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) WithSePayTxLock(ctx context.Context, sePayTxID int64, fn func(ctx context.Context) error) error {
	f.mu.Lock()
	if f.sePayLocks == nil {
		f.sePayLocks = make(map[int64]*sync.Mutex)
	}
	lk := f.sePayLocks[sePayTxID]
	if lk == nil {
		lk = &sync.Mutex{}
		f.sePayLocks[sePayTxID] = lk
	}
	f.mu.Unlock()

	lk.Lock()
	defer lk.Unlock()
	return fn(ctx)
}

func (f *fakeRepo) ExistsSuccessSePayTxID(_ context.Context, sePayTxID int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	want := strconv.FormatInt(sePayTxID, 10)
	for _, p := range f.payments {
		if p.Status != domain.PaymentStatusSuccess || p.RawResponse == nil {
			continue
		}
		var root struct {
			SePayTransaction struct {
				ID json.RawMessage `json:"id"`
			} `json:"sepayTransaction"`
		}
		if err := json.Unmarshal([]byte(*p.RawResponse), &root); err != nil {
			continue
		}
		got := strings.Trim(strings.TrimSpace(string(root.SePayTransaction.ID)), `"`)
		if got == want {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) FindFirstSuccessPaymentIDByBookingID(_ context.Context, bookingID int64) (*int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var found *int64
	for _, p := range f.payments {
		if p.BookingID == bookingID && p.Status == domain.PaymentStatusSuccess {
			if found == nil || p.ID < *found {
				id := p.ID
				found = &id
			}
		}
	}
	return found, nil
}

func (f *fakeRepo) hydratePaymentLocked(p *PaymentRecord) PaymentRecord {
	cp := *p
	if b := f.bookings[p.BookingID]; b != nil {
		code := b.BookingCode
		fa := b.FinalAmount
		cp.BookingCode = &code
		cp.BookingFinalAmount = &fa
		if b.UserID != nil {
			if u := f.users[*b.UserID]; u != nil {
				fn := u.FullName
				em := u.Email
				cp.UserFullName = &fn
				cp.UserEmail = &em
			}
		}
	}
	return cp
}

func (f *fakeRepo) FindAllPaymentsWithDetails(_ context.Context) ([]PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]PaymentRecord, 0, len(f.payments))
	for _, p := range f.payments {
		out = append(out, f.hydratePaymentLocked(p))
	}
	return out, nil
}

func (f *fakeRepo) FindPaymentByIDWithDetails(_ context.Context, id int64) (*PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.payments[id]
	if p == nil {
		return nil, nil
	}
	cp := f.hydratePaymentLocked(p)
	return &cp, nil
}

func (f *fakeRepo) FindPaymentsByBookingIDWithDetails(_ context.Context, bookingID int64) ([]PaymentRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]PaymentRecord, 0)
	for _, p := range f.payments {
		if p.BookingID == bookingID {
			out = append(out, f.hydratePaymentLocked(p))
		}
	}
	return out, nil
}

func (f *fakeRepo) InsertPayment(_ context.Context, p *PaymentRecord) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.nextPayID
	f.nextPayID++
	cp := *p
	cp.ID = id
	f.payments[id] = &cp
	return id, nil
}

func (f *fakeRepo) UpdatePayment(_ context.Context, p *PaymentRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *p
	f.payments[p.ID] = &cp
	return nil
}

func (f *fakeRepo) DeletePaymentByID(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.payments, id)
	return nil
}

func (f *fakeRepo) LockRefundRequestByID(_ context.Context, id int64) (*booking.RefundRequestRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "refund_request")
	rr := f.refundReqs[id]
	if rr == nil {
		return nil, nil
	}
	cp := *rr
	return &cp, nil
}

func (f *fakeRepo) FindRefundRequestByIDWithDetails(_ context.Context, id int64) (*booking.RefundRequestRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rr := f.refundReqs[id]
	if rr == nil {
		return nil, nil
	}
	cp := f.hydrateRefundLocked(rr)
	return &cp, nil
}

func (f *fakeRepo) hydrateRefundLocked(rr *booking.RefundRequestRecord) booking.RefundRequestRecord {
	cp := *rr
	if rr.BookingID != nil {
		if b := f.bookings[*rr.BookingID]; b != nil {
			code := b.BookingCode
			cp.BookingCode = &code
		}
	}
	if rr.UserID != nil {
		if u := f.users[*rr.UserID]; u != nil {
			fn := u.FullName
			em := u.Email
			cp.UserFullName = &fn
			cp.UserEmail = &em
		}
	}
	if rr.ReviewedByID != nil {
		if adm := f.users[*rr.ReviewedByID]; adm != nil {
			fn := adm.FullName
			cp.ReviewedByName = &fn
		}
	}
	return cp
}

func (f *fakeRepo) FindAllRefundRequestsWithDetails(_ context.Context, status *domain.RefundRequestStatus) ([]booking.RefundRequestRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]booking.RefundRequestRecord, 0)
	for _, rr := range f.refundReqs {
		if status != nil && rr.Status != *status {
			continue
		}
		out = append(out, f.hydrateRefundLocked(rr))
	}
	return out, nil
}

func (f *fakeRepo) UpdateRefundRequestDecision(_ context.Context, id int64, status domain.RefundRequestStatus, adminNote string, reviewedBy int64, reviewedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rr := f.refundReqs[id]; rr != nil {
		rr.Status = status
		note := adminNote
		rr.AdminNote = &note
		rb := reviewedBy
		rr.ReviewedByID = &rb
		rt := reviewedAt
		rr.ReviewedAt = &rt
	}
	return nil
}

func (f *fakeRepo) UpdateRefundRejectionCode(_ context.Context, id int64, code *string, updatedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rr := f.refundReqs[id]; rr != nil {
		if code != nil && strings.TrimSpace(*code) != "" {
			c := strings.ToUpper(strings.TrimSpace(*code))
			rr.RejectionReasonCode = &c
		}
		t := updatedAt
		rr.UpdatedAt = &t
	}
	return nil
}

func (f *fakeRepo) UpdateRefundProof(_ context.Context, id int64, publicID, format string, uploadedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if rr := f.refundReqs[id]; rr != nil {
		p := publicID
		fm := format
		t := uploadedAt
		rr.ProofPublicID = &p
		rr.ProofFormat = &fm
		rr.ProofUploadedAt = &t
		rr.UpdatedAt = &t
	}
	return nil
}

func (f *fakeRepo) InsertAuditLog(_ context.Context, entry AuditLogRecord) error {
	f.mu.Lock()
	cb := f.onInsertAudit
	f.auditLogs = append(f.auditLogs, entry)
	f.mu.Unlock()
	if cb != nil {
		cb()
	}
	return nil
}

func (f *fakeRepo) FindLoyaltyConfig(_ context.Context) (*LoyaltyConfigRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loyaltyCfg == nil {
		return nil, nil
	}
	cp := *f.loyaltyCfg
	return &cp, nil
}

func (f *fakeRepo) InsertDefaultLoyaltyConfig(_ context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loyaltyCfg == nil {
		t := now
		f.loyaltyCfg = &LoyaltyConfigRecord{LoyaltyConfigRecord: cfg, UpdatedAt: &t}
	}
	return nil
}

func (f *fakeRepo) UpdateLoyaltyConfig(_ context.Context, cfg booking.LoyaltyConfigRecord, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t := now
	f.loyaltyCfg = &LoyaltyConfigRecord{LoyaltyConfigRecord: cfg, UpdatedAt: &t}
	return nil
}

func (f *fakeRepo) FindLoyaltyProfile(_ context.Context, userID int64) (*LoyaltyMemberRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	lp := f.loyaltyProfs[userID]
	if lp == nil {
		return nil, nil
	}
	cp := *lp
	return &cp, nil
}

func (f *fakeRepo) LockLoyaltyProfile(_ context.Context, userID int64) (*LoyaltyMemberRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lockOrder = append(f.lockOrder, "loyalty_points")
	lp := f.loyaltyProfs[userID]
	if lp == nil {
		return nil, nil
	}
	cp := *lp
	return &cp, nil
}

func (f *fakeRepo) InsertLoyaltyProfile(_ context.Context, p LoyaltyMemberRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := p
	f.loyaltyProfs[p.UserID] = &cp
	return nil
}

func (f *fakeRepo) UpdateLoyaltyProfile(_ context.Context, p LoyaltyMemberRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := p
	f.loyaltyProfs[p.UserID] = &cp
	return nil
}

func (f *fakeRepo) FindAllLoyaltyMembersWithUser(_ context.Context) ([]LoyaltyMemberRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]LoyaltyMemberRecord, 0, len(f.loyaltyProfs))
	for _, lp := range f.loyaltyProfs {
		cp := *lp
		if u := f.users[lp.UserID]; u != nil {
			fn := u.FullName
			em := u.Email
			cp.FullName = &fn
			cp.Email = &em
		}
		out = append(out, cp)
	}
	return out, nil
}

func (f *fakeRepo) FindPointLogsByUserID(_ context.Context, userID int64, limit, offset int) ([]PointLogRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var filtered []PointLogRecord
	for _, pl := range f.pointLogs {
		if pl.UserID == userID {
			filtered = append(filtered, pl)
		}
	}
	if offset >= len(filtered) {
		return []PointLogRecord{}, nil
	}
	end := min(len(filtered), offset+limit)
	return filtered[offset:end], nil
}

func (f *fakeRepo) InsertPointLog(_ context.Context, entry PointLogRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry.ID = f.nextLogID
	f.nextLogID++
	f.pointLogs = append(f.pointLogs, entry)
	return nil
}

type fakeHooks struct {
	mu            sync.Mutex
	repo          *fakeRepo
	finalizedIDs  []int64
	failedIDs     []int64
	refundedIDs   []int64
	notifications []struct {
		userID int64
		title  string
		msg    string
	}
	finalizeErr error
	failErr     error
	refundErr   error
}

func (h *fakeHooks) FinalizeSuccessfulBookingTx(_ context.Context, bookingID int64) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.finalizeErr != nil {
		return h.finalizeErr
	}
	h.finalizedIDs = append(h.finalizedIDs, bookingID)
	h.repo.mu.Lock()
	b := h.repo.bookings[bookingID]
	if b != nil {
		if b.Status == domain.BookingStatusCancelled || b.Status == domain.BookingStatusExpired || b.Status == domain.BookingStatusRefunded {
			h.repo.mu.Unlock()
			return domain.NewConflictException("Booking is already " + string(b.Status))
		}
		b.Status = domain.BookingStatusPaid
	}
	h.repo.mu.Unlock()
	return nil
}

func (h *fakeHooks) FinalizeFailedBookingTx(_ context.Context, bookingID int64) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.failErr != nil {
		return h.failErr
	}
	h.failedIDs = append(h.failedIDs, bookingID)
	h.repo.mu.Lock()
	b := h.repo.bookings[bookingID]
	if b != nil {
		if b.Status == domain.BookingStatusPaid || b.Status == domain.BookingStatusCheckedIn || b.Status == domain.BookingStatusCompleted {
			h.repo.mu.Unlock()
			return domain.NewBusinessException("Paid bookings cannot be failed")
		}
		if b.Status == domain.BookingStatusRefunded {
			h.repo.mu.Unlock()
			return domain.NewConflictException("Booking is already REFUNDED")
		}
		b.Status = domain.BookingStatusCancelled
	}
	h.repo.mu.Unlock()
	return nil
}

func (h *fakeHooks) RefundPaymentTx(_ context.Context, paymentID int64, _ bool, _ string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.refundErr != nil {
		return h.refundErr
	}
	h.refundedIDs = append(h.refundedIDs, paymentID)
	h.repo.mu.Lock()
	defer h.repo.mu.Unlock()
	p := h.repo.payments[paymentID]
	if p == nil {
		return domain.NewResourceNotFoundException("Payment not found")
	}
	b := h.repo.bookings[p.BookingID]
	if b == nil {
		return domain.NewResourceNotFoundException("Booking not found")
	}
	h.repo.lockOrder = append(h.repo.lockOrder, "booking", "payment")
	p.Status = domain.PaymentStatusRefunded
	b.Status = domain.BookingStatusRefunded
	return nil
}

func (h *fakeHooks) CreateNotificationSafe(_ context.Context, userID int64, title, message string, _ domain.NotificationType, _ map[string]any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.notifications = append(h.notifications, struct {
		userID int64
		title  string
		msg    string
	}{userID: userID, title: title, msg: message})
}

func ptrI64(v int64) *int64 { return &v }

func TestInitiatePayOSPaymentReuseCollisionRedirectAndMidFlightConflict(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	var createCalls int32
	var gotOrderCode int64
	payOSSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&createCalls, 1)
		var req map[string]any
		dec := json.NewDecoder(r.Body)
		dec.UseNumber()
		_ = dec.Decode(&req)
		gotOrderCode, _ = req["orderCode"].(json.Number).Int64()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"00","desc":"ok","data":{"checkoutUrl":"https://pay.payos.vn/new","orderCode":`+strconv.FormatInt(gotOrderCode, 10)+`,"paymentLinkId":"pl_new","status":"PENDING"}}`)
	}))
	defer payOSSrv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.users[5] = &UserRecord{ID: 5, Email: "u@x.com", FullName: "User Five", Phone: strPtr("0909123456")}
	repo.bookings[10] = &BookingRecord{ID: 10, BookingCode: "BK10", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusConfirmed, ExpiresAt: now.Add(10 * time.Minute)}
	existingRaw := `{"payOsPaymentLink":{"checkoutUrl":"https://pay.payos.vn/reuse"}}`
	repo.payments[1] = &PaymentRecord{ID: 1, BookingID: 10, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_10"), Amount: 100000, Status: domain.PaymentStatusPending, RawResponse: &existingRaw}

	cfg := &config.Config{
		PayOSAPIURL:      payOSSrv.URL,
		PayOSClientID:    "cid",
		PayOSAPIKey:      "key",
		PayOSChecksumKey: "secret",
		PayOSReturnURL:   "https://cinemahub.vn/payment/result",
		PayOSCancelURL:   "https://cinemahub.vn/payment/result",
	}
	svc := NewPaymentService(db, repo, hooks, NewPayOSClient(cfg, silent), NewSePayClient(cfg, silent), cfg, silent, WithPaymentNow(func() time.Time { return now }))

	// 1. Same amount pending -> reuses checkoutUrl without calling payOS HTTP.
	mock.ExpectBegin()
	mock.ExpectCommit()
	gotURL, err := svc.InitiatePayOSPayment(context.Background(), 10, 5, "", "")
	if err != nil || gotURL != "https://pay.payos.vn/reuse" || atomic.LoadInt32(&createCalls) != 0 {
		t.Fatalf("expected reused checkoutUrl without HTTP call, got url=%q calls=%d err=%v", gotURL, createCalls, err)
	}

	// 2. Non-owner USER -> 403 Forbidden (before leaking booking status/expiry).
	mock.ExpectBegin()
	mock.ExpectRollback()
	var fe *domain.ForbiddenException
	if _, err := svc.InitiatePayOSPayment(context.Background(), 10, 999, "", ""); !errors.As(err, &fe) {
		t.Fatalf("expected ForbiddenException for non-owner, got %v", err)
	}

	// 3. Open-redirect rejected (403) and invalid scheme rejected (400).
	repo.bookings[10].FinalAmount = 120000 // force new orderCode path
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.InitiatePayOSPayment(context.Background(), 10, 5, "https://evil.example/steal", ""); !errors.As(err, &fe) {
		t.Fatalf("expected ForbiddenException for open redirect, got %v", err)
	}
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.InitiatePayOSPayment(context.Background(), 10, 5, "javascript:alert(1)", ""); !errors.As(err, &be) {
		t.Fatalf("expected BusinessException for javascript: scheme, got %v", err)
	}

	// 4. Amount change allocates unique PAYOS_{bookingId*100000+suffix} skipping colliding code.
	baseSuffix := now.UnixMilli() % payOSOrderCodeBase
	colliding := 10*payOSOrderCodeBase + baseSuffix
	repo.payments[2] = &PaymentRecord{ID: 2, BookingID: 10, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr(buildPayOSTxCode(colliding)), Amount: 99999, Status: domain.PaymentStatusFailed}
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	gotURL, err = svc.InitiatePayOSPayment(context.Background(), 10, 5, "https://cinemahub.vn/done", "http://localhost:5173/cancel")
	if err != nil || gotURL != "https://pay.payos.vn/new" || gotOrderCode != colliding+1 {
		t.Fatalf("expected new orderCode %d avoiding collision, got code=%d url=%q err=%v", colliding+1, gotOrderCode, gotURL, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestLegacyWebhookHMACSHA512SecurityAndLifecycle(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	const secret = "legacy-hmac-512-secret"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "LG1", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[1] = &PaymentRecord{ID: 1, BookingID: 1, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("TX_LG1"), Amount: 100000, Status: domain.PaymentStatusPending}

	sign := func(m map[string]string) string {
		// Exact canonical sorted format used by verifyLegacyWebhookSignature.
		cp := make(map[string]string, len(m))
		for k, v := range m {
			cp[k] = v
		}
		delete(cp, "vnp_SecureHash")
		delete(cp, "vnp_SecureHashType")
		// Build manually in sorted key order matching expected legacy keys.
		raw := "transactionCode=" + cp["transactionCode"]
		if v := cp["vnp_Amount"]; v != "" {
			raw += "&vnp_Amount=" + v
		}
		if v := cp["vnp_ResponseCode"]; v != "" {
			raw += "&vnp_ResponseCode=" + v
		}
		return hmacSHA512Hex(secret, raw)
	}

	// Fails closed if secret unconfigured (403).
	noSecretSvc := NewPaymentService(db, repo, hooks, nil, nil, &config.Config{}, silent)
	var fe *domain.ForbiddenException
	if err := noSecretSvc.HandleLegacyWebhook(context.Background(), map[string]string{"vnp_SecureHash": "abc"}); !errors.As(err, &fe) {
		t.Fatalf("expected 403 when secret unconfigured, got %v", err)
	}

	svc := NewPaymentService(db, repo, hooks, nil, nil, &config.Config{PaymentWebhookSecret: secret}, silent, WithPaymentNow(func() time.Time { return now }))

	// Missing / invalid signature -> 403.
	if err := svc.HandleLegacyWebhook(context.Background(), map[string]string{"transactionCode": "TX_LG1", "vnp_ResponseCode": "00"}); !errors.As(err, &fe) {
		t.Fatalf("expected 403 for missing sig, got %v", err)
	}
	if err := svc.HandleLegacyWebhook(context.Background(), map[string]string{"transactionCode": "TX_LG1", "vnp_ResponseCode": "00", "vnp_SecureHash": strings.Repeat("a", 128)}); !errors.As(err, &fe) {
		t.Fatalf("expected 403 for invalid sig, got %v", err)
	}

	// Underpaid vnp_Amount -> 400 (rolls back).
	underpaid := map[string]string{"transactionCode": "TX_LG1", "vnp_Amount": "99999", "vnp_ResponseCode": "00"}
	underpaid["vnp_SecureHash"] = sign(underpaid)
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.HandleLegacyWebhook(context.Background(), underpaid); !errors.As(err, &be) {
		t.Fatalf("expected 400 for underpaid vnp_Amount, got %v", err)
	}

	// Valid "00" -> SUCCESS + FinalizeSuccessfulBookingTx, lock order [booking, payment].
	repo.lockOrder = nil
	okPayload := map[string]string{"transactionCode": "TX_LG1", "vnp_Amount": "100000", "vnp_ResponseCode": "00"}
	okPayload["vnp_SecureHash"] = sign(okPayload)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.HandleLegacyWebhook(context.Background(), okPayload); err != nil {
		t.Fatalf("HandleLegacyWebhook success failed: %v", err)
	}
	if !reflect.DeepEqual(repo.lockOrder[:2], []string{"booking", "payment"}) {
		t.Fatalf("expected [booking payment] lock order, got %v", repo.lockOrder)
	}
	if repo.payments[1].Status != domain.PaymentStatusSuccess || repo.bookings[1].Status != domain.BookingStatusPaid {
		t.Fatalf("unexpected state after legacy webhook success: p=%s b=%s", repo.payments[1].Status, repo.bookings[1].Status)
	}

	// Idempotent replay -> 200 no-op.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.HandleLegacyWebhook(context.Background(), okPayload); err != nil {
		t.Fatalf("idempotent replay failed: %v", err)
	}
	if len(hooks.finalizedIDs) != 1 {
		t.Fatalf("expected FinalizeSuccessfulBookingTx called once, got %d", len(hooks.finalizedIDs))
	}

	// Non-"00" failure code marks FAILED and calls FinalizeFailedBookingTx.
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "LG2", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[2] = &PaymentRecord{ID: 2, BookingID: 2, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("TX_LG2"), Amount: 100000, Status: domain.PaymentStatusPending}
	failPayload := map[string]string{"transactionCode": "TX_LG2", "vnp_ResponseCode": "24"}
	failPayload["vnp_SecureHash"] = sign(failPayload)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.HandleLegacyWebhook(context.Background(), failPayload); err != nil {
		t.Fatalf("HandleLegacyWebhook fail failed: %v", err)
	}
	if repo.payments[2].Status != domain.PaymentStatusFailed || repo.bookings[2].Status != domain.BookingStatusCancelled {
		t.Fatalf("unexpected state after failed legacy webhook: p=%s b=%s", repo.payments[2].Status, repo.bookings[2].Status)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestPayOSWebhookLateCallbackSeatConflictAndUnknownOrder(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	const secret = "payos-secret"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	cfg := &config.Config{PayOSChecksumKey: secret}
	payOSClient := NewPayOSClient(cfg, silent)
	svc := NewPaymentService(db, repo, hooks, payOSClient, nil, cfg, silent, WithPaymentNow(func() time.Time { return now }))

	makeWebhook := func(orderCode, amount int64, code string, success bool) map[string]any {
		data := map[string]any{
			"orderCode": json.Number(strconv.FormatInt(orderCode, 10)),
			"amount":    json.Number(strconv.FormatInt(amount, 10)),
			"code":      code,
		}
		canon, _ := buildPayOSSignatureData(data)
		return map[string]any{
			"success":   success,
			"data":      data,
			"signature": hmacSHA256Hex(secret, canon),
		}
	}

	// Unknown orderCode with valid signature -> 200 no-op.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.HandlePayOSWebhook(context.Background(), makeWebhook(999999, 100000, "00", true)); err != nil {
		t.Fatalf("expected 200 no-op on unknown orderCode, got %v", err)
	}

	// Expired / Cancelled / Refunded late callbacks -> 409 ConflictException (tx rolled back!).
	for i, st := range []domain.BookingStatus{domain.BookingStatusExpired, domain.BookingStatusCancelled, domain.BookingStatusRefunded} {
		bid := int64(20 + i)
		repo.bookings[bid] = &BookingRecord{ID: bid, BookingCode: "EX" + strconv.Itoa(i), UserID: ptrI64(5), FinalAmount: 100000, Status: st}
		repo.payments[bid] = &PaymentRecord{ID: bid, BookingID: bid, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr(buildPayOSTxCode(bid)), Amount: 100000, Status: domain.PaymentStatusPending}
		mock.ExpectBegin()
		mock.ExpectRollback()
		var ce *domain.ConflictException
		if err := svc.HandlePayOSWebhook(context.Background(), makeWebhook(bid, 100000, "00", true)); !errors.As(err, &ce) {
			t.Fatalf("expected 409 ConflictException for booking status %s, got %v", st, err)
		}
	}

	// Missing amount on PAID webhook -> 400.
	repo.bookings[30] = &BookingRecord{ID: 30, BookingCode: "OK30", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending}
	repo.payments[30] = &PaymentRecord{ID: 30, BookingID: 30, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_30"), Amount: 100000, Status: domain.PaymentStatusPending}
	noAmtData := map[string]any{"orderCode": json.Number("30"), "code": "00"}
	canon, _ := buildPayOSSignatureData(noAmtData)
	mock.ExpectBegin()
	mock.ExpectRollback()
	var be *domain.BusinessException
	if err := svc.HandlePayOSWebhook(context.Background(), map[string]any{"success": true, "data": noAmtData, "signature": hmacSHA256Hex(secret, canon)}); !errors.As(err, &be) {
		t.Fatalf("expected 400 for missing payOS amount, got %v", err)
	}

	// Seat conflict from FinalizeSuccessfulBookingTx -> 409.
	hooks.finalizeErr = domain.NewConflictException("seat already booked")
	mock.ExpectBegin()
	mock.ExpectRollback()
	var ce *domain.ConflictException
	if err := svc.HandlePayOSWebhook(context.Background(), makeWebhook(30, 100000, "00", true)); !errors.As(err, &ce) {
		t.Fatalf("expected 409 on seat conflict, got %v", err)
	}
	hooks.finalizeErr = nil

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestSePayQRThrottleDuplicateGuardAndMockAndAdminCRUD(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	var txResp string
	sePaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, txResp)
	}))
	defer sePaySrv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	cfg := &config.Config{
		SepayAPIURL:        sePaySrv.URL,
		SepayAPIKey:        "sp-key",
		SepayBankCode:      "MB",
		SepayAccountNo:     "0123456789",
		PaymentMockEnabled: true,
	}
	svc := NewPaymentService(db, repo, hooks, nil, NewSePayClient(cfg, silent), cfg, silent, WithPaymentNow(func() time.Time { return now }))

	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "SP001", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusConfirmed, ExpiresAt: now.Add(10 * time.Minute)}
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "SP002", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}

	// Create SePay QR for booking 1.
	mock.ExpectBegin()
	mock.ExpectCommit()
	qr, err := svc.CreateSePayQrPayment(context.Background(), 1, 5)
	if err != nil || qr.OrderCode != "SP001" || qr.TransferContent != "MOVSP001" || qr.Amount != 100000 {
		t.Fatalf("CreateSePayQrPayment failed: %+v err=%v", qr, err)
	}

	// Immediately checking status is throttled (updated_at == now < 5s) -> PENDING.
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckSePayPaymentStatus(context.Background(), "MOV_SP001", 5); err != nil || st != "PENDING" {
		t.Fatalf("expected throttled PENDING, got %q err=%v", st, err)
	}

	// Advance clock by 6s; existing SUCCESS payment with {"sepayTransaction":{"id":123}} MUST NOT collide with tx id 12.
	oldTime := now.Add(-6 * time.Second)
	raw123 := `{"sepayTransaction":{"id":123}}`
	repo.payments[99] = &PaymentRecord{ID: 99, BookingID: 2, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_SP002"), Amount: 100000, Status: domain.PaymentStatusSuccess, RawResponse: &raw123, CreatedAt: &oldTime, UpdatedAt: &oldTime}
	txResp = `{"data":[{"id":12,"transaction_content":"MOVSP001","amount_in":100000,"status":"success"}]}`
	now = now.Add(6 * time.Second)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckSePayPaymentStatus(context.Background(), "MOV_SP001", 5); err != nil || st != "SUCCESS" {
		t.Fatalf("expected SUCCESS (no 12 vs 123 collision), got %q err=%v", st, err)
	}

	// Exact duplicate tx id=123 on another booking MUST be rejected -> PENDING.
	repo.bookings[3] = &BookingRecord{ID: 3, BookingCode: "SP003", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	repo.payments[3] = &PaymentRecord{ID: 3, BookingID: 3, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_SP003"), Amount: 100000, Status: domain.PaymentStatusPending, CreatedAt: &oldTime, UpdatedAt: &oldTime}
	txResp = `{"data":[{"id":123,"transaction_content":"MOVSP003","amount_in":100000,"status":"success"}]}`
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckSePayPaymentStatus(context.Background(), "SP003", 5); err != nil || st != "PENDING" {
		t.Fatalf("expected duplicate tx id 123 rejected -> PENDING, got %q err=%v", st, err)
	}

	// MockPaymentSuccess works on owned unexpired booking and rejects already-PAID.
	repo.bookings[4] = &BookingRecord{ID: 4, BookingCode: "MK004", UserID: ptrI64(5), FinalAmount: 90000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.MockPaymentSuccess(context.Background(), 4, 5); err != nil {
		t.Fatalf("MockPaymentSuccess failed: %v", err)
	}
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.MockPaymentSuccess(context.Background(), 4, 5); !errors.As(err, &be) {
		t.Fatalf("expected 400 already paid, got %v", err)
	}

	// Admin CRUD guards: reject REFUNDED on create/update, reject SUCCESS -> FAILED, reject delete SUCCESS/REFUNDED.
	refunded := domain.PaymentStatusRefunded
	failed := domain.PaymentStatusFailed
	bkID := int64(4)
	if _, err := svc.CreatePayment(context.Background(), &PaymentRequest{BookingID: &bkID, TransactionCode: "ADM1", Status: &refunded}); !errors.As(err, &be) {
		t.Fatalf("expected 400 REFUNDED on create, got %v", err)
	}
	if _, err := svc.UpdatePayment(context.Background(), 99, &PaymentRequest{BookingID: &bkID, TransactionCode: "ADM1", Status: &refunded}); !errors.As(err, &be) {
		t.Fatalf("expected 400 REFUNDED on update, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.UpdatePayment(context.Background(), 99, &PaymentRequest{BookingID: &bkID, TransactionCode: "ADM1", Status: &failed}); !errors.As(err, &be) {
		t.Fatalf("expected 400 SUCCESS->FAILED on update, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if err := svc.DeletePayment(context.Background(), 99); !errors.As(err, &be) {
		t.Fatalf("expected 400 deleting SUCCESS payment, got %v", err)
	}

	// Admin create & delete PENDING payment succeeds.
	mock.ExpectBegin()
	mock.ExpectCommit()
	created, err := svc.CreatePayment(context.Background(), &PaymentRequest{BookingID: &bkID, TransactionCode: "ADM_PEND"})
	if err != nil || created.Amount != 90000 || *created.Status != domain.PaymentStatusPending {
		t.Fatalf("CreatePayment default failed: %+v err=%v", created, err)
	}
	// Partial update (StaffPaymentController parity): omits booking_id & transaction_code.
	if _, err := svc.UpdatePaymentPartial(context.Background(), created.ID, &PaymentRequest{Status: &refunded}); !errors.As(err, &be) {
		t.Fatalf("expected 400 REFUNDED on partial update, got %v", err)
	}
	var nf *domain.ResourceNotFoundException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.UpdatePaymentPartial(context.Background(), 9999, &PaymentRequest{Status: &failed}); !errors.As(err, &nf) {
		t.Fatalf("expected 404 on missing payment partial update, got %v", err)
	}
	// Fresh PENDING booking so FAILED hook succeeds on partial update.
	bkPend := int64(5)
	repo.bookings[bkPend] = &BookingRecord{ID: bkPend, BookingCode: "PD005", UserID: ptrI64(5), FinalAmount: 80000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	mock.ExpectBegin()
	mock.ExpectCommit()
	pendPay, err := svc.CreatePayment(context.Background(), &PaymentRequest{BookingID: &bkPend, TransactionCode: "ADM_PEND_FAIL"})
	if err != nil {
		t.Fatalf("CreatePayment pending for partial update failed: %v", err)
	}
	cashProv := domain.PaymentProviderCash
	mock.ExpectBegin()
	mock.ExpectCommit()
	updatedPartial, err := svc.UpdatePaymentPartial(context.Background(), pendPay.ID, &PaymentRequest{Provider: &cashProv, Status: &failed})
	if err != nil || updatedPartial.Provider != domain.PaymentProviderCash || *updatedPartial.Status != domain.PaymentStatusFailed {
		t.Fatalf("UpdatePaymentPartial failed: %+v err=%v", updatedPartial, err)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	if err := svc.DeletePayment(context.Background(), created.ID); err != nil {
		t.Fatalf("DeletePayment PENDING failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestPaymentServiceConcurrentWebhookAndPollNoRace(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	const secret = "race-secret"

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.MatchExpectationsInOrder(false)
	for range 8 {
		mock.ExpectBegin()
		mock.ExpectCommit()
	}

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "RC1", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[1] = &PaymentRecord{ID: 1, BookingID: 1, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_1"), Amount: 100000, Status: domain.PaymentStatusPending}

	cfg := &config.Config{PayOSChecksumKey: secret}
	payOSClient := NewPayOSClient(cfg, silent)
	svc := NewPaymentService(db, repo, hooks, payOSClient, nil, cfg, silent, WithPaymentNow(func() time.Time { return now }))

	data := map[string]any{"orderCode": json.Number("1"), "amount": json.Number("100000"), "code": "00"}
	canon, _ := buildPayOSSignatureData(data)
	payload := map[string]any{"success": true, "data": data, "signature": hmacSHA256Hex(secret, canon)}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- svc.HandlePayOSWebhook(context.Background(), payload)
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			t.Fatalf("concurrent HandlePayOSWebhook error: %v", e)
		}
	}
	if repo.payments[1].Status != domain.PaymentStatusSuccess || repo.bookings[1].Status != domain.BookingStatusPaid {
		t.Fatalf("expected SUCCESS/PAID, got p=%s b=%s", repo.payments[1].Status, repo.bookings[1].Status)
	}
}

func TestCheckPayOSPaymentStatusLifecycleAndIDOR(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	var (
		httpCalls atomic.Int32
		payOSBody atomic.Value
		onPoll    func()
	)
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"PENDING","orderCode":101}}`)
	payOSSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpCalls.Add(1)
		if onPoll != nil {
			onPoll()
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payOSBody.Load().(string))
	}))
	defer payOSSrv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	cfg := &config.Config{
		PayOSAPIURL:      payOSSrv.URL,
		PayOSClientID:    "cid",
		PayOSAPIKey:      "key",
		PayOSChecksumKey: "secret",
	}
	svc := NewPaymentService(db, repo, hooks, NewPayOSClient(cfg, silent), nil, cfg, silent, WithPaymentNow(func() time.Time { return now }))

	// 1. Unknown orderCode -> 404.
	var nfe *domain.ResourceNotFoundException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CheckPayOSPaymentStatus(context.Background(), 99999, 5); !errors.As(err, &nfe) {
		t.Fatalf("expected 404 unknown orderCode, got %v", err)
	}

	// 2. Non-owner USER -> 403 before calling PayOS HTTP.
	repo.bookings[101] = &BookingRecord{ID: 101, BookingCode: "PO101", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[101] = &PaymentRecord{ID: 101, BookingID: 101, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_101"), Amount: 100000, Status: domain.PaymentStatusPending}
	var fe *domain.ForbiddenException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CheckPayOSPaymentStatus(context.Background(), 101, 999); !errors.As(err, &fe) {
		t.Fatalf("expected 403 IDOR, got %v", err)
	}
	if httpCalls.Load() != 0 {
		t.Fatalf("IDOR check must NOT invoke PayOS HTTP, calls=%d", httpCalls.Load())
	}

	// 3. Nil payOSClient on PENDING payment -> 400.
	noClientSvc := NewPaymentService(db, repo, hooks, nil, nil, cfg, silent, WithPaymentNow(func() time.Time { return now }))
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := noClientSvc.CheckPayOSPaymentStatus(context.Background(), 101, 5); !errors.As(err, &be) {
		t.Fatalf("expected 400 when payOSClient nil, got %v", err)
	}

	// 4. 2-phase poll returns PENDING -> keeps PENDING.
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"PENDING","orderCode":101}}`)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 101, 5); err != nil || st != "PENDING" {
		t.Fatalf("expected PENDING, got %q err=%v", st, err)
	}

	// 5. 2-phase poll returns PAID -> marks SUCCESS and finalizes booking.
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"PAID","orderCode":101}}`)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 101, 5); err != nil || st != "SUCCESS" {
		t.Fatalf("expected SUCCESS, got %q err=%v", st, err)
	}
	if repo.payments[101].Status != domain.PaymentStatusSuccess || repo.bookings[101].Status != domain.BookingStatusPaid {
		t.Fatalf("unexpected state after PAID poll: p=%s b=%s", repo.payments[101].Status, repo.bookings[101].Status)
	}

	// 6. Terminal SUCCESS shortcut skips PayOS HTTP.
	callsBefore := httpCalls.Load()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 101, 5); err != nil || st != "SUCCESS" || httpCalls.Load() != callsBefore {
		t.Fatalf("expected terminal SUCCESS shortcut without HTTP, got st=%q calls=%d err=%v", st, httpCalls.Load()-callsBefore, err)
	}

	// 7. 2-phase poll returns CANCELLED -> FAILED + FinalizeFailedBookingTx; terminal FAILED/REFUNDED skip HTTP.
	repo.bookings[102] = &BookingRecord{ID: 102, BookingCode: "PO102", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[102] = &PaymentRecord{ID: 102, BookingID: 102, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_102"), Amount: 100000, Status: domain.PaymentStatusPending}
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"CANCELLED","orderCode":102}}`)
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 102, 5); err != nil || st != "FAILED" {
		t.Fatalf("expected FAILED on CANCELLED, got %q err=%v", st, err)
	}
	callsBefore = httpCalls.Load()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 102, 5); err != nil || st != "FAILED" || httpCalls.Load() != callsBefore {
		t.Fatalf("expected terminal FAILED shortcut without HTTP, got st=%q err=%v", st, err)
	}

	// 8. Mid-flight webhook-wins race: webhook marks SUCCESS during HTTP poll; Phase 2 returns SUCCESS without double-finalize.
	repo.bookings[103] = &BookingRecord{ID: 103, BookingCode: "PO103", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[103] = &PaymentRecord{ID: 103, BookingID: 103, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_103"), Amount: 100000, Status: domain.PaymentStatusPending}
	finalizedBefore := len(hooks.finalizedIDs)
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"CANCELLED","orderCode":103}}`)
	onPoll = func() {
		repo.mu.Lock()
		repo.payments[103].Status = domain.PaymentStatusSuccess
		repo.bookings[103].Status = domain.BookingStatusPaid
		repo.mu.Unlock()
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectCommit()
	if st, err := svc.CheckPayOSPaymentStatus(context.Background(), 103, 5); err != nil || st != "SUCCESS" {
		t.Fatalf("expected webhook-wins SUCCESS, got %q err=%v", st, err)
	}
	onPoll = nil
	if len(hooks.finalizedIDs) != finalizedBefore {
		t.Fatalf("webhook-wins path must NOT re-finalize booking, delta=%d", len(hooks.finalizedIDs)-finalizedBefore)
	}

	// 9. Late-callback booking conflict (EXPIRED) rolls back with 409.
	repo.bookings[104] = &BookingRecord{ID: 104, BookingCode: "PO104", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusExpired}
	repo.payments[104] = &PaymentRecord{ID: 104, BookingID: 104, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_104"), Amount: 100000, Status: domain.PaymentStatusPending}
	payOSBody.Store(`{"code":"00","desc":"ok","data":{"status":"PAID","orderCode":104}}`)
	var ce *domain.ConflictException
	mock.ExpectBegin()
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.CheckPayOSPaymentStatus(context.Background(), 104, 5); !errors.As(err, &ce) {
		t.Fatalf("expected 409 ConflictException on EXPIRED booking poll, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestAdminPaymentReadAndRefundPaymentService(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.users[5] = &UserRecord{ID: 5, Email: "cust@x.com", FullName: "Cust"}
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "BK1", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPaid}
	repo.payments[10] = &PaymentRecord{ID: 10, BookingID: 1, Provider: domain.PaymentProviderCash, TransactionCode: strPtr("C10"), Amount: 100000, Status: domain.PaymentStatusSuccess}
	svc := NewPaymentService(db, repo, hooks, nil, nil, &config.Config{}, silent)

	all, err := svc.GetAllPayments(context.Background())
	if err != nil || len(all) != 1 || *all[0].BookingCode != "BK1" {
		t.Fatalf("GetAllPayments failed: %+v err=%v", all, err)
	}
	one, err := svc.GetPaymentByID(context.Background(), 10)
	if err != nil || one.ID != 10 || *one.UserEmail != "cust@x.com" {
		t.Fatalf("GetPaymentByID(10) failed: %+v err=%v", one, err)
	}
	var nfe *domain.ResourceNotFoundException
	if _, err := svc.GetPaymentByID(context.Background(), 999); !errors.As(err, &nfe) {
		t.Fatalf("expected 404 from GetPaymentByID(999), got %v", err)
	}
	byBk, err := svc.GetPaymentsByBookingID(context.Background(), 1)
	if err != nil || len(byBk) != 1 || byBk[0].ID != 10 {
		t.Fatalf("GetPaymentsByBookingID(1) failed: %+v err=%v", byBk, err)
	}

	// RefundPayment commits RefundPaymentTx and returns updated REFUNDED response.
	mock.ExpectBegin()
	mock.ExpectCommit()
	ref, err := svc.RefundPayment(context.Background(), 10, false, "admin refund")
	if err != nil || ref.Status == nil || *ref.Status != domain.PaymentStatusRefunded {
		t.Fatalf("RefundPayment(10) failed: %+v err=%v", ref, err)
	}
	// RefundPayment on missing ID rolls back with 404.
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.RefundPayment(context.Background(), 999, false, "missing"); !errors.As(err, &nfe) {
		t.Fatalf("expected 404 from RefundPayment(999), got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestConcurrentWebhookVsPayOSPollAndCrossBookingSePayRace(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	const secret = "race-secret-2"

	// Part A: Concurrent HandlePayOSWebhook vs CheckPayOSPaymentStatus overlapping mid-flight.
	pollEntered := make(chan struct{})
	releasePoll := make(chan struct{})
	payOSSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(pollEntered)
		<-releasePoll
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"00","desc":"ok","data":{"status":"PAID","orderCode":50}}`)
	}))
	defer payOSSrv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.MatchExpectationsInOrder(false)
	// Exact tx count: poll Phase 1 + webhook + poll Phase 2 = 3.
	for range 3 {
		mock.ExpectBegin()
		mock.ExpectCommit()
	}

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.bookings[50] = &BookingRecord{ID: 50, BookingCode: "RACE50", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[50] = &PaymentRecord{ID: 50, BookingID: 50, Provider: domain.PaymentProviderVNPay, TransactionCode: strPtr("PAYOS_50"), Amount: 100000, Status: domain.PaymentStatusPending}
	cfg := &config.Config{
		PayOSAPIURL:      payOSSrv.URL,
		PayOSClientID:    "cid",
		PayOSAPIKey:      "key",
		PayOSChecksumKey: secret,
	}
	payOSSvc := NewPaymentService(db, repo, hooks, NewPayOSClient(cfg, silent), nil, cfg, silent, WithPaymentNow(func() time.Time { return now }))

	data := map[string]any{"orderCode": json.Number("50"), "amount": json.Number("100000"), "code": "00"}
	canon, _ := buildPayOSSignatureData(data)
	whPayload := map[string]any{"success": true, "data": data, "signature": hmacSHA256Hex(secret, canon)}

	var (
		wg      sync.WaitGroup
		pollSt  string
		pollErr error
		whErr   error
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		pollSt, pollErr = payOSSvc.CheckPayOSPaymentStatus(context.Background(), 50, 5)
	}()
	<-pollEntered
	whErr = payOSSvc.HandlePayOSWebhook(context.Background(), whPayload)
	close(releasePoll)
	wg.Wait()

	if pollErr != nil || whErr != nil || pollSt != "SUCCESS" {
		t.Fatalf("webhook-vs-poll failed: pollSt=%q pollErr=%v whErr=%v", pollSt, pollErr, whErr)
	}
	if len(hooks.finalizedIDs) != 1 || repo.payments[50].Status != domain.PaymentStatusSuccess || repo.bookings[50].Status != domain.BookingStatusPaid {
		t.Fatalf("expected FinalizeSuccessfulBookingTx called exactly once, got %v p=%s b=%s", hooks.finalizedIDs, repo.payments[50].Status, repo.bookings[50].Status)
	}

	// Part B: Cross-booking concurrent SePay polls matching the SAME sepayTransaction.id=777.
	// WithSePayTxLock serializes both so exactly 1 booking is credited and the other stays PENDING.
	sePaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Return matching content for whichever booking queried, with identical tx id=777.
		q := r.URL.Query().Get("transaction_content")
		if q == "" {
			_, _ = io.WriteString(w, `{"data":[{"id":777,"transaction_content":"MOVBK_A MOVBK_B","amount_in":100000,"status":"success"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"id":777,"transaction_content":"`+q+`","amount_in":100000,"status":"success"}]}`)
	}))
	defer sePaySrv.Close()

	oldTime := now.Add(-10 * time.Second)
	repo.bookings[61] = &BookingRecord{ID: 61, BookingCode: "BK_A", UserID: ptrI64(5), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[61] = &PaymentRecord{ID: 61, BookingID: 61, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_BK_A"), Amount: 100000, Status: domain.PaymentStatusPending, CreatedAt: &oldTime, UpdatedAt: &oldTime}
	repo.bookings[62] = &BookingRecord{ID: 62, BookingCode: "BK_B", UserID: ptrI64(6), FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(time.Hour)}
	repo.payments[62] = &PaymentRecord{ID: 62, BookingID: 62, Provider: domain.PaymentProviderSePay, TransactionCode: strPtr("SEPAY_BK_B"), Amount: 100000, Status: domain.PaymentStatusPending, CreatedAt: &oldTime, UpdatedAt: &oldTime}
	spCfg := &config.Config{SepayAPIURL: sePaySrv.URL, SepayAPIKey: "sp-key", SepayBankCode: "MB", SepayAccountNo: "0123456789"}
	spSvc := NewPaymentService(db, repo, hooks, nil, NewSePayClient(spCfg, silent), spCfg, silent, WithPaymentNow(func() time.Time { return now }))

	// 2 polls x 2 phases = 4 transactions.
	for range 4 {
		mock.ExpectBegin()
		mock.ExpectCommit()
	}
	resCh := make(chan string, 2)
	errCh := make(chan error, 2)
	for _, tc := range []struct {
		code string
		uid  int64
	}{{"BK_A", 5}, {"BK_B", 6}} {
		wg.Add(1)
		go func(code string, uid int64) {
			defer wg.Done()
			st, err := spSvc.CheckSePayPaymentStatus(context.Background(), code, uid)
			errCh <- err
			resCh <- st
		}(tc.code, tc.uid)
	}
	wg.Wait()
	close(errCh)
	close(resCh)
	for e := range errCh {
		if e != nil {
			t.Fatalf("concurrent SePay poll error: %v", e)
		}
	}
	var successes, pendings int
	for st := range resCh {
		switch st {
		case "SUCCESS":
			successes++
		case "PENDING":
			pendings++
		}
	}
	if successes != 1 || pendings != 1 {
		t.Fatalf("expected exactly 1 SUCCESS and 1 PENDING for shared sepayTransaction.id=777, got successes=%d pendings=%d", successes, pendings)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}
