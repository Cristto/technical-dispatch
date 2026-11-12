package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type ListTechniciansInput struct {
	StatusFilter        *string
	AcceptingJobsFilter *bool
}

type ListTechnicians struct {
	repository TechnicianRepository
}

func NewListTechnicians(repository TechnicianRepository) *ListTechnicians {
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
