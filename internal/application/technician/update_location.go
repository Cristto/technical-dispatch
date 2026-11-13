package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// UpdateLocationInput contains the replacement coordinates for a technician.
type UpdateLocationInput struct {
	Latitude  float64
	Longitude float64
}

type UpdateLocation struct {
	repository TechnicianRepository
}

// NewUpdateLocation injects the repository contract without coupling the use case to a storage implementation.
func NewUpdateLocation(repository TechnicianRepository) *UpdateLocation {
	return &UpdateLocation{repository: repository}
}

func (uc *UpdateLocation) Execute(ctx context.Context, id string, input UpdateLocationInput) (domain.Technician, error) {
	// Reject invalid coordinates before the persistence layer is called.
	if err := domain.ValidateCoordinates(input.Latitude, input.Longitude); err != nil {
		return domain.Technician{}, err
	}
	return uc.repository.UpdateLocation(ctx, id, input.Latitude, input.Longitude)
}
