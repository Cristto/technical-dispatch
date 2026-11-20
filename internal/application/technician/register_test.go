package technician

import (
	"context"
	"errors"
	"testing"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type technicianRepositoryStub struct {
	registered technician.Technician
	err        error
	called     bool
}

func (s *technicianRepositoryStub) Register(_ context.Context, tech technician.Technician) (technician.Technician, error) {
	s.called = true
	if s.err != nil {
		return technician.Technician{}, s.err
	}
	tech.ID = "new-id"
	s.registered = tech
	return tech, nil
}

// All interface methods are defined here because an implementation must provide every method.
// By defining all four methods with a *technicianRepositoryStub receiver,
// Go recognizes this type as satisfying the interface as long as the signatures match exactly.
func (*technicianRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*technicianRepositoryStub) UpdateAvailability(context.Context, string, bool) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*technicianRepositoryStub) MarkUnavailable(context.Context, string) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*technicianRepositoryStub) List(context.Context, *string, *bool) ([]technician.Technician, error) {
	return nil, nil
}

func TestRegisterTechnicianExecuteSetsInitialAvailability(t *testing.T) {
	repository := &technicianRepositoryStub{}
	// This test isolates registration behavior; notifier behavior is covered in
	// availability_notifier_test.go.
	useCase := NewRegisterTechnician(repository, nil)

	got, err := useCase.Execute(context.Background(), RegisterTechnicianInput{
		Name: "  Ada Lovelace  ", Latitude: 51.5, Longitude: -0.1,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Register() was not called")
	}
	if repository.registered.Name != "Ada Lovelace" {
		t.Errorf("registered name = %q, want trimmed name", repository.registered.Name)
	}
	if repository.registered.Status != technician.StatusAvailable || !repository.registered.AcceptingJobs {
		t.Errorf("initial availability = (%q, %t), want (AVAILABLE, true)", repository.registered.Status, repository.registered.AcceptingJobs)
	}
	if got.ID != "new-id" {
		t.Errorf("ID = %q, want new-id", got.ID)
	}
}

func TestRegisterTechnicianExecuteRejectsInvalidInput(t *testing.T) {
	repository := &technicianRepositoryStub{}
	useCase := NewRegisterTechnician(repository, nil)

	_, err := useCase.Execute(context.Background(), RegisterTechnicianInput{Name: "Ada", Latitude: 91})
	if !errors.Is(err, technician.ErrInvalidTechnician) {
		t.Fatalf("Execute() error = %v, want invalid technician", err)
	}
	if repository.called {
		t.Fatal("repository.Register() called for invalid input")
	}
}
