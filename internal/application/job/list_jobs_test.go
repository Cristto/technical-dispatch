package job

import (
	"context"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type listJobsRepositoryStub struct {
	statusFilter *string
	jobs         []domain.Job
	called       bool
}

func (s *listJobsRepositoryStub) Create(_ context.Context, _ domain.Job) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*listJobsRepositoryStub) Get(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (s *listJobsRepositoryStub) List(_ context.Context, statusFilter *string) ([]domain.Job, error) {
	s.called = true
	s.statusFilter = statusFilter
	return s.jobs, nil
}

func (*listJobsRepositoryStub) Cancel(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*listJobsRepositoryStub) Start(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*listJobsRepositoryStub) Complete(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func TestListJobsExecutePassesOptionalFilter(t *testing.T) {
	status := domain.StatusPending
	repository := &listJobsRepositoryStub{
		jobs: []domain.Job{{ID: "job-1"}},
	}
	useCase := NewListJobs(repository)

	got, err := useCase.Execute(context.Background(), ListJobsInput{StatusFilter: &status})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.List() was not called")
	}
	if repository.statusFilter == nil || *repository.statusFilter != status {
		t.Fatalf("status filter passed to repository = %v, want %q", repository.statusFilter, status)
	}
	if len(got) != 1 || got[0].ID != "job-1" {
		t.Fatalf("jobs = %v, want one job with ID job-1", got)
	}
}

func TestListJobsExecuteTreatsEmptyStatusAsNoFilter(t *testing.T) {
	emptyStatus := ""
	repository := &listJobsRepositoryStub{}
	useCase := NewListJobs(repository)

	_, err := useCase.Execute(context.Background(), ListJobsInput{StatusFilter: &emptyStatus})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || repository.statusFilter != nil {
		t.Fatalf("status filter passed to repository = %v, want nil", repository.statusFilter)
	}
}

func TestListJobsExecuteRejectsInvalidStatus(t *testing.T) {
	status := "BROKEN"
	repository := &listJobsRepositoryStub{}
	useCase := NewListJobs(repository)

	_, err := useCase.Execute(context.Background(), ListJobsInput{StatusFilter: &status})
	if err == nil {
		t.Fatal("Execute() error = nil, want invalid status error")
	}
	if repository.called {
		t.Fatal("repository.List() called for invalid status")
	}
}
