package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// ListJobsInput contains optional filters for listing jobs.
type ListJobsInput struct {
	StatusFilter *string
}

// ListJobs retrieves jobs with optional status filtering.
type ListJobs struct {
	repository JobRepository
}

// NewListJobs injects the repository contract used to query jobs.
func NewListJobs(repository JobRepository) *ListJobs {
	return &ListJobs{repository: repository}
}

func (uc *ListJobs) Execute(ctx context.Context, input ListJobsInput) ([]domain.Job, error) {
	if input.StatusFilter != nil && *input.StatusFilter != "" {
		if err := domain.ValidateStatus(*input.StatusFilter); err != nil {
			return nil, err
		}
	} else {
		input.StatusFilter = nil
	}
	return uc.repository.List(ctx, input.StatusFilter)
}
