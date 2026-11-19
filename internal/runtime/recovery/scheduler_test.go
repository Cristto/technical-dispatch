package recovery

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
)

// recovererStub counts scans and can hold one scan open to test serialization
// and notification coalescing without depending on sleeps or a database.
type recovererStub struct {
	calls      chan struct{}
	entered    chan struct{}
	release    <-chan struct{}
	blockFirst bool
	count      atomic.Int32
	active     atomic.Int32
	maximum    atomic.Int32
}

func (s *recovererStub) Execute(ctx context.Context) (apprecovery.Result, error) {
	call := s.count.Add(1)
	active := s.active.Add(1)
	for {
		maximum := s.maximum.Load()
		if active <= maximum || s.maximum.CompareAndSwap(maximum, active) {
			break
		}
	}
	s.calls <- struct{}{}
	if s.blockFirst && call == 1 {
		close(s.entered)
		select {
		case <-s.release:
		case <-ctx.Done():
			s.active.Add(-1)
			return apprecovery.Result{}, ctx.Err()
		}
	}
	s.active.Add(-1)
	return apprecovery.Result{Retrieved: 1, Submitted: 1}, nil
}

// newTestScheduler injects a quiet logger and guarantees bounded cleanup.
func newTestScheduler(t *testing.T, recoverer PendingJobRecoverer, interval time.Duration) *Scheduler {
	t.Helper()
	scheduler, err := NewScheduler(recoverer, Config{Interval: interval}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := scheduler.Shutdown(ctx); err != nil {
			t.Errorf("Shutdown() error = %v", err)
		}
	})
	return scheduler
}

// waitForScan synchronizes on observed work and uses a timeout only as a failure
// bound, rather than sleeping for an assumed scheduler duration.
func waitForScan(t *testing.T, scans <-chan struct{}) {
	t.Helper()
	select {
	case <-scans:
	case <-time.After(time.Second):
		t.Fatal("recovery scan did not run")
	}
}

// Start must invoke recovery without waiting for the configured ticker interval.
func TestSchedulerRunsStartupRecoveryImmediately(t *testing.T) {
	recoverer := &recovererStub{calls: make(chan struct{}, 4)}
	scheduler := newTestScheduler(t, recoverer, time.Hour)
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	waitForScan(t, recoverer.calls)
	if got := recoverer.count.Load(); got != 1 {
		t.Fatalf("scan count = %d, want startup scan only", got)
	}
}

// After the immediate startup scan, a ticker event must cause another scan.
func TestSchedulerRunsPeriodicRecovery(t *testing.T) {
	recoverer := &recovererStub{calls: make(chan struct{}, 4)}
	scheduler := newTestScheduler(t, recoverer, 10*time.Millisecond)
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	waitForScan(t, recoverer.calls) // Initial scan.
	waitForScan(t, recoverer.calls) // Ticker-triggered scan.
	if got := recoverer.count.Load(); got < 2 {
		t.Fatalf("scan count = %d, want at least 2", got)
	}
}

// A notification triggers a scan even though the periodic interval is far away.
func TestSchedulerAvailabilityNotificationTriggersRecovery(t *testing.T) {
	recoverer := &recovererStub{calls: make(chan struct{}, 4)}
	scheduler := newTestScheduler(t, recoverer, time.Hour)
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	waitForScan(t, recoverer.calls)
	scheduler.NotifyAvailabilityChange()
	waitForScan(t, recoverer.calls)
	if got := recoverer.count.Load(); got != 2 {
		t.Fatalf("scan count = %d, want startup and notification scans", got)
	}
}

// A burst received during an active scan is coalesced into one later scan, and
// the active counter verifies the scheduler never runs scans concurrently.
func TestSchedulerCoalescesNotificationsAndNeverOverlapsScans(t *testing.T) {
	release := make(chan struct{})
	recoverer := &recovererStub{
		calls:      make(chan struct{}, 8),
		entered:    make(chan struct{}),
		release:    release,
		blockFirst: true,
	}
	scheduler := newTestScheduler(t, recoverer, time.Hour)
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	waitForScan(t, recoverer.calls)
	<-recoverer.entered
	for i := 0; i < 20; i++ {
		scheduler.NotifyAvailabilityChange()
	}
	close(release)
	waitForScan(t, recoverer.calls)
	if got := recoverer.count.Load(); got != 2 {
		t.Fatalf("scan count = %d, want one initial and one coalesced scan", got)
	}
	if got := recoverer.maximum.Load(); got != 1 {
		t.Fatalf("maximum concurrent scans = %d, want 1", got)
	}
}

// Cancelling the parent context stops the ticker loop and makes later startup
// attempts fail instead of leaking a second scheduler goroutine.
func TestSchedulerCancellationStopsCleanly(t *testing.T) {
	recoverer := &recovererStub{calls: make(chan struct{}, 2)}
	scheduler := newTestScheduler(t, recoverer, time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	if err := scheduler.Start(ctx); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	waitForScan(t, recoverer.calls)
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), time.Second)
	defer shutdownCancel()
	if err := scheduler.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	if err := scheduler.Start(context.Background()); err != ErrAlreadyStarted {
		t.Fatalf("Start() after shutdown error = %v, want ErrAlreadyStarted", err)
	}
}
