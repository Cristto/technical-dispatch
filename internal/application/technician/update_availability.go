package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type UpdateAvailabilityInput struct {
	AcceptingJobs bool
}

type UpdateAvailability struct {
	repository TechnicianRepository
}

func NewUpdateAvailability(repository TechnicianRepository) *UpdateAvailability {
	return &UpdateAvailability{repository: repository}
}

func (uc *UpdateAvailability) Execute(ctx context.Context, id string, input UpdateAvailabilityInput) (domain.Technician, error) {
	return uc.repository.UpdateAvailability(ctx, id, input.AcceptingJobs)
}
