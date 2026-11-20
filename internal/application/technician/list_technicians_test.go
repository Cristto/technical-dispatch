package technician

import (
	"context"
	"testing"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type listRepositoryStub struct {
	statusFilter        *string
	acceptingJobsFilter *bool
	technicians         []technician.Technician
	called              bool
}

func (s *listRepositoryStub) List(_ context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error) {
	s.called = true
	s.statusFilter = statusFilter
	s.acceptingJobsFilter = acceptingJobsFilter
	return s.technicians, nil
}

func (*listRepositoryStub) Register(context.Context, technician.Technician) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*listRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*listRepositoryStub) UpdateAvailability(context.Context, string, bool) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*listRepositoryStub) MarkUnavailable(context.Context, string) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func TestListTechniciansExecutePassesOptionalFilters(t *testing.T) {
	status := technician.StatusBusy
	acceptingJobs := false
	repository := &listRepositoryStub{technicians: []technician.Technician{{ID: "tech-1"}}}
	useCase := NewListTechnicians(repository)

	got, err := useCase.Execute(context.Background(), ListTechniciansInput{
		StatusFilter: &status, AcceptingJobsFilter: &acceptingJobs,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || repository.statusFilter == nil || *repository.statusFilter != status {
		t.Fatalf("status filter passed to repository = %v, want %q", repository.statusFilter, status)
	}
	if repository.acceptingJobsFilter == nil || *repository.acceptingJobsFilter {
		t.Fatalf("accepting filter passed to repository = %v, want false", repository.acceptingJobsFilter)
	}
	if len(got) != 1 || got[0].ID != "tech-1" {
		t.Fatalf("technicians = %v, want one technician with ID tech-1", got)
	}
}

func TestListTechniciansExecuteTreatsEmptyStatusAsNoFilter(t *testing.T) {
	emptyStatus := ""
	repository := &listRepositoryStub{}
	useCase := NewListTechnicians(repository)

	_, err := useCase.Execute(context.Background(), ListTechniciansInput{StatusFilter: &emptyStatus})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || repository.statusFilter != nil {
		t.Fatalf("status filter passed to repository = %v, want nil", repository.statusFilter)
	}
}

func TestListTechniciansExecuteRejectsInvalidStatus(t *testing.T) {
	status := "BROKEN"
	repository := &listRepositoryStub{}
	useCase := NewListTechnicians(repository)

	_, err := useCase.Execute(context.Background(), ListTechniciansInput{StatusFilter: &status})
	if err == nil {
		t.Fatal("Execute() error = nil, want invalid status error")
	}
	if repository.called {
		t.Fatal("repository.List() called for invalid status")
	}
}
