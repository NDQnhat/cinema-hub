package database

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestWithTxAfterCommitOrderAndPanicIsolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	var events []string
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE items SET qty = 1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = WithTx(context.Background(), db, func(ctx context.Context, tx *Tx) error {
		events = append(events, "tx-start")
		tx.AfterCommit(func() { events = append(events, "hook-1") })

		// Nested WithTx joins outermost transaction.
		if err := WithTx(ctx, db, func(innerCtx context.Context, innerTx *Tx) error {
			if innerTx != tx {
				t.Fatal("nested WithTx did not join parent tx")
			}
			AfterCommit(innerCtx, func() {
				events = append(events, "hook-2-panic")
				panic("boom inside hook")
			})
			AfterCommit(innerCtx, func() { events = append(events, "hook-3") })
			return nil
		}); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, "UPDATE items SET qty = 1"); err != nil {
			return err
		}
		events = append(events, "tx-end-before-commit")
		return nil
	})
	if err != nil {
		t.Fatalf("WithTx failed: %v", err)
	}

	want := []string{"tx-start", "tx-end-before-commit", "hook-1", "hook-2-panic", "hook-3"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWithTxRollbackSkipsAfterCommit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	hookCalled := false
	mock.ExpectBegin()
	mock.ExpectRollback()

	wantErr := errors.New("domain failure")
	gotErr := WithTx(context.Background(), db, func(ctx context.Context, tx *Tx) error {
		tx.AfterCommit(func() { hookCalled = true })
		return wantErr
	})
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("got err %v, want %v", gotErr, wantErr)
	}
	if hookCalled {
		t.Fatal("AfterCommit hook must NOT execute on rollback")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWithTxDecisionCommitOnErrorNoRollbackFor(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	hookCalled := false
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE email_otps SET failed_attempts").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	otpErr := errors.New("invalid otp code")
	err = WithTxDecision(context.Background(), db, func(ctx context.Context, tx *Tx) (bool, error) {
		tx.AfterCommit(func() { hookCalled = true })
		_, _ = tx.ExecContext(ctx, "UPDATE email_otps SET failed_attempts = failed_attempts + 1")
		return true, otpErr
	})
	if !errors.Is(err, otpErr) {
		t.Fatalf("got %v, want %v", err, otpErr)
	}
	if hookCalled {
		t.Fatal("AfterCommit must not run when WithTxDecision returns a non-nil error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWithTxNestedSwallowedErrorTruncatesInnerAfterCommit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	var events []string
	mock.ExpectBegin()
	mock.ExpectCommit()

	err = WithTx(context.Background(), db, func(ctx context.Context, tx *Tx) error {
		tx.AfterCommit(func() { events = append(events, "outer-hook-1") })

		innerErr := WithTx(ctx, db, func(innerCtx context.Context, _ *Tx) error {
			AfterCommit(innerCtx, func() { events = append(events, "inner-hook-should-drop") })
			return errors.New("inner failed")
		})
		if innerErr == nil {
			t.Fatal("expected inner error")
		}

		// Panic inside nested WithTx recovered by outer must also drop inner hooks.
		func() {
			defer func() { _ = recover() }()
			_ = WithTx(ctx, db, func(innerCtx context.Context, _ *Tx) error {
				AfterCommit(innerCtx, func() { events = append(events, "inner-panic-hook-should-drop") })
				panic("inner boom")
			})
		}()

		tx.AfterCommit(func() { events = append(events, "outer-hook-2") })
		return nil
	})
	if err != nil {
		t.Fatalf("outer WithTx failed: %v", err)
	}

	want := []string{"outer-hook-1", "outer-hook-2"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestWithConnTxCommitRollbackAndNilConn(t *testing.T) {
	if err := WithConnTx(context.Background(), nil, func(context.Context, *Tx) error { return nil }); err == nil {
		t.Fatal("expected error for nil *sql.Conn")
	}

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("db.Conn: %v", err)
	}
	defer conn.Close()

	// Commit runs AfterCommit strictly after Commit completes.
	var events []string
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE payments SET status = 'SUCCESS'").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := WithConnTx(context.Background(), conn, func(ctx context.Context, tx *Tx) error {
		tx.AfterCommit(func() { events = append(events, "after-commit") })
		if err := WithConnTx(ctx, conn, func(innerCtx context.Context, innerTx *Tx) error {
			if innerTx != tx {
				t.Fatal("nested WithConnTx did not join parent tx")
			}
			return nil
		}); err != nil {
			return err
		}
		_, execErr := tx.ExecContext(ctx, "UPDATE payments SET status = 'SUCCESS'")
		events = append(events, "before-commit")
		return execErr
	}); err != nil {
		t.Fatalf("WithConnTx commit failed: %v", err)
	}
	if !reflect.DeepEqual(events, []string{"before-commit", "after-commit"}) {
		t.Fatalf("events = %v, want [before-commit after-commit]", events)
	}

	// Rollback suppresses AfterCommit.
	hookRan := false
	mock.ExpectBegin()
	mock.ExpectRollback()
	wantErr := errors.New("boom")
	if err := WithConnTx(context.Background(), conn, func(_ context.Context, tx *Tx) error {
		tx.AfterCommit(func() { hookRan = true })
		return wantErr
	}); !errors.Is(err, wantErr) || hookRan {
		t.Fatalf("WithConnTx rollback got err=%v hookRan=%v", err, hookRan)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
