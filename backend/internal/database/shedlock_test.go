package database

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestShedLockInsertWinAndIdempotentUnlock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	sl := NewShedLock(db, "node-a:123", 10*time.Minute)

	mock.ExpectExec("INSERT IGNORE INTO shedlock").
		WithArgs("cancelExpiredBookings", int64(50_000_000), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	handle, acquired, err := sl.TryLock(context.Background(), "cancelExpiredBookings", 50*time.Second, 10*time.Second)
	if err != nil {
		t.Fatalf("TryLock error: %v", err)
	}
	if !acquired || handle == nil {
		t.Fatal("expected lock acquisition via INSERT IGNORE")
	}
	if !strings.HasPrefix(handle.LockedBy(), "node-a:123:") {
		t.Errorf("unexpected lockedBy: %s", handle.LockedBy())
	}

	mock.ExpectExec(`UPDATE shedlock SET lock_until = CASE WHEN TIMESTAMPADD\(MICROSECOND, \?, locked_at\) > NOW\(3\)`).
		WithArgs(int64(10_000_000), int64(10_000_000), "cancelExpiredBookings", handle.LockedBy()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := handle.Unlock(context.Background()); err != nil {
		t.Fatalf("Unlock error: %v", err)
	}
	// Second Unlock is a no-op (no extra SQL expected).
	if err := handle.Unlock(context.Background()); err != nil {
		t.Fatalf("second Unlock error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestShedLockTakeoverAndSkipWhenHeld(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	sl := NewShedLock(db, "node-b:456", 0)

	// Takeover path: INSERT affects 0, UPDATE affects 1.
	mock.ExpectExec("INSERT IGNORE INTO shedlock").
		WithArgs("jobA", DefaultLockAtMostFor.Microseconds(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE shedlock SET lock_until = TIMESTAMPADD.*lock_until <= NOW\\(3\\)").
		WithArgs(DefaultLockAtMostFor.Microseconds(), sqlmock.AnyArg(), "jobA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	h, ok, err := sl.TryLock(context.Background(), "jobA", 0, 0)
	if err != nil || !ok || h == nil {
		t.Fatalf("expected takeover success, got ok=%v err=%v", ok, err)
	}

	// Held path: INSERT affects 0, UPDATE affects 0.
	mock.ExpectExec("INSERT IGNORE INTO shedlock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE shedlock SET lock_until = TIMESTAMPADD").WillReturnResult(sqlmock.NewResult(0, 0))

	h2, ok2, err2 := sl.TryLock(context.Background(), "jobA", time.Minute, time.Second)
	if err2 != nil || ok2 || h2 != nil {
		t.Fatalf("expected skip when held, got h=%v ok=%v err=%v", h2, ok2, err2)
	}

	// DB error MUST propagate instead of silently skipping.
	mock.ExpectExec("INSERT IGNORE INTO shedlock").WillReturnError(errors.New("mysql down"))
	if _, _, err := sl.TryLock(context.Background(), "jobA", time.Minute, time.Second); err == nil {
		t.Fatal("expected DB error to propagate")
	}

	// Name > 64 chars rejected before hitting DB.
	if _, _, err := sl.TryLock(context.Background(), strings.Repeat("x", 65), time.Minute, time.Second); err == nil {
		t.Fatal("expected error for name > 64 chars")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
