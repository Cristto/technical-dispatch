package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// UpdateAvailabilityInput states whether the technician accepts new jobs.
type UpdateAvailabilityInput struct {
	AcceptingJobs bool
}

type UpdateAvailability struct {
	repository TechnicianRepository
}

// NewUpdateAvailability injects the repository contract used to persist the availability change.
func NewUpdateAvailability(repository TechnicianRepository) *UpdateAvailability {
	return &UpdateAvailability{repository: repository}
}

func (uc *UpdateAvailability) Execute(ctx context.Context, id string, input UpdateAvailabilityInput) (domain.Technician, error) {
	// The repository applies the status transition atomically with the availability change.
	return uc.repository.UpdateAvailability(ctx, id, input.AcceptingJobs)
}
