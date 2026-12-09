package technician

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// TechnicianRepository is the application-owned storage contract for technician operations.
// Infrastructure packages implement it, allowing use cases to depend on behavior rather than a database.
type TechnicianRepository interface {
	Register(ctx context.Context, technician technician.Technician) (technician.Technician, error)
	UpdateLocation(ctx context.Context, id string, latitude, longitude float64) (technician.Technician, error)
	UpdateAvailability(ctx context.Context, id string, acceptingJobs bool) (technician.Technician, error)
	MarkUnavailable(ctx context.Context, id string) (technician.Technician, error)
	List(ctx context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error)
}
