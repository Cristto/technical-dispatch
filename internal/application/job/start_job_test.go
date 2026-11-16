package job

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type startJobRepositoryStub struct {
	job    domain.Job
	err    error
	called bool
}

func (s *startJobRepositoryStub) Create(_ context.Context, _ domain.Job) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*startJobRepositoryStub) Get(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*startJobRepositoryStub) List(_ context.Context, _ *string) ([]domain.Job, error) {
	return nil, nil
}

func (*startJobRepositoryStub) Cancel(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (s *startJobRepositoryStub) Start(_ context.Context, id string) (domain.Job, error) {
	s.called = true
	s.job.ID = id
	return s.job, s.err
}

func (*startJobRepositoryStub) Complete(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func TestStartJobExecuteReturnsStartedJob(t *testing.T) {
	repository := &startJobRepositoryStub{
		job: domain.Job{ID: "job-1", Status: domain.StatusInProgress},
	}
	useCase := NewStartJob(repository)

	got, err := useCase.Execute(context.Background(), StartJobInput{ID: "job-1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Start() was not called")
	}
	if got.Status != domain.StatusInProgress {
		t.Errorf("status = %q, want %q", got.Status, domain.StatusInProgress)
	}
}

func TestStartJobExecuteRejectsEmptyID(t *testing.T) {
	repository := &startJobRepositoryStub{}
	useCase := NewStartJob(repository)

	_, err := useCase.Execute(context.Background(), StartJobInput{ID: ""})
	if !errors.Is(err, domain.ErrInvalidJobID) {
		t.Fatalf("Execute() error = %v, want invalid job ID", err)
	}
	if repository.called {
		t.Fatal("repository.Start() called for empty ID")
	}
}
