package technician

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// TechnicianRepository stores and retrieves technician entities.
type TechnicianRepository interface {
	Register(ctx context.Context, technician technician.Technician) (technician.Technician, error)
	UpdateLocation(ctx context.Context, id string, latitude, longitude float64) (technician.Technician, error)
	UpdateAvailability(ctx context.Context, id string, acceptingJobs bool) (technician.Technician, error)
	List(ctx context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error)
}
