package recovery

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// DefaultBatchSize is the maximum number of pending jobs read by one recovery scan.
const DefaultBatchSize = 100

// ErrQueueFull signals transient backpressure from the in-memory dispatcher.
// The job remains pending in PostgreSQL and can be picked up by a later scan.
// ErrRecoveryInProgress prevents overlapping scans from one use-case instance.
var (
	ErrQueueFull          = errors.New("job submission queue is full")
	ErrRecoveryInProgress = errors.New("pending job recovery is already in progress")
)

// Cursor identifies the last job accepted by the dispatcher in the rotating scan.
type Cursor struct {
	// CreatedAt and ID match the repository's deterministic ORDER BY tuple.
	CreatedAt time.Time
	ID        string
}

// PendingJobRepository returns one deterministic page of pending jobs.
type PendingJobRepository interface {
	ListPendingJobs(ctx context.Context, after *Cursor, limit int) ([]jobdomain.Job, error)
}

// JobSubmitter schedules a job with the existing runtime dispatcher.
type JobSubmitter interface {
	Submit(ctx context.Context, jobID string) error
}

// Result summarizes one bounded recovery scan.
type Result struct {
	// Retrieved is the number of jobs in the bounded page being processed.
	Retrieved int
	// Submitted counts IDs accepted by the dispatcher during this scan.
	Submitted int
	// QueueFull counts the current and remaining page entries left unsubmitted
	// after the dispatcher reports that it has no available queue capacity.
	QueueFull int
}

// RecoverPendingJobs lists a bounded page and submits its IDs to the dispatcher.
// Its in-memory cursor rotates through the ordered pending set so old jobs that
// remain pending do not permanently hide later jobs. PostgreSQL remains durable.
type RecoverPendingJobs struct {
	repository PendingJobRepository
	submitter  JobSubmitter
	batchSize  int

	// mu protects cursor updates and rejects concurrent executions of Execute.
	mu sync.Mutex
	// cursor rotates through ordered pending rows between scans; it is transient
	// state, so a restart naturally begins recovery from the oldest pending job.
	cursor *Cursor
}

// NewRecoverPendingJobs injects PostgreSQL-backed pending-job lookup, the
// existing dispatcher submission port, and the maximum page size.
func NewRecoverPendingJobs(repository PendingJobRepository, submitter JobSubmitter, batchSize int) (*RecoverPendingJobs, error) {
	if repository == nil {
		return nil, errors.New("pending job repository is required")
	}
	if submitter == nil {
		return nil, errors.New("job submitter is required")
	}
	if batchSize < 1 {
		return nil, errors.New("pending job recovery batch size must be positive")
	}
	return &RecoverPendingJobs{repository: repository, submitter: submitter, batchSize: batchSize}, nil
}

// Execute performs at most one bounded scan. Concurrent calls are rejected so
// duplicate notifications cannot create overlapping submissions.
func (uc *RecoverPendingJobs) Execute(ctx context.Context) (Result, error) {
	if !uc.mu.TryLock() {
		return Result{}, ErrRecoveryInProgress
	}
	defer uc.mu.Unlock()

	// Fetch only one page per invocation. The scheduler controls when another
	// page is attempted, avoiding tight retries of jobs that remain pending.
	jobs, err := uc.repository.ListPendingJobs(ctx, uc.cursor, uc.batchSize)
	if err != nil {
		return Result{}, fmt.Errorf("list pending jobs: %w", err)
	}
	result := Result{Retrieved: len(jobs)}
	if len(jobs) == 0 {
		// Reaching the end starts the next scan cycle from the oldest pending job.
		uc.cursor = nil
		return result, nil
	}
	if len(jobs) > uc.batchSize {
		// Enforce the configured bound even if a repository implementation violates
		// its limit contract.
		jobs = jobs[:uc.batchSize]
		result.Retrieved = len(jobs)
	}

	for i, job := range jobs {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := uc.submitter.Submit(ctx, job.ID); err != nil {
			if errors.Is(err, ErrQueueFull) {
				// Stop at the first full-queue response. The failed and later jobs
				// remain pending and will be revisited on a future scan.
				result.QueueFull = len(jobs) - i
				return result, nil
			}
			return result, fmt.Errorf("submit pending job %s: %w", job.ID, err)
		}
		result.Submitted++
		// Advance only after Submit accepts the ID. On queue saturation, the cursor
		// stays before unsubmitted jobs so the next scan can resume from them.
		uc.cursor = &Cursor{CreatedAt: job.CreatedAt, ID: job.ID}
	}
	return result, nil
}
