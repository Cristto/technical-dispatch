package technician

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/application/ports/inbound"
	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type UpdateLocationInput = inbound.UpdateTechnicianLocationInput

type UpdateLocation struct {
	repository outbound.TechnicianLocationRepository
}

func NewUpdateLocation(repository outbound.TechnicianLocationRepository) *UpdateLocation {
	return &UpdateLocation{repository: repository}
}

func (uc *UpdateLocation) Execute(ctx context.Context, id string, input UpdateLocationInput) (domain.Technician, error) {
	if err := domain.ValidateCoordinates(input.Latitude, input.Longitude); err != nil {
		return domain.Technician{}, err
	}
	return uc.repository.UpdateLocation(ctx, id, input.Latitude, input.Longitude)
}
