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
