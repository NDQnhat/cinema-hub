package scheduler

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cinema-hub-backend-go/internal/database"

	"github.com/DATA-DOG/go-sqlmock"
)

type fakeLocker struct {
	acquire  bool
	err      error
	calls    atomic.Int32
	lastName atomic.Value
}

func (f *fakeLocker) TryLock(_ context.Context, name string, _, _ time.Duration) (*database.LockHandle, bool, error) {
	f.calls.Add(1)
	f.lastName.Store(name)
	if f.err != nil {
		return nil, false, f.err
	}
	if !f.acquire {
		return nil, false, nil
	}
	return &database.LockHandle{}, true, nil
}

func TestSchedulerValidationCronAndLockSkip(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	fl := &fakeLocker{acquire: false}
	s := New(fl, silent)

	// Invalid specs rejected.
	if err := s.Register(JobSpec{Name: "", Interval: time.Second, Fn: func(context.Context) error { return nil }}); err == nil {
		t.Fatal("expected error for empty name")
	}
	if err := s.Register(JobSpec{Name: strings.Repeat("a", 65), Interval: time.Second, Fn: func(context.Context) error { return nil }}); err == nil {
		t.Fatal("expected error for name > 64")
	}
	if err := s.Register(JobSpec{Name: "both", CronExpr: "0 0 3 * * *", Interval: time.Second, Fn: func(context.Context) error { return nil }}); err == nil {
		t.Fatal("expected error when both CronExpr and Interval set")
	}

	// Valid Spring 6-field cron accepted.
	if err := s.Register(JobSpec{
		Name:     "purgeExpiredRefreshTokens",
		CronExpr: "0 0 3 * * *",
		Fn:       func(context.Context) error { return nil },
	}); err != nil {
		t.Fatalf("Register 6-field cron failed: %v", err)
	}

	// Duplicate rejected.
	if err := s.Register(JobSpec{
		Name:     "purgeExpiredRefreshTokens",
		CronExpr: "0 0 3 * * *",
		Fn:       func(context.Context) error { return nil },
	}); err == nil {
		t.Fatal("expected duplicate job error")
	}

	var ran atomic.Bool
	if err := s.Register(JobSpec{
		Name:     "skipJob",
		CronExpr: "* * * * * *",
		Fn: func(context.Context) error {
			ran.Store(true)
			return nil
		},
	}); err != nil {
		t.Fatalf("Register skipJob failed: %v", err)
	}

	s.Start()
	time.Sleep(1150 * time.Millisecond)
	if err := s.Stop(context.Background()); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if fl.calls.Load() == 0 {
		t.Fatal("expected TryLock to be invoked on cron tick")
	}
	if ran.Load() {
		t.Fatal("job MUST NOT run when ShedLock is not acquired")
	}
}

func TestSchedulerPanicRecoveryUnlockWithFreshContextAndGracefulStop(t *testing.T) {
	silent := slog.New(slog.NewTextHandler(io.Discard, nil))
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// Expect two acquisitions: first panics (unlock still runs!), second runs gracefully through Stop().
	mock.ExpectExec("INSERT IGNORE INTO shedlock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE shedlock SET lock_until = CASE").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT IGNORE INTO shedlock").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE shedlock SET lock_until = CASE").WillReturnResult(sqlmock.NewResult(0, 1))

	sl := database.NewShedLock(db, "test-node", time.Minute)
	s := New(sl, silent)

	var panicRuns atomic.Int32
	var inFlightDone atomic.Bool
	started := make(chan struct{}, 1)

	if err := s.Register(JobSpec{
		Name:           "panicThenWait",
		CronExpr:       "* * * * * *",
		LockAtMostFor:  30 * time.Second,
		LockAtLeastFor: 5 * time.Second,
		Fn: func(ctx context.Context) error {
			n := panicRuns.Add(1)
			if n == 1 {
				panic("simulated job panic")
			}
			select {
			case started <- struct{}{}:
			default:
			}
			<-ctx.Done()
			time.Sleep(30 * time.Millisecond)
			inFlightDone.Store(true)
			return nil
		},
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	s.Start()
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("timed out waiting for second execution after panic recovery")
	}

	stopCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.Stop(stopCtx); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if !inFlightDone.Load() {
		t.Fatal("Stop must wait for in-flight job to complete")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}
