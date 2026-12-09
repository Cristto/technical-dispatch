package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// CancelJobInput contains the parameters needed to cancel a job.
type CancelJobInput struct {
	ID string
}

// CancelJob cancels an eligible job and returns the updated job.
type CancelJob struct {
	repository JobRepository
}

// NewCancelJob injects the repository contract so the use case stays independent of PostgreSQL.
func NewCancelJob(repository JobRepository) *CancelJob {
	return &CancelJob{repository: repository}
}

func (uc *CancelJob) Execute(ctx context.Context, input CancelJobInput) (domain.Job, error) {
	if input.ID == "" {
		return domain.Job{}, domain.ErrInvalidJobID
	}
	return uc.repository.Cancel(ctx, input.ID)
}
