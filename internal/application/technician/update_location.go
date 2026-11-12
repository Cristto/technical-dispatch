package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type UpdateLocationInput struct {
	Latitude  float64
	Longitude float64
}

type UpdateLocation struct {
	repository TechnicianRepository
}

func NewUpdateLocation(repository TechnicianRepository) *UpdateLocation {
	return &UpdateLocation{repository: repository}
}

func (uc *UpdateLocation) Execute(ctx context.Context, id string, input UpdateLocationInput) (domain.Technician, error) {
	if err := domain.ValidateCoordinates(input.Latitude, input.Longitude); err != nil {
		return domain.Technician{}, err
	}
	return uc.repository.UpdateLocation(ctx, id, input.Latitude, input.Longitude)
}
