package payment

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSQLRepositoryJoinedQueriesExactSePayGuardAndLocks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)

	// 1. Joined payment list avoids N+1 (LEFT JOIN bookings & users, ORDER BY p.created_at DESC).
	payDetailCols := []string{
		"id", "booking_id", "booking_code", "final_amount", "full_name", "email",
		"provider", "transaction_code", "amount", "status",
		"paid_at", "raw_response", "created_at", "updated_at",
	}
	mock.ExpectQuery(regexp.QuoteMeta("LEFT JOIN bookings b ON b.id = p.booking_id") + ".*" +
		regexp.QuoteMeta("LEFT JOIN users u ON u.id = b.user_id") + ".*" +
		regexp.QuoteMeta("ORDER BY p.created_at DESC")).
		WillReturnRows(sqlmock.NewRows(payDetailCols).
			AddRow(1, 10, "BK10", []byte("100000"), "Alice", "alice@x.com", "SEPAY", "SEPAY_BK10", []byte("100000"), "SUCCESS", now, `{"sepayTransaction":{"id":123}}`, now, now))
	list, err := repo.FindAllPaymentsWithDetails(ctx)
	if err != nil || len(list) != 1 || *list[0].BookingCode != "BK10" || *list[0].UserEmail != "alice@x.com" {
		t.Fatalf("FindAllPaymentsWithDetails failed: %+v err=%v", list, err)
	}

	// 2. Exact SePay duplicate transaction guard (fixes Java LIKE '%"id":12%' collision).
	mock.ExpectQuery(regexp.QuoteMeta("WHERE status = 'SUCCESS'") + ".*" +
		regexp.QuoteMeta("JSON_UNQUOTE(JSON_EXTRACT(raw_response, '$.sepayTransaction.id')) = ?")).
		WithArgs("12").
		WillReturnRows(sqlmock.NewRows([]string{"1"}))
	dup, err := repo.ExistsSuccessSePayTxID(ctx, 12)
	if err != nil || dup {
		t.Fatalf("ExistsSuccessSePayTxID(12) = %v err=%v", dup, err)
	}

	// 3. PayOS orderCode collision EXISTS check.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT 1 FROM payments WHERE transaction_code = ? LIMIT 1")).
		WithArgs("PAYOS_900001").
		WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	exists, err := repo.ExistsTransactionCode(ctx, "PAYOS_900001")
	if err != nil || !exists {
		t.Fatalf("ExistsTransactionCode failed: %v err=%v", exists, err)
	}

	// 4. FOR UPDATE locks on bookings, payments, refund_requests, loyalty_points.
	mock.ExpectQuery(regexp.QuoteMeta("FROM bookings") + ".*" + regexp.QuoteMeta("WHERE id = ? FOR UPDATE")).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "booking_code", "user_id", "showtime_id", "subtotal_ticket", "subtotal_food",
			"discount_amount", "final_amount", "status", "expires_at", "points_used", "points_discount",
		}).AddRow(10, "BK10", int64(5), int64(7), []byte("100000"), []byte("20000"), []byte("10000"), []byte("110000"), "PENDING", now, 0, []byte("0")))
	if b, err := repo.LockBookingByID(ctx, 10); err != nil || b == nil || b.FinalAmount != 110000 {
		t.Fatalf("LockBookingByID failed: %+v err=%v", b, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("FROM payments WHERE id = ? FOR UPDATE")).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "booking_id", "provider", "transaction_code", "amount", "status",
			"paid_at", "raw_response", "created_at", "updated_at",
		}).AddRow(1, 10, "VNPAY", "PAYOS_10", []byte("110000"), "PENDING", nil, nil, now, now))
	if p, err := repo.LockPaymentByID(ctx, 1); err != nil || p == nil || p.BookingID != 10 {
		t.Fatalf("LockPaymentByID failed: %+v err=%v", p, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("FROM refund_requests") + ".*" + regexp.QuoteMeta("WHERE id = ? FOR UPDATE")).
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "booking_id", "user_id", "payment_id", "amount", "reason", "status",
			"admin_note", "reviewed_by", "reviewed_at", "created_at",
		}).AddRow(3, 10, 5, 1, []byte("110000"), "change plans", "PENDING", nil, nil, nil, now))
	if rr, err := repo.LockRefundRequestByID(ctx, 3); err != nil || rr == nil || rr.Status != domain.RefundRequestStatusPending {
		t.Fatalf("LockRefundRequestByID failed: %+v err=%v", rr, err)
	}

	mock.ExpectQuery(regexp.QuoteMeta("FROM loyalty_points") + ".*" + regexp.QuoteMeta("WHERE user_id = ? FOR UPDATE")).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{
			"user_id", "current_points", "total_earned", "total_spend", "total_tickets", "tier", "updated_at",
		}).AddRow(5, 50, 100, []byte("500000"), 6, "SILVER", now))
	if lp, err := repo.LockLoyaltyProfile(ctx, 5); err != nil || lp == nil || lp.Tier != domain.LoyaltyTierSilver {
		t.Fatalf("LockLoyaltyProfile failed: %+v err=%v", lp, err)
	}

	// 5. Joined refund list with status filter.
	mock.ExpectQuery(regexp.QuoteMeta("LEFT JOIN bookings b ON b.id = r.booking_id") + ".*" +
		regexp.QuoteMeta("WHERE r.status = ? ORDER BY r.created_at DESC")).
		WithArgs("PENDING").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "booking_id", "booking_code", "title", "start_time",
			"user_id", "full_name", "email", "payment_id", "amount",
			"reason", "status", "admin_note", "reviewed_by", "rv_name",
			"reviewed_at", "created_at",
			"bank_bin", "bank_name", "bank_short_name", "bank_logo_url",
			"bank_account_no", "bank_account_name",
			"proof_public_id", "proof_format", "proof_uploaded_at",
			"rejection_reason_code", "updated_at",
		}).AddRow(3, 10, "BK10", "Movie X", now.Add(24*time.Hour), 5, "Alice", "alice@x.com", 1, []byte("110000"), "reason", "PENDING", nil, nil, nil, nil, now, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))
	pending := domain.RefundRequestStatusPending
	rrs, err := repo.FindAllRefundRequestsWithDetails(ctx, &pending)
	if err != nil || len(rrs) != 1 || *rrs[0].MovieTitle != "Movie X" {
		t.Fatalf("FindAllRefundRequestsWithDetails failed: %+v err=%v", rrs, err)
	}

	// 6. Paginated point_logs with LEFT JOIN bookings and LIMIT ? OFFSET ?.
	mock.ExpectQuery(regexp.QuoteMeta("LEFT JOIN bookings b ON b.id = pl.booking_id") + ".*" +
		regexp.QuoteMeta("WHERE pl.user_id = ?") + ".*" +
		regexp.QuoteMeta("ORDER BY pl.created_at DESC") + ".*" +
		regexp.QuoteMeta("LIMIT ? OFFSET ?")).
		WithArgs(int64(5), 20, 40).
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id", "booking_code", "change_amount", "action_type", "reason", "created_at"}).
			AddRow(9, 10, "BK10", -5, "SPEND", "Redeem", now))
	logs, err := repo.FindPointLogsByUserID(ctx, 5, 20, 40)
	if err != nil || len(logs) != 1 || logs[0].ChangeAmount != -5 {
		t.Fatalf("FindPointLogsByUserID failed: %+v err=%v", logs, err)
	}

	// 7. Audit log insert writes JSON columns.
	oldJSON := `{"status":"PENDING"}`
	newJSON := `{"status":"APPROVED"}`
	adminID := int64(1)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO audit_logs (user_id, action, entity_name, entity_id, old_data, new_data, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)")).
		WithArgs(adminID, "REFUND_APPROVED", "refund_requests", int64(3), oldJSON, newJSON, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertAuditLog(ctx, AuditLogRecord{
		UserID: &adminID, Action: "REFUND_APPROVED", EntityName: "refund_requests",
		EntityID: 3, OldData: &oldJSON, NewData: &newJSON, CreatedAt: now,
	}); err != nil {
		t.Fatalf("InsertAuditLog failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryRemainingMethodsAndHelpers(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewSQLRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 11, 30, 0, 0, time.Local)

	// FindUserByID (found + ErrNoRows).
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, email, full_name, phone FROM users WHERE id = ?")).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "full_name", "phone"}).AddRow(5, "u@x.com", "User Five", "0909"))
	if u, err := repo.FindUserByID(ctx, 5); err != nil || u == nil || u.Phone == nil || *u.Phone != "0909" {
		t.Fatalf("FindUserByID(5) failed: %+v err=%v", u, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, email, full_name, phone FROM users WHERE id = ?")).
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)
	if u, err := repo.FindUserByID(ctx, 999); err != nil || u != nil {
		t.Fatalf("FindUserByID(999) expected nil, got %+v err=%v", u, err)
	}

	// UpdateBookingStatus & UpdateBookingRedemption.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET status = ? WHERE id = ?")).
		WithArgs("PENDING", int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateBookingStatus(ctx, 10, domain.BookingStatusPending); err != nil {
		t.Fatalf("UpdateBookingStatus failed: %v", err)
	}
	mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET points_used = ?, points_discount = ?, final_amount = ? WHERE id = ?")).
		WithArgs(20, int64(20000), int64(80000), int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateBookingRedemption(ctx, 10, 20, 20000, 80000); err != nil {
		t.Fatalf("UpdateBookingRedemption failed: %v", err)
	}

	// FindPaymentBookingID & FindPaymentBookingIDByTxCode.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT booking_id FROM payments WHERE id = ?")).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"booking_id"}).AddRow(int64(10)))
	if bid, err := repo.FindPaymentBookingID(ctx, 1); err != nil || bid == nil || *bid != 10 {
		t.Fatalf("FindPaymentBookingID failed: %v err=%v", bid, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT booking_id FROM payments WHERE transaction_code = ?")).
		WithArgs("PAYOS_10").
		WillReturnRows(sqlmock.NewRows([]string{"booking_id"}).AddRow(int64(10)))
	if bid, err := repo.FindPaymentBookingIDByTxCode(ctx, "PAYOS_10"); err != nil || bid == nil || *bid != 10 {
		t.Fatalf("FindPaymentBookingIDByTxCode failed: %v err=%v", bid, err)
	}

	// FindSePayCandidateByBookingCode: SEPAY preferred, fallback when absent, nil when none.
	mock.ExpectQuery(regexp.QuoteMeta("WHERE b.booking_code = ? AND p.provider = 'SEPAY'")).
		WithArgs("BK1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id"}).AddRow(int64(7), int64(10)))
	if c, err := repo.FindSePayCandidateByBookingCode(ctx, "BK1"); err != nil || c == nil || c.PaymentID != 7 {
		t.Fatalf("FindSePayCandidateByBookingCode SEPAY failed: %+v err=%v", c, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("WHERE b.booking_code = ? AND p.provider = 'SEPAY'")).
		WithArgs("BK2").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta("WHERE b.booking_code = ?")).
		WithArgs("BK2").
		WillReturnRows(sqlmock.NewRows([]string{"id", "booking_id"}).AddRow(int64(8), int64(11)))
	if c, err := repo.FindSePayCandidateByBookingCode(ctx, "BK2"); err != nil || c == nil || c.PaymentID != 8 {
		t.Fatalf("FindSePayCandidateByBookingCode fallback failed: %+v err=%v", c, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("WHERE b.booking_code = ? AND p.provider = 'SEPAY'")).
		WithArgs("NONE").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta("WHERE b.booking_code = ?")).
		WithArgs("NONE").
		WillReturnError(sql.ErrNoRows)
	if c, err := repo.FindSePayCandidateByBookingCode(ctx, "NONE"); err != nil || c != nil {
		t.Fatalf("FindSePayCandidateByBookingCode missing expected nil, got %+v err=%v", c, err)
	}

	// FindPaymentByTxCode, LockPaymentByTxCode, FindFirstSuccessPaymentIDByBookingID.
	payCols := []string{"id", "booking_id", "provider", "transaction_code", "amount", "status", "paid_at", "raw_response", "created_at", "updated_at"}
	mock.ExpectQuery(regexp.QuoteMeta("FROM payments WHERE transaction_code = ?")).
		WithArgs("PAYOS_10").
		WillReturnRows(sqlmock.NewRows(payCols).AddRow(1, 10, "VNPAY", "PAYOS_10", "100000.00", "PENDING", nil, nil, now, now))
	if p, err := repo.FindPaymentByTxCode(ctx, "PAYOS_10"); err != nil || p == nil || p.Amount != 100000 {
		t.Fatalf("FindPaymentByTxCode failed: %+v err=%v", p, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("FROM payments WHERE transaction_code = ? FOR UPDATE")).
		WithArgs("PAYOS_10").
		WillReturnRows(sqlmock.NewRows(payCols).AddRow(1, 10, "VNPAY", "PAYOS_10", uint64(100000), "PENDING", nil, nil, now, now))
	if p, err := repo.LockPaymentByTxCode(ctx, "PAYOS_10"); err != nil || p == nil || p.Amount != 100000 {
		t.Fatalf("LockPaymentByTxCode failed: %+v err=%v", p, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id FROM payments WHERE booking_id = ? AND status = 'SUCCESS' ORDER BY id ASC LIMIT 1")).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(2)))
	if pid, err := repo.FindFirstSuccessPaymentIDByBookingID(ctx, 10); err != nil || pid == nil || *pid != 2 {
		t.Fatalf("FindFirstSuccessPaymentIDByBookingID failed: %v err=%v", pid, err)
	}

	// FindPaymentByIDWithDetails & FindPaymentsByBookingIDWithDetails.
	payDetailCols := []string{
		"id", "booking_id", "booking_code", "final_amount", "full_name", "email",
		"provider", "transaction_code", "amount", "status",
		"paid_at", "raw_response", "created_at", "updated_at",
	}
	mock.ExpectQuery(regexp.QuoteMeta("WHERE p.id = ?")).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows(payDetailCols).AddRow(2, 10, "BK10", int64(100000), "Alice", "a@x.com", "CASH", "CASH_2", int64(100000), "SUCCESS", now, nil, now, now))
	if p, err := repo.FindPaymentByIDWithDetails(ctx, 2); err != nil || p == nil || *p.UserFullName != "Alice" {
		t.Fatalf("FindPaymentByIDWithDetails failed: %+v err=%v", p, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("WHERE p.booking_id = ? ORDER BY p.created_at DESC")).
		WithArgs(int64(10)).
		WillReturnRows(sqlmock.NewRows(payDetailCols).AddRow(2, 10, "BK10", int64(100000), "Alice", "a@x.com", "CASH", "CASH_2", int64(100000), "SUCCESS", now, nil, now, now))
	if list, err := repo.FindPaymentsByBookingIDWithDetails(ctx, 10); err != nil || len(list) != 1 {
		t.Fatalf("FindPaymentsByBookingIDWithDetails failed: %+v err=%v", list, err)
	}

	// InsertPayment (non-nil and nil PaidAt covering nullableTime), UpdatePayment, DeletePaymentByID.
	txCode := "TX_INS"
	rawResp := `{"k":"v"}`
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO payments")).
		WithArgs(int64(10), "SEPAY", txCode, int64(100000), "SUCCESS", now, rawResp, now, now).
		WillReturnResult(sqlmock.NewResult(55, 1))
	id, err := repo.InsertPayment(ctx, &PaymentRecord{
		BookingID: 10, Provider: domain.PaymentProviderSePay, TransactionCode: &txCode,
		Amount: 100000, Status: domain.PaymentStatusSuccess, PaidAt: &now, RawResponse: &rawResp,
		CreatedAt: &now, UpdatedAt: &now,
	})
	if err != nil || id != 55 {
		t.Fatalf("InsertPayment failed: id=%d err=%v", id, err)
	}
	mock.ExpectExec(regexp.QuoteMeta("UPDATE payments")).
		WithArgs("SEPAY", txCode, int64(100000), "PENDING", nil, rawResp, now, int64(55)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdatePayment(ctx, &PaymentRecord{
		ID: 55, Provider: domain.PaymentProviderSePay, TransactionCode: &txCode,
		Amount: 100000, Status: domain.PaymentStatusPending, PaidAt: nil, RawResponse: &rawResp, UpdatedAt: &now,
	}); err != nil {
		t.Fatalf("UpdatePayment failed: %v", err)
	}
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM payments WHERE id = ?")).
		WithArgs(int64(55)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.DeletePaymentByID(ctx, 55); err != nil {
		t.Fatalf("DeletePaymentByID failed: %v", err)
	}

	// FindRefundRequestByIDWithDetails, FindAllRefundRequestsWithDetails (nil status), UpdateRefundRequestDecision.
	rrCols := []string{
		"id", "booking_id", "booking_code", "title", "start_time",
		"user_id", "full_name", "email", "payment_id", "amount",
		"reason", "status", "admin_note", "reviewed_by", "rv_name",
		"reviewed_at", "created_at",
		"bank_bin", "bank_name", "bank_short_name", "bank_logo_url",
		"bank_account_no", "bank_account_name",
		"proof_public_id", "proof_format", "proof_uploaded_at",
		"rejection_reason_code", "updated_at",
	}
	mock.ExpectQuery(regexp.QuoteMeta("WHERE r.id = ?")).
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows(rrCols).AddRow(3, 10, "BK10", "Movie", now, 5, "Alice", "a@x.com", 2, []byte("100000"), "r", "APPROVED", "ok", 1, "Admin", now, now, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))
	if rr, err := repo.FindRefundRequestByIDWithDetails(ctx, 3); err != nil || rr == nil || *rr.ReviewedByName != "Admin" {
		t.Fatalf("FindRefundRequestByIDWithDetails failed: %+v err=%v", rr, err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("LEFT JOIN users rv ON rv.id = r.reviewed_by") + ".*" + regexp.QuoteMeta("ORDER BY r.created_at DESC")).
		WillReturnRows(sqlmock.NewRows(rrCols))
	if list, err := repo.FindAllRefundRequestsWithDetails(ctx, nil); err != nil || len(list) != 0 {
		t.Fatalf("FindAllRefundRequestsWithDetails(nil) failed: %+v err=%v", list, err)
	}
	mock.ExpectExec(regexp.QuoteMeta("UPDATE refund_requests")).
		WithArgs("APPROVED", "ok", int64(1), now, int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateRefundRequestDecision(ctx, 3, domain.RefundRequestStatusApproved, "ok", 1, now); err != nil {
		t.Fatalf("UpdateRefundRequestDecision failed: %v", err)
	}

	// FindLoyaltyConfig (exercises parseDecimalBps []byte, string, int64), InsertDefaultLoyaltyConfig, UpdateLoyaltyConfig.
	cfgCols := []string{
		"id", "vnd_per_point", "point_redeem_value_vnd", "max_redeem_percent",
		"silver_min_points", "silver_min_spend", "silver_min_tickets", "silver_multiplier",
		"gold_min_points", "gold_min_spend", "gold_min_tickets", "gold_multiplier",
		"platinum_min_points", "platinum_min_spend", "platinum_min_tickets", "platinum_multiplier",
		"updated_at",
	}
	mock.ExpectQuery(regexp.QuoteMeta("FROM loyalty_configs") + ".*" + regexp.QuoteMeta("WHERE id = ?")).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(cfgCols).AddRow(
			1, []byte("10000"), []byte("1000"), 50,
			100, []byte("0"), 5, []byte("1.10"),
			500, []byte("1000000"), 20, "1.25",
			1000, []byte("3000000"), 50, int64(2),
			now,
		))
	cfg, err := repo.FindLoyaltyConfig(ctx)
	if err != nil || cfg == nil || cfg.SilverMultBps != 110 || cfg.GoldMultBps != 125 || cfg.PlatinumMultBps != 200 {
		t.Fatalf("FindLoyaltyConfig failed: %+v err=%v", cfg, err)
	}
	if bps, err := parseDecimalBps(nil, 110); err != nil || bps != 110 {
		t.Fatalf("parseDecimalBps(nil) = %d %v", bps, err)
	}
	if _, err := parseDecimalBps("bad", 110); err == nil {
		t.Fatal("expected error from parseDecimalBps(bad)")
	}
	defCfg := booking.DefaultLoyaltyConfig()
	mock.ExpectExec(regexp.QuoteMeta("INSERT IGNORE INTO loyalty_configs")).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertDefaultLoyaltyConfig(ctx, defCfg, now); err != nil {
		t.Fatalf("InsertDefaultLoyaltyConfig failed: %v", err)
	}
	mock.ExpectExec(regexp.QuoteMeta("UPDATE loyalty_configs")).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateLoyaltyConfig(ctx, defCfg, now); err != nil {
		t.Fatalf("UpdateLoyaltyConfig failed: %v", err)
	}

	// FindLoyaltyProfile, InsertLoyaltyProfile, UpdateLoyaltyProfile, FindAllLoyaltyMembersWithUser, InsertPointLog.
	mock.ExpectQuery(regexp.QuoteMeta("FROM loyalty_points") + ".*" + regexp.QuoteMeta("WHERE user_id = ?")).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "current_points", "total_earned", "total_spend", "total_tickets", "tier", "updated_at"}).
			AddRow(5, 10, 20, []byte("100000"), 2, "BRONZE", now))
	if lp, err := repo.FindLoyaltyProfile(ctx, 5); err != nil || lp == nil || lp.CurrentPoints != 10 {
		t.Fatalf("FindLoyaltyProfile failed: %+v err=%v", lp, err)
	}
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO loyalty_points")).
		WithArgs(int64(5), 0, 0, int64(0), 0, "BRONZE", now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.InsertLoyaltyProfile(ctx, LoyaltyMemberRecord{UserID: 5, Tier: domain.LoyaltyTierBronze, UpdatedAt: &now}); err != nil {
		t.Fatalf("InsertLoyaltyProfile failed: %v", err)
	}
	mock.ExpectExec(regexp.QuoteMeta("UPDATE loyalty_points")).
		WithArgs(10, 10, int64(100000), 1, "BRONZE", now, int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.UpdateLoyaltyProfile(ctx, LoyaltyMemberRecord{UserID: 5, CurrentPoints: 10, TotalEarned: 10, TotalSpend: 100000, TotalTickets: 1, Tier: domain.LoyaltyTierBronze, UpdatedAt: &now}); err != nil {
		t.Fatalf("UpdateLoyaltyProfile failed: %v", err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("FROM loyalty_points lp") + ".*" + regexp.QuoteMeta("ORDER BY lp.total_earned DESC")).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "full_name", "email", "current_points", "total_earned", "total_spend", "total_tickets", "tier", "updated_at"}).
			AddRow(5, "Alice", "a@x.com", 10, 20, []byte("100000"), 2, "SILVER", now))
	if members, err := repo.FindAllLoyaltyMembersWithUser(ctx); err != nil || len(members) != 1 || *members[0].FullName != "Alice" {
		t.Fatalf("FindAllLoyaltyMembersWithUser failed: %+v err=%v", members, err)
	}
	act := domain.PointActionTypeEarn
	reason := "[Admin] Bonus"
	bkID := int64(10)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO point_logs")).
		WithArgs(int64(5), bkID, 10, "EARN", reason, now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := repo.InsertPointLog(ctx, PointLogRecord{UserID: 5, BookingID: &bkID, ChangeAmount: 10, ActionType: &act, Reason: &reason, CreatedAt: &now}); err != nil {
		t.Fatalf("InsertPointLog failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestSQLRepositoryWithSePayTxLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewSQLRepository(db)
	ctx := context.Background()

	// 1. Happy path: GET_LOCK(1) -> Begin -> SQL -> Commit -> RELEASE_LOCK.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT GET_LOCK(?, 5)")).
		WithArgs("sepay_tx_123").
		WillReturnRows(sqlmock.NewRows([]string{"locked"}).AddRow(int64(1)))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE bookings SET status = ? WHERE id = ?")).
		WithArgs("PAID", int64(10)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT RELEASE_LOCK(?)")).
		WithArgs("sepay_tx_123").
		WillReturnRows(sqlmock.NewRows([]string{"released"}).AddRow(int64(1)))

	if err := repo.WithSePayTxLock(ctx, 123, func(txCtx context.Context) error {
		return repo.UpdateBookingStatus(txCtx, 10, domain.BookingStatusPaid)
	}); err != nil {
		t.Fatalf("WithSePayTxLock happy path failed: %v", err)
	}

	// 2. Error path: GET_LOCK(1) -> Begin -> fn error -> Rollback -> RELEASE_LOCK.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT GET_LOCK(?, 5)")).
		WithArgs("sepay_tx_456").
		WillReturnRows(sqlmock.NewRows([]string{"locked"}).AddRow(int64(1)))
	mock.ExpectBegin()
	mock.ExpectRollback()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT RELEASE_LOCK(?)")).
		WithArgs("sepay_tx_456").
		WillReturnRows(sqlmock.NewRows([]string{"released"}).AddRow(int64(1)))

	wantErr := errors.New("tx failed")
	if err := repo.WithSePayTxLock(ctx, 456, func(context.Context) error { return wantErr }); !errors.Is(err, wantErr) {
		t.Fatalf("WithSePayTxLock error path got %v, want %v", err, wantErr)
	}

	// 3. Lock contention (GET_LOCK returns 0) -> 409 ConflictException without Begin or RELEASE_LOCK.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT GET_LOCK(?, 5)")).
		WithArgs("sepay_tx_789").
		WillReturnRows(sqlmock.NewRows([]string{"locked"}).AddRow(int64(0)))
	var ce *domain.ConflictException
	if err := repo.WithSePayTxLock(ctx, 789, func(context.Context) error {
		t.Fatal("callback must not execute when GET_LOCK returned 0")
		return nil
	}); !errors.As(err, &ce) {
		t.Fatalf("expected ConflictException when GET_LOCK=0, got %v", err)
	}

	// 4. GET_LOCK returns NULL -> 409 ConflictException.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT GET_LOCK(?, 5)")).
		WithArgs("sepay_tx_790").
		WillReturnRows(sqlmock.NewRows([]string{"locked"}).AddRow(nil))
	if err := repo.WithSePayTxLock(ctx, 790, func(context.Context) error {
		t.Fatal("callback must not execute when GET_LOCK returned NULL")
		return nil
	}); !errors.As(err, &ce) {
		t.Fatalf("expected ConflictException when GET_LOCK=NULL, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
