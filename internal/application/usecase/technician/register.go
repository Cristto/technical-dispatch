package technician

import (
	"context"
	"strings"

	"github.com/Cristto/technical-dispatch/internal/application/ports/inbound"
	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type RegisterTechnicianInput = inbound.RegisterTechnicianInput

type RegisterTechnician struct {
	repository outbound.TechnicianRepository
}

func NewRegisterTechnician(repository outbound.TechnicianRepository) *RegisterTechnician {
	return &RegisterTechnician{repository: repository}
}

func (uc *RegisterTechnician) Execute(ctx context.Context, input RegisterTechnicianInput) (domain.Technician, error) {
	tech := domain.Technician{
		Name:          strings.TrimSpace(input.Name),
		Latitude:      input.Latitude,
		Longitude:     input.Longitude,
		Status:        domain.StatusAvailable,
		AcceptingJobs: true,
	}
	if err := tech.Validate(); err != nil {
		return domain.Technician{}, err
	}
	return uc.repository.Register(ctx, tech)
}
