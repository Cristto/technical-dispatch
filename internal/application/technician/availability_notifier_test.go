package technician

import (
	"context"
	"errors"
	"testing"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// availabilityNotificationStub records calls and can assert what was persisted
// before the use case emitted its notification.
type availabilityNotificationStub struct {
	calls    int
	onNotify func()
}

func (s *availabilityNotificationStub) NotifyAvailabilityChange() {
	s.calls++
	if s.onNotify != nil {
		s.onNotify()
	}
}

// Registration only requests a recovery scan after the repository returns the
// persisted technician, which represents successful database completion.
func TestRegisterTechnicianNotifiesAfterSuccessfulPersistence(t *testing.T) {
	repository := &technicianRepositoryStub{}
	notifier := &availabilityNotificationStub{onNotify: func() {
		if repository.registered.ID != "new-id" {
			t.Error("availability was notified before registration returned its persisted technician")
		}
	}}
	useCase := NewRegisterTechnician(repository, notifier)

	if _, err := useCase.Execute(context.Background(), RegisterTechnicianInput{
		Name: "Ada Lovelace", Latitude: 51.5, Longitude: -0.1,
	}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if notifier.calls != 1 {
		t.Errorf("availability notifications = %d, want 1", notifier.calls)
	}
}

// Failed persistence cannot create a misleading availability notification.
func TestRegisterTechnicianDoesNotNotifyWhenPersistenceFails(t *testing.T) {
	repository := &technicianRepositoryStub{err: errors.New("database unavailable")}
	notifier := &availabilityNotificationStub{}
	useCase := NewRegisterTechnician(repository, notifier)

	_, err := useCase.Execute(context.Background(), RegisterTechnicianInput{
		Name: "Ada Lovelace", Latitude: 51.5, Longitude: -0.1,
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want persistence failure")
	}
	if notifier.calls != 0 {
		t.Errorf("availability notifications = %d, want 0", notifier.calls)
	}
}

// Only an AVAILABLE technician who accepts jobs can unblock pending assignments;
// BUSY and non-accepting results do not trigger a scan.
func TestUpdateAvailabilityNotifiesOnlyWhenTechnicianIsEligible(t *testing.T) {
	tests := []struct {
		name          string
		acceptingJobs bool
		status        string
		wantCalls     int
	}{
		{name: "available and accepting", acceptingJobs: true, status: technician.StatusAvailable, wantCalls: 1},
		{name: "busy and accepting", acceptingJobs: true, status: technician.StatusBusy},
		{name: "stops accepting", acceptingJobs: false, status: technician.StatusUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &availabilityRepositoryStub{updated: technician.Technician{Status: tt.status}}
			notifier := &availabilityNotificationStub{}
			useCase := NewUpdateAvailability(repository, notifier)
			if _, err := useCase.Execute(context.Background(), "tech-1", UpdateAvailabilityInput{AcceptingJobs: tt.acceptingJobs}); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if notifier.calls != tt.wantCalls {
				t.Errorf("availability notifications = %d, want %d", notifier.calls, tt.wantCalls)
			}
		})
	}
}
