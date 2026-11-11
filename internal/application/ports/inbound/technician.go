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
