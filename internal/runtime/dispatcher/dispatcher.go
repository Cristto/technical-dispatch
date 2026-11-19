// Package dispatcher provides an in-process, bounded queue for pending job IDs.
// Its workers call the application assignment use case; PostgreSQL remains the
// durable source of truth, so submitting an ID does not guarantee its execution.
package dispatcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Cristto/technical-dispatch/internal/application/assignment"
	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// Submission errors let callers distinguish dispatcher lifecycle and
// backpressure conditions from errors returned by the assignment use case.
var (
	ErrNotStarted = errors.New("dispatcher is not started")
	ErrStopped    = errors.New("dispatcher is shutting down")
	// Keep this sentinel identical to the application recovery port so UC03.3 can
	// recognize bounded-queue backpressure without importing this runtime package.
	ErrQueueFull = apprecovery.ErrQueueFull
)

// Assigner is the application behavior each worker invokes for one job.
// The interface also allows dispatcher tests to provide an in-memory double.
type Assigner interface {
	Execute(context.Context, assignment.AssignTechniciansInput) (jobdomain.Job, error)
}

// Config controls the maximum number of concurrent assignments and the number
// of job IDs that may wait in the queue while all workers are busy.
type Config struct {
	Workers   int
	QueueSize int
}

// Dispatcher owns the queue and worker lifecycle. The mutex serializes Submit
// with shutdown so no caller can send to the jobs channel while it is closed.
type Dispatcher struct {
	assigner Assigner
	config   Config
	logger   *slog.Logger

	mu      sync.Mutex
	started bool
	stopped bool
	jobs    chan string
	runCtx  context.Context
	cancel  context.CancelFunc
	workers sync.WaitGroup
	done    chan struct{}
}

var _ apprecovery.JobSubmitter = (*Dispatcher)(nil)

// New validates dependencies and configuration but does not start goroutines.
// Call Start after construction to begin consuming submitted jobs.
func New(assigner Assigner, config Config, logger *slog.Logger) (*Dispatcher, error) {
	if assigner == nil {
		return nil, errors.New("dispatcher assigner is required")
	}
	if config.Workers < 1 || config.QueueSize < 1 {
		return nil, errors.New("dispatcher workers and queue size must be positive")
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Dispatcher{assigner: assigner, config: config, logger: logger}, nil
}

// Start creates the bounded queue and launches the configured workers exactly
// once. Cancelling ctx stops active workers and closes the queue to new work.
func (d *Dispatcher) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.started || d.stopped {
		return ErrStopped
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	d.started = true
	d.runCtx, d.cancel = context.WithCancel(ctx)
	d.jobs = make(chan string, d.config.QueueSize)
	d.done = make(chan struct{})
	d.workers.Add(d.config.Workers)
	for i := 0; i < d.config.Workers; i++ {
		go d.worker(d.runCtx)
	}
	// Closing done lets Shutdown wait for all workers without starting a separate
	// waiter each time Shutdown is called.
	go func() {
		d.workers.Wait()
		close(d.done)
	}()
	// A cancelled run context closes the queue under the same mutex used by
	// Submit. If Shutdown closes it first, this goroutine exits after done closes.
	go func() {
		select {
		case <-d.runCtx.Done():
			d.mu.Lock()
			if !d.stopped {
				d.stopped = true
				close(d.jobs)
			}
			d.mu.Unlock()
		case <-d.done:
		}
	}()
	return nil
}

// Submit adds a job ID without waiting for queue capacity. It returns
// ErrQueueFull immediately when the bounded queue has no free slot.
func (d *Dispatcher) Submit(ctx context.Context, jobID string) error {
	if jobID == "" {
		return jobdomain.ErrInvalidJobID
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.started {
		return ErrNotStarted
	}
	if d.stopped {
		return ErrStopped
	}
	if err := d.runCtx.Err(); err != nil {
		d.stopped = true
		close(d.jobs)
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// A non-blocking send applies backpressure to the caller instead of allowing
	// HTTP request goroutines to accumulate while the queue is full.
	select {
	case d.jobs <- jobID:
		return nil
	default:
		return ErrQueueFull
	}
}

// Shutdown rejects future submissions, closes the queue, and waits for workers
// to finish queued and active work. If ctx expires, it cancels active work and
// returns the context error; the use case must honor its context to stop promptly.
func (d *Dispatcher) Shutdown(ctx context.Context) error {
	d.mu.Lock()
	if !d.started {
		d.stopped = true
		d.mu.Unlock()
		return nil
	}
	if !d.stopped {
		d.stopped = true
		close(d.jobs)
	}
	done := d.done
	d.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		d.cancel()
		return ctx.Err()
	}
}

// worker consumes job IDs until the queue closes or the run context is
// cancelled. Assignment errors are logged and do not terminate the worker.
func (d *Dispatcher) worker(ctx context.Context) {
	defer d.workers.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case jobID, ok := <-d.jobs:
			if !ok {
				return
			}
			// UC03.1 owns the actual reservation transaction and duplicate-job
			// behavior; this worker only forwards the ID and reports failures.
			if _, err := d.assigner.Execute(ctx, assignment.AssignTechniciansInput{JobID: jobID}); err != nil {
				if errors.Is(err, jobdomain.ErrJobNotFound) || errors.Is(err, jobdomain.ErrInvalidJobID) {
					d.logger.Warn("job dispatch rejected", "job_id", jobID, "error", err)
				} else {
					d.logger.Error("job assignment failed", "job_id", jobID, "error", fmt.Errorf("assign job: %w", err))
				}
			}
		}
	}
}
