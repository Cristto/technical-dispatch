package technician

import (
	"context"
	"testing"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type availabilityRepositoryStub struct {
	acceptingJobs bool
	updated       technician.Technician
	err           error
	called        bool
}

func (s *availabilityRepositoryStub) UpdateAvailability(_ context.Context, _ string, acceptingJobs bool) (technician.Technician, error) {
	s.called = true
	s.acceptingJobs = acceptingJobs
	s.updated.AcceptingJobs = acceptingJobs
	return s.updated, s.err
}

func (*availabilityRepositoryStub) Register(context.Context, technician.Technician) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*availabilityRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*availabilityRepositoryStub) MarkUnavailable(context.Context, string) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*availabilityRepositoryStub) List(context.Context, *string, *bool) ([]technician.Technician, error) {
	return nil, nil
}

func TestUpdateAvailabilityExecutePassesPreferenceAndPreservesBusyStatus(t *testing.T) {
	repository := &availabilityRepositoryStub{updated: technician.Technician{ID: "tech-1", Status: "BUSY"}}
	// This test checks preference persistence without wiring the recovery notifier.
	useCase := NewUpdateAvailability(repository, nil)

	got, err := useCase.Execute(context.Background(), "tech-1", UpdateAvailabilityInput{AcceptingJobs: false})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || repository.acceptingJobs {
		t.Fatalf("repository call = (called %t, accepting %t), want (true, false)", repository.called, repository.acceptingJobs)
	}
	if got.Status != "BUSY" || got.AcceptingJobs {
		t.Errorf("result = (status %q, accepting %t), want (BUSY, false)", got.Status, got.AcceptingJobs)
	}
}

func TestUpdateAvailabilityExecuteCanResumeAcceptance(t *testing.T) {
	repository := &availabilityRepositoryStub{updated: technician.Technician{ID: "tech-1", Status: technician.StatusAvailable}}
	notifier := &availabilityNotificationStub{}
	// This path returns an eligible technician and therefore must signal UC03.3.
	useCase := NewUpdateAvailability(repository, notifier)

	_, err := useCase.Execute(context.Background(), "tech-1", UpdateAvailabilityInput{AcceptingJobs: true})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || !repository.acceptingJobs {
		t.Fatalf("repository call = (called %t, accepting %t), want (true, true)", repository.called, repository.acceptingJobs)
	}
	if notifier.calls != 1 {
		t.Errorf("availability notifications = %d, want 1", notifier.calls)
	}
}
