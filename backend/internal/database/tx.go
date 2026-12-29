package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

type txContextKey struct{}

// Tx wraps *sql.Tx and maintains an ordered list of AfterCommit callbacks that run
// strictly after Commit succeeds so SMTP / SSE I/O never holds DB locks or connections.
type Tx struct {
	tx           *sql.Tx
	afterCommit  []func()
	rollbackOnly bool
}

// Raw returns the underlying *sql.Tx.
func (t *Tx) Raw() *sql.Tx {
	return t.tx
}

// ExecContext delegates to the underlying *sql.Tx.
func (t *Tx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(ctx, query, args...)
}

// QueryContext delegates to the underlying *sql.Tx.
func (t *Tx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, query, args...)
}

// QueryRowContext delegates to the underlying *sql.Tx.
func (t *Tx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, query, args...)
}

// PrepareContext delegates to the underlying *sql.Tx.
func (t *Tx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return t.tx.PrepareContext(ctx, query)
}

// AfterCommit registers fn to run FIFO only after the outermost transaction commits cleanly.
func (t *Tx) AfterCommit(fn func()) {
	if fn == nil {
		return
	}
	t.afterCommit = append(t.afterCommit, fn)
}

// TxFromContext retrieves the active *Tx from ctx, if any.
func TxFromContext(ctx context.Context) (*Tx, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(txContextKey{}).(*Tx)
	return tx, ok && tx != nil
}

// AfterCommit registers fn on the active transaction in ctx.
// Returns false if no transaction is attached to ctx.
func AfterCommit(ctx context.Context, fn func()) bool {
	tx, ok := TxFromContext(ctx)
	if !ok {
		return false
	}
	tx.AfterCommit(fn)
	return true
}

// WithTx executes fn inside a database transaction. If ctx already carries an active *Tx,
// fn joins that transaction and AfterCommit hooks execute only after the outermost commit.
func WithTx(ctx context.Context, db *sql.DB, fn func(ctx context.Context, tx *Tx) error) (retErr error) {
	if existing, ok := TxFromContext(ctx); ok {
		return joinExistingTx(ctx, existing, fn)
	}
	if db == nil {
		return errors.New("database handle is nil")
	}

	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	return runNewTx(ctx, sqlTx, fn)
}

// WithConnTx executes fn inside a transaction pinned to conn (e.g., when holding a
// session-scoped MySQL advisory lock via GET_LOCK across both fn and Commit).
// If ctx already carries an active *Tx, fn joins that transaction.
func WithConnTx(ctx context.Context, conn *sql.Conn, fn func(ctx context.Context, tx *Tx) error) error {
	if existing, ok := TxFromContext(ctx); ok {
		return joinExistingTx(ctx, existing, fn)
	}
	if conn == nil {
		return errors.New("database connection is nil")
	}

	sqlTx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	return runNewTx(ctx, sqlTx, fn)
}

func joinExistingTx(ctx context.Context, existing *Tx, fn func(ctx context.Context, tx *Tx) error) error {
	prev := len(existing.afterCommit)
	defer func() {
		if r := recover(); r != nil {
			existing.afterCommit = existing.afterCommit[:prev]
			panic(r)
		}
	}()
	err := fn(ctx, existing)
	if err != nil {
		existing.afterCommit = existing.afterCommit[:prev]
		existing.rollbackOnly = true
	}
	return err
}

func runNewTx(ctx context.Context, sqlTx *sql.Tx, fn func(ctx context.Context, tx *Tx) error) error {
	tx := &Tx{tx: sqlTx}
	txCtx := context.WithValue(ctx, txContextKey{}, tx)

	defer func() {
		if r := recover(); r != nil {
			_ = sqlTx.Rollback()
			tx.afterCommit = nil
			panic(r)
		}
	}()

	if err := fn(txCtx, tx); err != nil {
		_ = sqlTx.Rollback()
		tx.afterCommit = nil
		return err
	}
	if tx.rollbackOnly {
		_ = sqlTx.Rollback()
		tx.afterCommit = nil
		return errors.New("transaction marked rollback-only by nested failure")
	}

	if err := sqlTx.Commit(); err != nil {
		tx.afterCommit = nil
		return fmt.Errorf("commit transaction: %w", err)
	}

	runAfterCommit(tx.afterCommit)
	tx.afterCommit = nil
	return nil
}

// WithTxDecision always begins an independent transaction directly on db and lets fn
// explicitly choose commit vs rollback even while returning a domain error (e.g., OTP
// failed-attempt counter persistence mirroring Spring @Transactional(noRollbackFor = ...)).
// AfterCommit callbacks execute ONLY when commit == true, Commit() == nil, and err == nil.
func WithTxDecision(ctx context.Context, db *sql.DB, fn func(ctx context.Context, tx *Tx) (commit bool, err error)) error {
	if db == nil {
		return errors.New("database handle is nil")
	}

	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	tx := &Tx{tx: sqlTx}
	txCtx := context.WithValue(ctx, txContextKey{}, tx)

	defer func() {
		if r := recover(); r != nil {
			_ = sqlTx.Rollback()
			tx.afterCommit = nil
			panic(r)
		}
	}()

	commit, fnErr := fn(txCtx, tx)
	if !commit || tx.rollbackOnly {
		_ = sqlTx.Rollback()
		tx.afterCommit = nil
		if tx.rollbackOnly && fnErr == nil {
			return errors.New("transaction marked rollback-only")
		}
		if tx.rollbackOnly && commit {
			return fmt.Errorf("%w (rollback-only enforced)", fnErr)
		}
		return fnErr
	}

	if commitErr := sqlTx.Commit(); commitErr != nil {
		tx.afterCommit = nil
		if fnErr != nil {
			return fmt.Errorf("%w (also failed to commit: %v)", fnErr, commitErr)
		}
		return fmt.Errorf("commit transaction: %w", commitErr)
	}

	hooks := tx.afterCommit
	tx.afterCommit = nil
	if fnErr == nil {
		runAfterCommit(hooks)
	}
	return fnErr
}

func runAfterCommit(callbacks []func()) {
	for _, fn := range callbacks {
		if fn == nil {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Error("after-commit callback panicked", "panic", fmt.Sprint(r))
				}
			}()
			fn()
		}()
	}
}
