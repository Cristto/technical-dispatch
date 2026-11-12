package technician

import (
	"context"
	"strings"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type RegisterTechnicianInput struct {
	Name      string
	Latitude  float64
	Longitude float64
}

type RegisterTechnician struct {
	repository TechnicianRepository
}

func NewRegisterTechnician(repository TechnicianRepository) *RegisterTechnician {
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
