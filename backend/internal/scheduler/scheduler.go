package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"cinema-hub-backend-go/internal/database"

	"github.com/robfig/cron/v3"
)

// Locker abstracts ShedLock acquisition (satisfied by *database.ShedLock).
type Locker interface {
	TryLock(ctx context.Context, name string, lockAtMostFor, lockAtLeastFor time.Duration) (*database.LockHandle, bool, error)
}

// JobSpec defines a distributed scheduled job using either a Spring 6-field
// cron expression (seconds first) or a fixed Interval.
type JobSpec struct {
	Name           string
	CronExpr       string
	Interval       time.Duration
	LockAtMostFor  time.Duration
	LockAtLeastFor time.Duration
	Fn             func(ctx context.Context) error
}

// Scheduler wraps robfig/cron/v3 (WithSeconds) with ShedLock distributed coordination
// and graceful shutdown waiting for in-flight jobs.
type Scheduler struct {
	cron   *cron.Cron
	locker Locker
	log    *slog.Logger

	mu      sync.Mutex
	started bool
	stopped bool
	baseCtx context.Context
	cancel  context.CancelFunc
	jobs    map[string]struct{}
}

// New creates a Scheduler ready for Register calls.
func New(locker Locker, log *slog.Logger) *Scheduler {
	if log == nil {
		log = slog.Default()
	}
	baseCtx, cancel := context.WithCancel(context.Background())
	return &Scheduler{
		cron:    cron.New(cron.WithSeconds()),
		locker:  locker,
		log:     log,
		baseCtx: baseCtx,
		cancel:  cancel,
		jobs:    make(map[string]struct{}),
	}
}

// Register validates spec and adds it to the underlying cron engine.
func (s *Scheduler) Register(spec JobSpec) error {
	if s.locker == nil {
		return errors.New("scheduler locker is nil")
	}
	if spec.Name == "" || len(spec.Name) > 64 {
		return fmt.Errorf("job name must be 1..64 chars, got %d", len(spec.Name))
	}
	if spec.Fn == nil {
		return fmt.Errorf("job %q function is nil", spec.Name)
	}
	hasCron := spec.CronExpr != ""
	hasInterval := spec.Interval > 0
	if hasCron == hasInterval {
		return fmt.Errorf("job %q must specify exactly one of CronExpr or Interval", spec.Name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return errors.New("scheduler is already stopped")
	}
	if _, dup := s.jobs[spec.Name]; dup {
		return fmt.Errorf("duplicate job name %q", spec.Name)
	}

	var running atomic.Bool
	wrapped := s.wrapJob(spec, &running)

	if hasCron {
		if _, err := s.cron.AddFunc(spec.CronExpr, wrapped); err != nil {
			return fmt.Errorf("invalid cron expression for job %q: %w", spec.Name, err)
		}
	} else {
		s.cron.Schedule(cron.Every(spec.Interval), cron.FuncJob(wrapped))
	}

	s.jobs[spec.Name] = struct{}{}
	return nil
}

// Start begins ticking registered jobs. Calling Start twice is a no-op.
func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return
	}
	s.started = true
	s.cron.Start()
}

// Stop cancels the scheduler context, stops launching new ticks, and waits for
// running jobs to finish or ctx to expire.
func (s *Scheduler) Stop(ctx context.Context) error {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return nil
	}
	s.stopped = true
	wasStarted := s.started
	s.mu.Unlock()

	s.cancel()
	if !wasStarted {
		return nil
	}

	stopCtx := s.cron.Stop()
	select {
	case <-stopCtx.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Scheduler) wrapJob(spec JobSpec, running *atomic.Bool) func() {
	return func() {
		if s.baseCtx.Err() != nil {
			return
		}
		if !running.CompareAndSwap(false, true) {
			s.log.Debug("Skipping scheduled job because previous execution is still running", "job", spec.Name)
			return
		}
		defer running.Store(false)

		defer func() {
			if r := recover(); r != nil {
				s.log.Error("Scheduled job panicked", "job", spec.Name, "panic", fmt.Sprint(r))
			}
		}()

		handle, acquired, err := s.locker.TryLock(s.baseCtx, spec.Name, spec.LockAtMostFor, spec.LockAtLeastFor)
		if err != nil {
			s.log.Error("Failed to acquire ShedLock for job", "job", spec.Name, "error", err)
			return
		}
		if !acquired {
			s.log.Debug("Skipping scheduled job; ShedLock held by another instance", "job", spec.Name)
			return
		}

		// Always unlock with a fresh context so shutdown cancellation cannot leave stale lock rows.
		defer func() {
			unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := handle.Unlock(unlockCtx); err != nil {
				s.log.Error("Failed to release ShedLock for job", "job", spec.Name, "error", err)
			}
		}()

		jobCtx := s.baseCtx
		var cancelJob context.CancelFunc
		if spec.LockAtMostFor > 0 {
			jobCtx, cancelJob = context.WithTimeout(s.baseCtx, spec.LockAtMostFor)
		}
		if err := spec.Fn(jobCtx); err != nil {
			s.log.Error("Scheduled job failed", "job", spec.Name, "error", err)
		}
		if cancelJob != nil {
			cancelJob()
		}
	}
}
