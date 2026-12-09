package job

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type completeJobRepositoryStub struct {
	job    domain.Job
	err    error
	called bool
}

func (s *completeJobRepositoryStub) Create(_ context.Context, _ domain.Job) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*completeJobRepositoryStub) Get(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*completeJobRepositoryStub) List(_ context.Context, _ *string) ([]domain.Job, error) {
	return nil, nil
}

func (*completeJobRepositoryStub) Cancel(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*completeJobRepositoryStub) Start(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (s *completeJobRepositoryStub) Complete(_ context.Context, id string) (domain.Job, error) {
	s.called = true
	s.job.ID = id
	return s.job, s.err
}

func TestCompleteJobExecuteReturnsCompletedJob(t *testing.T) {
	repository := &completeJobRepositoryStub{
		job: domain.Job{ID: "job-1", Status: domain.StatusCompleted},
	}
	useCase := NewCompleteJob(repository, nil)

	got, err := useCase.Execute(context.Background(), CompleteJobInput{ID: "job-1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Complete() was not called")
	}
	if got.Status != domain.StatusCompleted {
		t.Errorf("status = %q, want %q", got.Status, domain.StatusCompleted)
	}
}

func TestCompleteJobExecuteRejectsEmptyID(t *testing.T) {
	repository := &completeJobRepositoryStub{}
	useCase := NewCompleteJob(repository, nil)

	_, err := useCase.Execute(context.Background(), CompleteJobInput{ID: ""})
	if !errors.Is(err, domain.ErrInvalidJobID) {
		t.Fatalf("Execute() error = %v, want invalid job ID", err)
	}
	if repository.called {
		t.Fatal("repository.Complete() called for empty ID")
	}
}
