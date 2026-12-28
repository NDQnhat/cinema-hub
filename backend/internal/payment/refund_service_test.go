package payment

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/config"
	"cinema-hub-backend-go/internal/domain"
	"cinema-hub-backend-go/internal/mail"

	"github.com/DATA-DOG/go-sqlmock"
)

type spySMTPSender struct {
	mu   sync.Mutex
	msgs []mail.Message
}

func (s *spySMTPSender) Send(_ context.Context, msg mail.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msgs = append(s.msgs, msg)
	return nil
}

func (s *spySMTPSender) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.msgs)
}

func (s *spySMTPSender) last() mail.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.msgs[len(s.msgs)-1]
}

func waitForMailCount(t *testing.T, spy *spySMTPSender, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if spy.count() >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d emails, got %d", want, spy.count())
}

func TestRefundServiceApproveRejectDirectAndAfterCommit(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	hooks := &fakeHooks{repo: repo}
	repo.users[1] = &UserRecord{ID: 1, Email: "admin@cinema.vn", FullName: "Admin One"}
	repo.users[5] = &UserRecord{ID: 5, Email: "cust@cinema.vn", FullName: "Customer Five"}
	repo.bookings[10] = &BookingRecord{ID: 10, BookingCode: "RF10", UserID: ptrI64(5), FinalAmount: 150000, Status: domain.BookingStatusPaid}
	repo.payments[20] = &PaymentRecord{ID: 20, BookingID: 10, Provider: domain.PaymentProviderVNPay, Amount: 150000, Status: domain.PaymentStatusSuccess}
	repo.refundReqs[100] = &booking.RefundRequestRecord{
		ID: 100, BookingID: ptrI64(10), UserID: ptrI64(5), PaymentID: ptrI64(20),
		Amount: 150000, Reason: "Can't attend", Status: domain.RefundRequestStatusPending, CreatedAt: now.Add(-time.Hour),
	}

	spy := &spySMTPSender{}
	mailSvc := mail.NewService(
		&config.Config{
			MailUserName:    "test@cinema.local",
			MailAppPassword: "synthetic-test-password",
			MailFromAddress: "noreply@cinema.local",
			MailFromName:    "Cinema Hub",
		},
		silent,
		mail.WithSMTPSender(spy),
		mail.WithWorkerCount(1),
	)
	templates := mail.NewTemplateRenderer("Cinema Hub", "support@cinema.vn")
	svc := NewRefundService(db, repo, hooks, mailSvc, templates, silent, WithRefundNow(func() time.Time { return now }))

	// 1. Approve with nil admin_note uses default note, executes lock order [refund_request, booking, payment],
	//    inserts REFUND_APPROVED audit log, emits notification, and sends confirmation email STRICTLY AfterCommit.
	repo.lockOrder = nil
	countInTx := -1
	repo.onInsertAudit = func() { countInTx = spy.count() }
	mock.ExpectBegin()
	mock.ExpectCommit()
	res, err := svc.ApproveRefundRequest(context.Background(), 100, 1, nil)
	if err != nil {
		t.Fatalf("ApproveRefundRequest failed: %v", err)
	}
	repo.onInsertAudit = nil
	if countInTx != 0 {
		t.Fatalf("email must NOT be sent inside open transaction, countInTx=%d", countInTx)
	}
	waitForMailCount(t, spy, 1)
	if msg := spy.last(); msg.To != "cust@cinema.vn" || !strings.Contains(msg.Subject, "duyệt hoàn tiền") || !strings.Contains(msg.HTMLBody, "phê duyệt và xử lý hoàn tiền thành công") {
		t.Fatalf("unexpected approve email: to=%q subject=%q", msg.To, msg.Subject)
	}
	if res.Status != domain.RefundRequestStatusApproved || res.AdminNote == nil || !strings.Contains(*res.AdminNote, "#100") {
		t.Fatalf("unexpected approve result: %+v", res)
	}
	// ApproveRefundRequest locks refund_request -> booking, then RefundPaymentTx re-acquires booking -> payment (never payment before booking).
	wantLocks := []string{"refund_request", "booking", "booking", "payment"}
	if len(repo.lockOrder) != len(wantLocks) || repo.lockOrder[0] != wantLocks[0] || repo.lockOrder[1] != wantLocks[1] || repo.lockOrder[2] != wantLocks[2] || repo.lockOrder[3] != wantLocks[3] {
		t.Fatalf("expected %v lock order, got %v", wantLocks, repo.lockOrder)
	}
	if repo.bookings[10].Status != domain.BookingStatusRefunded || repo.payments[20].Status != domain.PaymentStatusRefunded {
		t.Fatalf("booking/payment not refunded: b=%s p=%s", repo.bookings[10].Status, repo.payments[20].Status)
	}
	if len(repo.auditLogs) != 1 || repo.auditLogs[0].Action != "REFUND_APPROVED" || repo.auditLogs[0].EntityName != "refund_requests" {
		t.Fatalf("unexpected audit logs: %+v", repo.auditLogs)
	}
	if len(hooks.notifications) != 1 || !strings.Contains(hooks.notifications[0].title, "đã được duyệt #RF10") {
		t.Fatalf("unexpected notifications: %+v", hooks.notifications)
	}

	// 2. Re-approving processed request -> 409 ConflictException.
	var ce *domain.ConflictException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.ApproveRefundRequest(context.Background(), 100, 1, nil); !errors.As(err, &ce) {
		t.Fatalf("expected 409 re-approve, got %v", err)
	}

	// 3. Reject leaves booking PAID, records REFUND_REJECTED audit log, and sends REJECTION email (never "approved").
	repo.bookings[11] = &BookingRecord{ID: 11, BookingCode: "RF11", UserID: ptrI64(5), FinalAmount: 90000, Status: domain.BookingStatusPaid}
	repo.payments[21] = &PaymentRecord{ID: 21, BookingID: 11, Provider: domain.PaymentProviderSePay, Amount: 90000, Status: domain.PaymentStatusSuccess}
	repo.refundReqs[101] = &booking.RefundRequestRecord{
		ID: 101, BookingID: ptrI64(11), UserID: ptrI64(5), PaymentID: ptrI64(21),
		Amount: 90000, Reason: "Changed mind", Status: domain.RefundRequestStatusPending, CreatedAt: now.Add(-time.Hour),
	}
	countInTx = -1
	repo.onInsertAudit = func() { countInTx = spy.count() }
	mock.ExpectBegin()
	mock.ExpectCommit()
	rej, err := svc.RejectRefundRequest(context.Background(), 101, 1, strPtr("   "))
	if err != nil {
		t.Fatalf("RejectRefundRequest failed: %v", err)
	}
	repo.onInsertAudit = nil
	if countInTx != 1 {
		t.Fatalf("reject email must NOT fire before commit, countInTx=%d", countInTx)
	}
	waitForMailCount(t, spy, 2)
	rejMsg := spy.last()
	if !strings.Contains(rejMsg.HTMLBody, "chưa được quản trị viên phê duyệt") ||
		strings.Contains(rejMsg.HTMLBody, "phê duyệt và xử lý hoàn tiền thành công") {
		t.Fatalf("rejection email contains wrong copy: %s", rejMsg.HTMLBody)
	}
	if rej.Status != domain.RefundRequestStatusRejected || rej.AdminNote == nil || !strings.Contains(*rej.AdminNote, "không đáp ứng điều kiện") {
		t.Fatalf("unexpected reject result: %+v", rej)
	}
	if repo.bookings[11].Status != domain.BookingStatusPaid || repo.payments[21].Status != domain.PaymentStatusSuccess {
		t.Fatalf("reject must NOT mutate booking/payment: b=%s p=%s", repo.bookings[11].Status, repo.payments[21].Status)
	}
	if repo.auditLogs[len(repo.auditLogs)-1].Action != "REFUND_REJECTED" {
		t.Fatalf("expected REFUND_REJECTED audit log, got %+v", repo.auditLogs[len(repo.auditLogs)-1])
	}

	// 4. Direct admin refund writes DIRECT_PAYMENT_REFUND audit log and sends confirmation email AfterCommit.
	countInTx = -1
	repo.onInsertAudit = func() { countInTx = spy.count() }
	mock.ExpectBegin()
	mock.ExpectCommit()
	direct, err := svc.RefundDirectPaymentByAdmin(context.Background(), 21, 1, strPtr("Showtime cancelled"))
	if err != nil {
		t.Fatalf("RefundDirectPaymentByAdmin failed: %v", err)
	}
	repo.onInsertAudit = nil
	if countInTx != 2 {
		t.Fatalf("direct refund email must NOT fire before commit, countInTx=%d", countInTx)
	}
	waitForMailCount(t, spy, 3)
	if directMsg := spy.last(); !strings.Contains(directMsg.HTMLBody, "phê duyệt và xử lý hoàn tiền thành công") || !strings.Contains(directMsg.HTMLBody, "RF11") {
		t.Fatalf("unexpected direct refund email: %s", directMsg.HTMLBody)
	}
	if direct.Status == nil || *direct.Status != domain.PaymentStatusRefunded {
		t.Fatalf("expected REFUNDED payment response, got %+v", direct)
	}
	lastAudit := repo.auditLogs[len(repo.auditLogs)-1]
	if lastAudit.Action != "DIRECT_PAYMENT_REFUND" || lastAudit.EntityName != "payments" || lastAudit.EntityID != 21 {
		t.Fatalf("unexpected direct refund audit log: %+v", lastAudit)
	}

	// 5. Rollback suppresses audit log, refund outcome, AND AfterCommit email.
	repo.bookings[12] = &BookingRecord{ID: 12, BookingCode: "RF12", UserID: ptrI64(5), FinalAmount: 80000, Status: domain.BookingStatusPaid}
	repo.payments[22] = &PaymentRecord{ID: 22, BookingID: 12, Provider: domain.PaymentProviderVNPay, Amount: 80000, Status: domain.PaymentStatusSuccess}
	repo.refundReqs[102] = &booking.RefundRequestRecord{
		ID: 102, BookingID: ptrI64(12), UserID: ptrI64(5), PaymentID: ptrI64(22),
		Amount: 80000, Reason: "Test rollback", Status: domain.RefundRequestStatusPending, CreatedAt: now,
	}
	auditBefore := len(repo.auditLogs)
	hooks.refundErr = domain.NewBusinessException("ticket already used")
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.ApproveRefundRequest(context.Background(), 102, 1, nil); err == nil {
		t.Fatal("expected error when RefundPaymentTx fails")
	}
	hooks.refundErr = nil
	if len(repo.auditLogs) != auditBefore || repo.refundReqs[102].Status != domain.RefundRequestStatusPending {
		t.Fatalf("rollback leaked state: audits=%d status=%s", len(repo.auditLogs), repo.refundReqs[102].Status)
	}

	// Also verify GetAllRefundRequests (unfiltered & filtered).
	allReqs, err := svc.GetAllRefundRequests(context.Background(), nil)
	if err != nil || len(allReqs) != 3 {
		t.Fatalf("GetAllRefundRequests(nil) = %d err=%v", len(allReqs), err)
	}
	approvedStatus := domain.RefundRequestStatusApproved
	approvedReqs, err := svc.GetAllRefundRequests(context.Background(), &approvedStatus)
	if err != nil || len(approvedReqs) != 1 || approvedReqs[0].ID != 100 {
		t.Fatalf("GetAllRefundRequests(APPROVED) = %+v err=%v", approvedReqs, err)
	}

	// Close & drain mail worker, then prove rollback did NOT enqueue a 4th email.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := mailSvc.Close(ctx); err != nil {
		t.Fatalf("mailSvc.Close: %v", err)
	}
	if spy.count() != 3 {
		t.Fatalf("rollback must suppress AfterCommit email; expected 3 total emails, got %d", spy.count())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}
