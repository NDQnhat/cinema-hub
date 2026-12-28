package payment

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"cinema-hub-backend-go/internal/booking"
	"cinema-hub-backend-go/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
)

func TestLoyaltyConfigOrderingAndProfileProgress(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	repo.users[5] = &UserRecord{ID: 5, Email: "u@x.com", FullName: "Member Five"}
	svc := NewLoyaltyService(db, repo, silent, WithLoyaltyNow(func() time.Time { return now }))

	// Strict Silver < Gold < Platinum ordering enforced for points, spend, and tickets.
	var be *domain.BusinessException
	for _, mutate := range []func(*LoyaltyConfigRequest){
		func(r *LoyaltyConfigRequest) { v := *r.SilverMinPoints; r.GoldMinPoints = &v },
		func(r *LoyaltyConfigRequest) { v := *r.GoldMinPoints; r.PlatinumMinPoints = &v },
		func(r *LoyaltyConfigRequest) { r.GoldMinSpend = r.SilverMinSpend },
		func(r *LoyaltyConfigRequest) { r.PlatinumMinSpend = r.GoldMinSpend },
		func(r *LoyaltyConfigRequest) { v := *r.SilverMinTickets; r.GoldMinTickets = &v },
		func(r *LoyaltyConfigRequest) { v := *r.GoldMinTickets; r.PlatinumMinTickets = &v },
	} {
		req := sampleValidLoyaltyConfigRequest()
		mutate(&req)
		if _, err := svc.UpdateConfig(context.Background(), &req); !errors.As(err, &be) {
			t.Fatalf("expected 400 BusinessException for invalid tier ordering, got %v", err)
		}
	}

	// Valid config update succeeds, and GetConfig returns it.
	validReq := sampleValidLoyaltyConfigRequest()
	mock.ExpectBegin()
	mock.ExpectCommit()
	updated, err := svc.UpdateConfig(context.Background(), &validReq)
	if err != nil || updated.SilverMultiplier.String() != "1.10" {
		t.Fatalf("UpdateConfig failed: %+v err=%v", updated, err)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	loadedCfg, err := svc.GetConfig(context.Background())
	if err != nil || loadedCfg.GoldMultiplier.String() != "1.25" {
		t.Fatalf("GetConfig failed: %+v err=%v", loadedCfg, err)
	}
	if !isMySQLDuplicateKey(&mysql.MySQLError{Number: 1062}) || isMySQLDuplicateKey(errors.New("other")) {
		t.Fatal("isMySQLDuplicateKey mismatch")
	}

	// Auto-create BRONZE profile when missing.
	mock.ExpectBegin()
	mock.ExpectCommit()
	prof, err := svc.GetMyProfile(context.Background(), 5)
	if err != nil || prof.Tier != domain.LoyaltyTierBronze || prof.NextTier == nil || *prof.NextTier != domain.LoyaltyTierSilver || prof.NextTierProgressPercent != 0 {
		t.Fatalf("GetMyProfile default BRONZE failed: %+v err=%v", prof, err)
	}

	// PLATINUM profile omits next_tier and reports 100% progress with zero remaining.
	repo.loyaltyProfs[5] = &LoyaltyMemberRecord{UserID: 5, CurrentPoints: 300, TotalEarned: 1500, TotalSpend: 4000000, TotalTickets: 60, Tier: domain.LoyaltyTierPlatinum}
	mock.ExpectBegin()
	mock.ExpectCommit()
	plat, err := svc.GetMyProfile(context.Background(), 5)
	if err != nil || plat.NextTier != nil || plat.NextTierProgressPercent != 100 || plat.PointsToNextTier != 0 || plat.TierMultiplier.String() != "1.50" {
		t.Fatalf("GetMyProfile PLATINUM failed: %+v err=%v", plat, err)
	}

	// Pagination overflow guard returns empty slice without panicking.
	logs, err := svc.GetMyHistory(context.Background(), 5, math.MaxInt, 20)
	if err != nil || logs == nil || len(logs) != 0 {
		t.Fatalf("expected empty non-nil slice on pagination overflow, got %#v err=%v", logs, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}

func TestLoyaltyRedeemExactMathAndAdminAdjust(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := newFakeRepo()
	repo.users[5] = &UserRecord{ID: 5, Email: "u@x.com", FullName: "Member Five"}
	repo.loyaltyCfg = &LoyaltyConfigRecord{LoyaltyConfigRecord: booking.DefaultLoyaltyConfig()}
	repo.loyaltyProfs[5] = &LoyaltyMemberRecord{UserID: 5, CurrentPoints: 100, TotalEarned: 100, TotalSpend: 500000, TotalTickets: 5, Tier: domain.LoyaltyTierBronze}
	food := int64(50000)
	promo := int64(30000)
	// baseAfterPromo = 100000 + 50000 - 30000 = 120000
	// default max_redeem_percent=50 -> maxDiscount=60000; point_redeem_value_vnd=1000 -> maxRedeemablePoints=60
	repo.bookings[1] = &BookingRecord{ID: 1, BookingCode: "RD1", UserID: ptrI64(5), SubtotalTicket: 100000, SubtotalFood: &food, DiscountAmount: &promo, FinalAmount: 120000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	repo.bookings[2] = &BookingRecord{ID: 2, BookingCode: "RD2", UserID: ptrI64(9), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(10 * time.Minute)}
	repo.bookings[3] = &BookingRecord{ID: 3, BookingCode: "RD3", UserID: ptrI64(5), SubtotalTicket: 100000, FinalAmount: 100000, Status: domain.BookingStatusPending, ExpiresAt: now.Add(-time.Minute)}

	svc := NewLoyaltyService(db, repo, silent, WithLoyaltyNow(func() time.Time { return now }))

	// IDOR -> 403.
	var fe *domain.ForbiddenException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.RedeemPointsForBooking(context.Background(), 2, 5, 10); !errors.As(err, &fe) {
		t.Fatalf("expected 403 IDOR on redeem, got %v", err)
	}

	// Expired booking -> 400.
	var be *domain.BusinessException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.RedeemPointsForBooking(context.Background(), 3, 5, 10); !errors.As(err, &be) {
		t.Fatalf("expected 400 expired booking, got %v", err)
	}

	// Exceeding maxRedeemablePoints (61 > 60) -> 400.
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.RedeemPointsForBooking(context.Background(), 1, 5, 61); !errors.As(err, &be) {
		t.Fatalf("expected 400 exceeding cap, got %v", err)
	}

	// Exact cap (60 points) -> discount 60000, final 60000, remaining 40.
	mock.ExpectBegin()
	mock.ExpectCommit()
	res, err := svc.RedeemPointsForBooking(context.Background(), 1, 5, 60)
	if err != nil || res.PointsUsed != 60 || res.PointsDiscount != 60000 || res.FinalAmount != 60000 || res.RemainingPoints != 40 {
		t.Fatalf("RedeemPointsForBooking(60) failed: %+v err=%v", res, err)
	}

	// Double redeem -> 409 ConflictException.
	var ce *domain.ConflictException
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.RedeemPointsForBooking(context.Background(), 1, 5, 1); !errors.As(err, &ce) {
		t.Fatalf("expected 409 double redeem, got %v", err)
	}

	// Admin adjust: delta == 0 -> 400; negative balance -> 400.
	if _, err := svc.AdminAdjustPoints(context.Background(), 5, 0, "nope"); !errors.As(err, &be) {
		t.Fatalf("expected 400 delta=0, got %v", err)
	}
	mock.ExpectBegin()
	mock.ExpectRollback()
	if _, err := svc.AdminAdjustPoints(context.Background(), 5, -41, "too much"); !errors.As(err, &be) {
		t.Fatalf("expected 400 negative balance, got %v", err)
	}

	// Positive adjust increments total_earned and records "[Admin] " log; negative deducts only current_points.
	mock.ExpectBegin()
	mock.ExpectCommit()
	adjPos, err := svc.AdminAdjustPoints(context.Background(), 5, 10, "Compensation")
	if err != nil || adjPos.CurrentPoints != 50 || adjPos.TotalEarned != 110 {
		t.Fatalf("AdminAdjustPoints(+10) failed: %+v err=%v", adjPos, err)
	}
	mock.ExpectBegin()
	mock.ExpectCommit()
	adjNeg, err := svc.AdminAdjustPoints(context.Background(), 5, -20, "Correction")
	if err != nil || adjNeg.CurrentPoints != 30 || adjNeg.TotalEarned != 110 {
		t.Fatalf("AdminAdjustPoints(-20) failed: %+v err=%v", adjNeg, err)
	}
	lastLog := repo.pointLogs[len(repo.pointLogs)-1]
	if lastLog.ChangeAmount != -20 || *lastLog.ActionType != domain.PointActionTypeSpend || !strings.HasPrefix(*lastLog.Reason, "[Admin] Correction") {
		t.Fatalf("unexpected point log after admin adjust: %+v", lastLog)
	}

	// Reason boundary: 248 runes rejected (prevents VARCHAR(255) overflow); 247 runes fits exact 255 runes.
	if _, err := svc.AdminAdjustPoints(context.Background(), 5, 1, strings.Repeat("ă", 248)); !errors.As(err, &be) {
		t.Fatalf("expected 400 BusinessException on 248-rune reason, got %v", err)
	}
	maxReason := strings.Repeat("ă", 247)
	mock.ExpectBegin()
	mock.ExpectCommit()
	if _, err := svc.AdminAdjustPoints(context.Background(), 5, 1, maxReason); err != nil {
		t.Fatalf("expected 247-rune reason to succeed, got %v", err)
	}
	storedReason := *repo.pointLogs[len(repo.pointLogs)-1].Reason
	if utf8.RuneCountInString(storedReason) != 255 {
		t.Fatalf("expected exact 255-rune stored reason, got %d", utf8.RuneCountInString(storedReason))
	}

	// GetAllMembersAdmin returns joined user info.
	members, err := svc.GetAllMembersAdmin(context.Background())
	if err != nil || len(members) != 1 || members[0].Email == nil || *members[0].Email != "u@x.com" {
		t.Fatalf("GetAllMembersAdmin failed: %+v err=%v", members, err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sqlmock unmet: %v", err)
	}
}
