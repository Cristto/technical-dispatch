package recovery

import (
	"context"
	"errors"
	"testing"
	"time"

	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// pendingJobRepositoryStub exposes the cursor and limit passed by the use case,
// and can block a scan to exercise its concurrent-execution guard.
type pendingJobRepositoryStub struct {
	jobs      []jobdomain.Job
	err       error
	limit     int
	cursor    *Cursor
	listCalls int
	entered   chan struct{}
	release   chan struct{}
}

func (s *pendingJobRepositoryStub) ListPendingJobs(_ context.Context, after *Cursor, limit int) ([]jobdomain.Job, error) {
	s.listCalls++
	s.limit = limit
	s.cursor = after
	if s.entered != nil {
		close(s.entered)
		<-s.release
	}
	return s.jobs, s.err
}

// jobSubmitterStub records accepted IDs and can simulate queue saturation or a
// non-retryable dispatcher error without starting worker goroutines.
type jobSubmitterStub struct {
	ids    []string
	fullAt string
	err    error
}

func (s *jobSubmitterStub) Submit(_ context.Context, id string) error {
	if id == s.fullAt {
		return ErrQueueFull
	}
	if s.err != nil {
		return s.err
	}
	s.ids = append(s.ids, id)
	return nil
}

func pendingJob(id string, createdAt time.Time) jobdomain.Job {
	return jobdomain.Job{ID: id, Status: jobdomain.StatusPending, CreatedAt: createdAt}
}

// A repository page is submitted through the port and the use case never asks
// for more than its configured limit, even if a faulty double returns extra rows.
func TestRecoverPendingJobsSubmitsPendingIDsAndUsesBoundedBatch(t *testing.T) {
	repository := &pendingJobRepositoryStub{jobs: []jobdomain.Job{
		pendingJob("job-1", time.Unix(1, 0)),
		pendingJob("job-2", time.Unix(2, 0)),
		pendingJob("job-3", time.Unix(3, 0)),
	}}
	submitter := &jobSubmitterStub{}
	useCase, err := NewRecoverPendingJobs(repository, submitter, 2)
	if err != nil {
		t.Fatal(err)
	}

	result, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if repository.limit != 2 {
		t.Errorf("repository limit = %d, want 2", repository.limit)
	}
	if result.Retrieved != 2 || result.Submitted != 2 {
		t.Errorf("result = %+v, want 2 retrieved and submitted", result)
	}
	if len(submitter.ids) != 2 || submitter.ids[0] != "job-1" || submitter.ids[1] != "job-2" {
		t.Errorf("submitted IDs = %v, want [job-1 job-2]", submitter.ids)
	}
}

// An empty database result is a successful no-op and does not call the dispatcher.
func TestRecoverPendingJobsWithNoJobsSubmitsNothing(t *testing.T) {
	repository := &pendingJobRepositoryStub{}
	submitter := &jobSubmitterStub{}
	useCase, _ := NewRecoverPendingJobs(repository, submitter, 100)

	result, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Retrieved != 0 || result.Submitted != 0 || len(submitter.ids) != 0 {
		t.Errorf("result = %+v, submitted IDs = %v, want empty scan", result, submitter.ids)
	}
}

// Database lookup errors propagate to the scheduler so they can be logged and
// retried on a later periodic or availability-triggered scan.
func TestRecoverPendingJobsReturnsRepositoryFailure(t *testing.T) {
	wantErr := errors.New("database unavailable")
	repository := &pendingJobRepositoryStub{err: wantErr}
	useCase, _ := NewRecoverPendingJobs(repository, &jobSubmitterStub{}, 10)

	if _, err := useCase.Execute(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want wrapped repository error", err)
	}
}

// Errors other than queue-full are surfaced; they do not advance the cursor past
// the job that failed to submit.
func TestRecoverPendingJobsReturnsDispatcherFailure(t *testing.T) {
	wantErr := errors.New("dispatcher stopped")
	repository := &pendingJobRepositoryStub{jobs: []jobdomain.Job{pendingJob("job-1", time.Unix(1, 0))}}
	submitter := &jobSubmitterStub{err: wantErr}
	useCase, _ := NewRecoverPendingJobs(repository, submitter, 10)

	if _, err := useCase.Execute(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want wrapped dispatcher error", err)
	}
}

// A full queue ends the current page immediately. The next scan starts after the
// last ID accepted by the dispatcher, leaving rejected IDs recoverable in storage.
func TestRecoverPendingJobsStopsAtFullQueueAndResumesAfterLastAcceptedJob(t *testing.T) {
	repository := &pendingJobRepositoryStub{jobs: []jobdomain.Job{
		pendingJob("job-1", time.Unix(1, 0)),
		pendingJob("job-2", time.Unix(2, 0)),
		pendingJob("job-3", time.Unix(3, 0)),
	}}
	submitter := &jobSubmitterStub{fullAt: "job-2"}
	useCase, _ := NewRecoverPendingJobs(repository, submitter, 10)

	result, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Submitted != 1 || result.QueueFull != 2 {
		t.Fatalf("result = %+v, want one submitted and two deferred", result)
	}
	if useCase.cursor == nil || useCase.cursor.ID != "job-1" {
		t.Fatalf("cursor = %+v, want last accepted job-1", useCase.cursor)
	}

	// The next query resumes after the last accepted ID so queue saturation does
	// not cause the scanner to lose track of the still-pending IDs.
	repository.jobs = []jobdomain.Job{pendingJob("job-2", time.Unix(2, 0)), pendingJob("job-3", time.Unix(3, 0))}
	submitter.fullAt = ""
	if _, err := useCase.Execute(context.Background()); err != nil {
		t.Fatalf("second Execute() error = %v", err)
	}
	if repository.cursor == nil || repository.cursor.ID != "job-1" {
		t.Fatalf("query cursor = %+v, want job-1", repository.cursor)
	}
	if len(submitter.ids) != 3 || submitter.ids[1] != "job-2" || submitter.ids[2] != "job-3" {
		t.Fatalf("submitted IDs = %v, want [job-1 job-2 job-3]", submitter.ids)
	}
}

// The first lookup is held open while a second call is attempted, proving the
// same use-case instance cannot run overlapping database scans.
func TestRecoverPendingJobsSerializesConcurrentScans(t *testing.T) {
	repository := &pendingJobRepositoryStub{
		jobs:    []jobdomain.Job{pendingJob("job-1", time.Unix(1, 0))},
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	useCase, _ := NewRecoverPendingJobs(repository, &jobSubmitterStub{}, 10)
	firstDone := make(chan error, 1)
	go func() {
		_, err := useCase.Execute(context.Background())
		firstDone <- err
	}()
	<-repository.entered
	if _, err := useCase.Execute(context.Background()); !errors.Is(err, ErrRecoveryInProgress) {
		t.Fatalf("concurrent Execute() error = %v, want ErrRecoveryInProgress", err)
	}
	close(repository.release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first Execute() error = %v", err)
	}
}

// A cancelled scan context prevents any pending ID from being submitted.
func TestRecoverPendingJobsHonorsCancellation(t *testing.T) {
	repository := &pendingJobRepositoryStub{jobs: []jobdomain.Job{pendingJob("job-1", time.Unix(1, 0))}}
	submitter := &jobSubmitterStub{}
	useCase, _ := NewRecoverPendingJobs(repository, submitter, 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := useCase.Execute(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute() error = %v, want context canceled", err)
	}
	if len(submitter.ids) != 0 {
		t.Errorf("submitted IDs = %v, want none after cancellation", submitter.ids)
	}
}
