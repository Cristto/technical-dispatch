package job

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type cancelJobRepositoryStub struct {
	job    domain.Job
	err    error
	called bool
}

func (s *cancelJobRepositoryStub) Create(_ context.Context, _ domain.Job) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*cancelJobRepositoryStub) Get(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*cancelJobRepositoryStub) List(_ context.Context, _ *string) ([]domain.Job, error) {
	return nil, nil
}

func (s *cancelJobRepositoryStub) Cancel(_ context.Context, id string) (domain.Job, error) {
	s.called = true
	s.job.ID = id
	return s.job, s.err
}

func (*cancelJobRepositoryStub) Start(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*cancelJobRepositoryStub) Complete(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func TestCancelJobExecuteReturnsCanceledJob(t *testing.T) {
	repository := &cancelJobRepositoryStub{
		job: domain.Job{ID: "job-1", Status: domain.StatusCancelled},
	}
	useCase := NewCancelJob(repository)

	got, err := useCase.Execute(context.Background(), CancelJobInput{ID: "job-1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Cancel() was not called")
	}
	if got.Status != domain.StatusCancelled {
		t.Errorf("status = %q, want %q", got.Status, domain.StatusCancelled)
	}
}

func TestCancelJobExecuteRejectsEmptyID(t *testing.T) {
	repository := &cancelJobRepositoryStub{}
	useCase := NewCancelJob(repository)

	_, err := useCase.Execute(context.Background(), CancelJobInput{ID: ""})
	if !errors.Is(err, domain.ErrInvalidJobID) {
		t.Fatalf("Execute() error = %v, want invalid job ID", err)
	}
	if repository.called {
		t.Fatal("repository.Cancel() called for empty ID")
	}
}
