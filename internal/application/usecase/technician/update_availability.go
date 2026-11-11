package technician

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/application/ports/inbound"
	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type UpdateAvailabilityInput = inbound.UpdateTechnicianAvailabilityInput

type UpdateAvailability struct {
	repository outbound.TechnicianAvailabilityRepository
}

func NewUpdateAvailability(repository outbound.TechnicianAvailabilityRepository) *UpdateAvailability {
	return &UpdateAvailability{repository: repository}
}

func (uc *UpdateAvailability) Execute(ctx context.Context, id string, input UpdateAvailabilityInput) (domain.Technician, error) {
	return uc.repository.UpdateAvailability(ctx, id, input.AcceptingJobs)
}
