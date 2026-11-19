package dispatcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Cristto/technical-dispatch/internal/application/assignment"
	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// assignerFunc adapts a function to the Assigner contract so each test can
// control assignment timing, results, and observed calls without PostgreSQL.
type assignerFunc func(context.Context, assignment.AssignTechniciansInput) (jobdomain.Job, error)

func (f assignerFunc) Execute(ctx context.Context, input assignment.AssignTechniciansInput) (jobdomain.Job, error) {
	return f(ctx, input)
}

// testDispatcher starts a dispatcher and registers a bounded-time shutdown as
// cleanup, including when the test exits early after an assertion failure.
func testDispatcher(t *testing.T, assigner Assigner, workers, queueSize int) *Dispatcher {
	t.Helper()
	d, err := New(assigner, Config{Workers: workers, QueueSize: queueSize}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := d.Shutdown(ctx); err != nil {
			t.Errorf("Shutdown() error = %v", err)
		}
	})
	return d
}

// This test blocks assignments at a barrier so it can observe all three workers
// active together. It then releases them and checks that the same pool processes
// all eight jobs, including work that remained queued while workers were busy.
func TestDispatcherProcessesJobsConcurrentlyAndReusesWorkers(t *testing.T) {
	const count = 8
	var mu sync.Mutex
	active, maximum, calls := 0, 0, 0
	// Each assignment signals when it starts; release keeps active calls in flight
	// long enough to measure the pool's maximum concurrency deterministically.
	started := make(chan struct{}, count)
	release := make(chan struct{})
	d := testDispatcher(t, assignerFunc(func(_ context.Context, input assignment.AssignTechniciansInput) (jobdomain.Job, error) {
		mu.Lock()
		active++
		calls++
		if active > maximum {
			maximum = active
		}
		mu.Unlock()
		started <- struct{}{}
		<-release
		mu.Lock()
		active--
		mu.Unlock()
		return jobdomain.Job{ID: input.JobID}, nil
	}), 3, count)

	for i := 0; i < count; i++ {
		if err := d.Submit(context.Background(), fmt.Sprintf("job-%d", i)); err != nil {
			t.Fatalf("Submit() error = %v", err)
		}
	}
	for i := 0; i < 3; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("workers did not start concurrently")
		}
	}
	mu.Lock()
	if maximum != 3 {
		t.Fatalf("maximum active = %d, want 3", maximum)
	}
	mu.Unlock()
	// Releasing the assignments lets workers reuse themselves for queued IDs.
	close(release)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != count {
		t.Errorf("assignment calls = %d, want %d", calls, count)
	}
}

// With one worker blocked in an assignment and a queue capacity of one, the
// second job must wait in the queue and the third submission must be rejected.
func TestDispatcherQueueIsBounded(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	d := testDispatcher(t, assignerFunc(func(context.Context, assignment.AssignTechniciansInput) (jobdomain.Job, error) {
		select {
		case <-entered:
		default:
			close(entered)
		}
		<-release
		return jobdomain.Job{}, nil
	}), 1, 1)
	if err := d.Submit(context.Background(), "active"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("worker did not receive job")
	}
	if err := d.Submit(context.Background(), "queued"); err != nil {
		t.Fatal(err)
	}
	if err := d.Submit(context.Background(), "overflow"); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("Submit() error = %v, want ErrQueueFull", err)
	}
	close(release)
}

// A technical failure for one job must be reported without stopping the worker;
// the next queued job should still reach the assigner.
func TestDispatcherContinuesAfterAssignmentFailure(t *testing.T) {
	var mu sync.Mutex
	var got []string
	d := testDispatcher(t, assignerFunc(func(_ context.Context, input assignment.AssignTechniciansInput) (jobdomain.Job, error) {
		mu.Lock()
		got = append(got, input.JobID)
		mu.Unlock()
		if input.JobID == "bad" {
			return jobdomain.Job{}, errors.New("database unavailable")
		}
		return jobdomain.Job{ID: input.JobID}, nil
	}), 1, 2)
	_ = d.Submit(context.Background(), "bad")
	_ = d.Submit(context.Background(), "good")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "bad" || got[1] != "good" {
		t.Fatalf("processed jobs = %v, want [bad good]", got)
	}
}

// The active assignment observes context cancellation. Shutdown then completes,
// rejects later submissions, and remains safe when called a second time.
func TestDispatcherCancellationAndShutdown(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	d, err := New(assignerFunc(func(ctx context.Context, _ assignment.AssignTechniciansInput) (jobdomain.Job, error) {
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
		}
		return jobdomain.Job{}, nil
	}), Config{Workers: 1, QueueSize: 2}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	if err := d.Start(workerCtx); err != nil {
		t.Fatal(err)
	}
	if err := d.Submit(context.Background(), "job"); err != nil {
		t.Fatal(err)
	}
	<-started
	cancelWorkers()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}
	close(release)
	if err := d.Submit(context.Background(), "later"); !errors.Is(err, ErrStopped) {
		t.Fatalf("Submit() after shutdown error = %v, want ErrStopped", err)
	}
	if err := d.Shutdown(ctx); err != nil {
		t.Fatalf("repeated Shutdown() error = %v", err)
	}
}

// Duplicate IDs are forwarded as separate attempts; this layer does not
// deduplicate them. UC03.1's PostgreSQL transaction makes repeated attempts
// safe. This test verifies both submissions and repeated shutdown are safe.
func TestDispatcherDuplicateSubmissionIsSafe(t *testing.T) {
	var mu sync.Mutex
	count := 0
	d := testDispatcher(t, assignerFunc(func(_ context.Context, input assignment.AssignTechniciansInput) (jobdomain.Job, error) {
		if input.JobID != "same" {
			t.Errorf("job ID = %q, want same", input.JobID)
		}
		mu.Lock()
		count++
		mu.Unlock()
		return jobdomain.Job{ID: input.JobID, Status: jobdomain.StatusAssigned}, nil
	}), 2, 2)
	for i := 0; i < 2; i++ {
		if err := d.Submit(context.Background(), "same"); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := d.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("calls for duplicate submissions = %d, want 2 idempotent use-case calls", count)
	}
}
