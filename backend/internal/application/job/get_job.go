package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// GetJobInput contains the parameters needed to retrieve a single job.
type GetJobInput struct {
	ID string
}

// GetJob retrieves a job by its ID.
type GetJob struct {
	repository JobRepository
}

// NewGetJob injects the repository contract so the use case stays independent of PostgreSQL.
func NewGetJob(repository JobRepository) *GetJob {
	return &GetJob{repository: repository}
}

func (uc *GetJob) Execute(ctx context.Context, input GetJobInput) (domain.Job, error) {
	if input.ID == "" {
		return domain.Job{}, domain.ErrInvalidJobID
	}
	return uc.repository.Get(ctx, input.ID)
}
