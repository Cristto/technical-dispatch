package technician

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/application/ports/inbound"
	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type ListTechniciansInput = inbound.ListTechniciansInput

type ListTechnicians struct {
	repository outbound.TechnicianListRepository
}

func NewListTechnicians(repository outbound.TechnicianListRepository) *ListTechnicians {
	return &ListTechnicians{repository: repository}
}

func (uc *ListTechnicians) Execute(ctx context.Context, input ListTechniciansInput) ([]domain.Technician, error) {
	if input.StatusFilter != nil && *input.StatusFilter != "" {
		if err := domain.ValidateStatus(*input.StatusFilter); err != nil {
			return nil, err
		}
	} else {
		input.StatusFilter = nil
	}
	return uc.repository.List(ctx, input.StatusFilter, input.AcceptingJobsFilter)
}
