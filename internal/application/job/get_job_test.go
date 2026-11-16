package job

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type getJobRepositoryStub struct {
	job     domain.Job
	err     error
	called  bool
}

func (s *getJobRepositoryStub) Create(_ context.Context, _ domain.Job) (domain.Job, error) {
	return domain.Job{}, nil
}

func (s *getJobRepositoryStub) Get(_ context.Context, id string) (domain.Job, error) {
	s.called = true
	s.job.ID = id
	return s.job, s.err
}

func (*getJobRepositoryStub) List(_ context.Context, _ *string) ([]domain.Job, error) {
	return nil, nil
}

func (*getJobRepositoryStub) Cancel(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*getJobRepositoryStub) Start(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*getJobRepositoryStub) Complete(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func TestGetJobExecuteReturnsJob(t *testing.T) {
	repository := &getJobRepositoryStub{
		job: domain.Job{ID: "tech-1", Status: domain.StatusPending},
	}
	useCase := NewGetJob(repository)

	got, err := useCase.Execute(context.Background(), GetJobInput{ID: "job-1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Get() was not called")
	}
	if got.ID != "job-1" {
		t.Errorf("ID = %q, want job-1", got.ID)
	}
}

func TestGetJobExecuteRejectsEmptyID(t *testing.T) {
	repository := &getJobRepositoryStub{}
	useCase := NewGetJob(repository)

	_, err := useCase.Execute(context.Background(), GetJobInput{ID: ""})
	if !errors.Is(err, domain.ErrInvalidJobID) {
		t.Fatalf("Execute() error = %v, want invalid job ID", err)
	}
	if repository.called {
		t.Fatal("repository.Get() called for empty ID")
	}
}
