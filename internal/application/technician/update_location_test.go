package technician

import (
	"context"
	"testing"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type locationRepositoryStub struct {
	updated technician.Technician
	err     error
	called  bool
}

func (s *locationRepositoryStub) UpdateLocation(_ context.Context, _ string, latitude, longitude float64) (technician.Technician, error) {
	s.called = true
	s.updated.Latitude = latitude
	s.updated.Longitude = longitude
	return s.updated, s.err
}

func (*locationRepositoryStub) Register(context.Context, technician.Technician) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*locationRepositoryStub) UpdateAvailability(context.Context, string, bool) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*locationRepositoryStub) MarkUnavailable(context.Context, string) (technician.Technician, error) {
	return technician.Technician{}, nil
}

func (*locationRepositoryStub) List(context.Context, *string, *bool) ([]technician.Technician, error) {
	return nil, nil
}

func TestUpdateLocationExecutePersistsValidCoordinates(t *testing.T) {
	repository := &locationRepositoryStub{updated: technician.Technician{ID: "tech-1"}}
	useCase := NewUpdateLocation(repository)

	got, err := useCase.Execute(context.Background(), "tech-1", UpdateLocationInput{Latitude: 40.4, Longitude: -3.7})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.UpdateLocation() was not called")
	}
	if got.Latitude != 40.4 || got.Longitude != -3.7 {
		t.Errorf("coordinates = (%v, %v), want (40.4, -3.7)", got.Latitude, got.Longitude)
	}
}

func TestUpdateLocationExecuteRejectsInvalidCoordinates(t *testing.T) {
	repository := &locationRepositoryStub{}
	useCase := NewUpdateLocation(repository)

	_, err := useCase.Execute(context.Background(), "tech-1", UpdateLocationInput{Latitude: 91, Longitude: 0})
	if err == nil {
		t.Fatal("Execute() error = nil, want validation error")
	}
	if repository.called {
		t.Fatal("repository.UpdateLocation() called for invalid coordinates")
	}
}
