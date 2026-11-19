// Package recovery schedules bounded pending-job scans at startup, periodically,
// and after coalesced technician availability notifications.
package recovery

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
)

// DefaultInterval is the periodic fallback cadence when no notification arrives.
const DefaultInterval = 30 * time.Second

// ErrAlreadyStarted is returned when a scheduler cannot be restarted after
// startup or shutdown; each scheduler instance owns one goroutine lifecycle.
var ErrAlreadyStarted = errors.New("recovery scheduler already started or stopped")

// PendingJobRecoverer is the application use case invoked for each scheduler scan.
type PendingJobRecoverer interface {
	Execute(context.Context) (apprecovery.Result, error)
}

// Config controls periodic scans. Startup and availability notifications still
// trigger scans independently of the ticker interval.
type Config struct {
	// Interval controls ticker-triggered scans; startup and notifications can
	// trigger scans independently of this duration.
	Interval time.Duration
}

// Scheduler serializes startup, periodic, and notification-triggered scans in
// one goroutine. It owns no jobs; PostgreSQL remains the durable work source.
type Scheduler struct {
	recoverer PendingJobRecoverer
	config    Config
	logger    *slog.Logger

	mu      sync.Mutex
	started bool
	stopped bool
	// A one-slot signal channel coalesces bursts and carries no job data.
	notifications chan struct{}
	cancel        context.CancelFunc
	// done closes after the single scheduler goroutine exits.
	done chan struct{}
}

var _ apptechnician.AvailabilityNotifier = (*Scheduler)(nil)

// NewScheduler validates the recoverer and ticker interval without starting work.
func NewScheduler(recoverer PendingJobRecoverer, config Config, logger *slog.Logger) (*Scheduler, error) {
	if recoverer == nil {
		return nil, errors.New("pending job recoverer is required")
	}
	if config.Interval <= 0 {
		return nil, errors.New("recovery interval must be positive")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{
		recoverer:     recoverer,
		config:        config,
		logger:        logger,
		notifications: make(chan struct{}, 1),
	}, nil
}

// Start launches one scheduler goroutine. Its first scan runs immediately;
// later scans are triggered by the ticker or a coalesced notification.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return ErrAlreadyStarted
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.started = true
	s.cancel = cancel
	s.done = make(chan struct{})
	go s.run(runCtx)
	s.logger.Info("pending job recovery scheduler started", "interval", s.config.Interval)
	return nil
}

// NotifyAvailabilityChange requests a scan. A one-slot channel coalesces a
// burst of availability changes while a scan is queued or already running.
func (s *Scheduler) NotifyAvailabilityChange() {
	s.mu.Lock()
	active := s.started && !s.stopped
	s.mu.Unlock()
	if !active {
		return
	}
	select {
	case s.notifications <- struct{}{}:
	default:
	}
}

// Shutdown cancels the scheduler and waits for its scan loop to exit.
func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if !s.started {
		s.stopped = true
		s.mu.Unlock()
		return nil
	}
	// Mark stopped before cancelling so later availability callbacks are ignored.
	s.stopped = true
	s.cancel()
	done := s.done
	s.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Scheduler) run(ctx context.Context) {
	defer close(s.done)
	ticker := time.NewTicker(s.config.Interval)
	defer ticker.Stop()

	// Do startup recovery before waiting for the first tick or notification.
	if ctx.Err() == nil {
		s.scan(ctx)
	}
	// The loop waits synchronously for one trigger at a time; scan itself completes
	// before the next trigger is handled, preventing overlapping recovery work.
	for {
		select {
		case <-ctx.Done():
			s.logger.Info("pending job recovery scheduler stopped")
			return
		case <-ticker.C:
			s.scan(ctx)
		case <-s.notifications:
			s.scan(ctx)
		}
	}
}

func (s *Scheduler) scan(ctx context.Context) {
	if err := ctx.Err(); err != nil {
		return
	}
	// Empty scans stay at Debug level; non-empty results and failures are logged
	// with counts below so periodic idle operation does not flood normal logs.
	s.logger.Debug("pending job recovery scan started")
	result, err := s.recoverer.Execute(ctx)
	if err != nil {
		if errors.Is(err, apprecovery.ErrRecoveryInProgress) {
			s.logger.Debug("pending job recovery scan skipped", "error", err)
			return
		}
		if ctx.Err() != nil {
			return
		}
		s.logger.Error("pending job recovery scan failed", "error", err)
		return
	}
	if result.Retrieved == 0 {
		s.logger.Debug("pending job recovery scan completed; no pending jobs")
		return
	}
	if result.QueueFull > 0 {
		s.logger.Warn("dispatcher queue full; pending jobs left for a later scan", "not_submitted", result.QueueFull)
	}
	s.logger.Info("pending job recovery scan completed",
		"retrieved", result.Retrieved,
		"submitted", result.Submitted,
		"queue_full", result.QueueFull,
	)
}
