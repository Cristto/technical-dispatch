package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// ListTechniciansInput contains optional filters; nil means that a filter was not supplied.
type ListTechniciansInput struct {
	StatusFilter        *string
	AcceptingJobsFilter *bool
}

type ListTechnicians struct {
	repository TechnicianRepository
}

// NewListTechnicians injects the repository contract used to query technicians.
func NewListTechnicians(repository TechnicianRepository) *ListTechnicians {
	return &ListTechnicians{repository: repository}
}

func (uc *ListTechnicians) Execute(ctx context.Context, input ListTechniciansInput) ([]domain.Technician, error) {
	if input.StatusFilter != nil && *input.StatusFilter != "" {
		// Validate only supplied, non-empty filters; an empty status means no filter.
		if err := domain.ValidateStatus(*input.StatusFilter); err != nil {
			return nil, err
		}
	} else {
		// A nil filter lets the repository return technicians with any status.
		input.StatusFilter = nil
	}
	return uc.repository.List(ctx, input.StatusFilter, input.AcceptingJobsFilter)
}
