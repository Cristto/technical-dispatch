package inbound

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type RegisterTechnicianInput struct {
	Name      string
	Latitude  float64
	Longitude float64
}

type RegisterTechnician interface {
	Execute(ctx context.Context, input RegisterTechnicianInput) (technician.Technician, error)
}

type UpdateTechnicianLocationInput struct {
	Latitude  float64
	Longitude float64
}

type UpdateTechnicianLocation interface {
	Execute(ctx context.Context, id string, input UpdateTechnicianLocationInput) (technician.Technician, error)
}

type UpdateTechnicianAvailabilityInput struct {
	AcceptingJobs bool
}

type UpdateTechnicianAvailability interface {
	Execute(ctx context.Context, id string, input UpdateTechnicianAvailabilityInput) (technician.Technician, error)
}

type ListTechniciansInput struct {
	StatusFilter        *string
	AcceptingJobsFilter *bool
}

type ListTechnicians interface {
	Execute(ctx context.Context, input ListTechniciansInput) ([]technician.Technician, error)
}
