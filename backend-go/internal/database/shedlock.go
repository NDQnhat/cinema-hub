package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sync/atomic"
	"time"
)

const (
	// DefaultLockAtMostFor mirrors @EnableSchedulerLock(defaultLockAtMostFor = "10m").
	DefaultLockAtMostFor = 10 * time.Minute

	maxShedLockNameLen  = 64
	maxShedLockOwnerLen = 255

	shedLockInsertSQL = `INSERT IGNORE INTO shedlock (name, lock_until, locked_at, locked_by) VALUES (?, TIMESTAMPADD(MICROSECOND, ?, NOW(3)), NOW(3), ?)`
	shedLockUpdateSQL = `UPDATE shedlock SET lock_until = TIMESTAMPADD(MICROSECOND, ?, NOW(3)), locked_at = NOW(3), locked_by = ? WHERE name = ? AND lock_until <= NOW(3)`
	shedLockUnlockSQL = `UPDATE shedlock SET lock_until = CASE WHEN TIMESTAMPADD(MICROSECOND, ?, locked_at) > NOW(3) THEN TIMESTAMPADD(MICROSECOND, ?, locked_at) ELSE NOW(3) END WHERE name = ? AND locked_by = ?`
)

// ShedLock provides MySQL JDBC-compatible distributed locking against the `shedlock`
// table using MySQL DB time NOW(3) to avoid clock skew across replicas.
type ShedLock struct {
	db                   *sql.DB
	nodeID               string
	defaultLockAtMostFor time.Duration
}

// LockHandle represents an acquired ShedLock lease.
type LockHandle struct {
	name           string
	lockedBy       string
	lockAtLeastFor time.Duration
	sl             *ShedLock
	released       atomic.Bool
}

// Name returns the lock name.
func (h *LockHandle) Name() string {
	return h.name
}

// LockedBy returns the unique owner identifier recorded in shedlock.locked_by.
func (h *LockHandle) LockedBy() string {
	return h.lockedBy
}

// Unlock releases the lock, honoring lockAtLeastFor against MySQL locked_at and NOW(3).
// Calling Unlock more than once is a safe no-op.
func (h *LockHandle) Unlock(ctx context.Context) error {
	if h == nil || h.sl == nil || h.sl.db == nil {
		return nil
	}
	if !h.released.CompareAndSwap(false, true) {
		return nil
	}
	atLeastMicros := clampMicros(h.lockAtLeastFor)
	_, err := h.sl.db.ExecContext(ctx, shedLockUnlockSQL, atLeastMicros, atLeastMicros, h.name, h.lockedBy)
	if err != nil {
		return fmt.Errorf("unlock shedlock %q: %w", h.name, err)
	}
	return nil
}

// NewShedLock constructs a ShedLock instance backed by db.
// If nodeID is empty, "<hostname>:<pid>" is used.
// If defaultLockAtMostFor <= 0, DefaultLockAtMostFor (10m) is used.
func NewShedLock(db *sql.DB, nodeID string, defaultLockAtMostFor time.Duration) *ShedLock {
	if nodeID == "" {
		host, err := os.Hostname()
		if err != nil || host == "" {
			host = "unknown-host"
		}
		nodeID = fmt.Sprintf("%s:%d", host, os.Getpid())
	}
	if defaultLockAtMostFor <= 0 {
		defaultLockAtMostFor = DefaultLockAtMostFor
	}
	return &ShedLock{
		db:                   db,
		nodeID:               nodeID,
		defaultLockAtMostFor: defaultLockAtMostFor,
	}
}

// TryLock attempts to acquire a distributed lock named name using MySQL NOW(3).
// Returns (handle, true, nil) when acquired, (nil, false, nil) when already held
// by another active owner, or (nil, false, err) on validation/DB error.
func (s *ShedLock) TryLock(ctx context.Context, name string, lockAtMostFor, lockAtLeastFor time.Duration) (*LockHandle, bool, error) {
	if s == nil || s.db == nil {
		return nil, false, errors.New("shedlock database is nil")
	}
	if name == "" || len(name) > maxShedLockNameLen {
		return nil, false, fmt.Errorf("shedlock name must be 1..%d chars, got %d", maxShedLockNameLen, len(name))
	}
	if lockAtMostFor <= 0 {
		lockAtMostFor = s.defaultLockAtMostFor
	}
	if lockAtLeastFor < 0 {
		lockAtLeastFor = 0
	}

	atMostMicros := clampMicros(lockAtMostFor)
	lockedBy := truncate(fmt.Sprintf("%s:%s", s.nodeID, shortHex8()), maxShedLockOwnerLen)

	// Step 1: Insert row if it does not yet exist.
	res, err := s.db.ExecContext(ctx, shedLockInsertSQL, name, atMostMicros, lockedBy)
	if err != nil {
		return nil, false, fmt.Errorf("shedlock insert %q: %w", name, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 1 {
		return &LockHandle{
			name:           name,
			lockedBy:       lockedBy,
			lockAtLeastFor: lockAtLeastFor,
			sl:             s,
		}, true, nil
	} else if err != nil {
		return nil, false, fmt.Errorf("shedlock insert rows affected %q: %w", name, err)
	}

	// Step 2: Take over row only if existing lease has expired per DB clock NOW(3).
	res, err = s.db.ExecContext(ctx, shedLockUpdateSQL, atMostMicros, lockedBy, name)
	if err != nil {
		return nil, false, fmt.Errorf("shedlock update %q: %w", name, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, false, fmt.Errorf("shedlock update rows affected %q: %w", name, err)
	}
	if affected == 1 {
		return &LockHandle{
			name:           name,
			lockedBy:       lockedBy,
			lockAtLeastFor: lockAtLeastFor,
			sl:             s,
		}, true, nil
	}

	return nil, false, nil
}

func clampMicros(d time.Duration) int64 {
	if d <= 0 {
		return 0
	}
	return d.Microseconds()
}

func shortHex8() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%08x", time.Now().UnixNano()&0xffffffff)
	}
	return hex.EncodeToString(b[:])
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
