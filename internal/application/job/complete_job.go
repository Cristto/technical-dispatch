package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// CompleteJobInput contains the parameters needed to complete a job.
type CompleteJobInput struct {
	ID string
}

// CompleteJob moves an in-progress job to completed.
type CompleteJob struct {
	repository JobRepository
}

// NewCompleteJob injects the repository contract so the use case stays independent of PostgreSQL.
func NewCompleteJob(repository JobRepository) *CompleteJob {
	return &CompleteJob{repository: repository}
}

func (uc *CompleteJob) Execute(ctx context.Context, input CompleteJobInput) (domain.Job, error) {
	if input.ID == "" {
		return domain.Job{}, domain.ErrInvalidJobID
	}
	return uc.repository.Complete(ctx, input.ID)
}
