package outbound

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type TechnicianRepository interface {
	Register(ctx context.Context, tech technician.Technician) (technician.Technician, error)
}

type TechnicianLocationRepository interface {
	UpdateLocation(ctx context.Context, id string, latitude, longitude float64) (technician.Technician, error)
}

type TechnicianAvailabilityRepository interface {
	UpdateAvailability(ctx context.Context, id string, acceptingJobs bool) (technician.Technician, error)
}

type TechnicianListRepository interface {
	List(ctx context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error)
}
