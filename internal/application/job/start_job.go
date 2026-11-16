package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// StartJobInput contains the parameters needed to start a job.
type StartJobInput struct {
	ID string
}

// StartJob moves an assigned job to in-progress.
type StartJob struct {
	repository JobRepository
}

// NewStartJob injects the repository contract so the use case stays independent of PostgreSQL.
func NewStartJob(repository JobRepository) *StartJob {
	return &StartJob{repository: repository}
}

func (uc *StartJob) Execute(ctx context.Context, input StartJobInput) (domain.Job, error) {
	if input.ID == "" {
		return domain.Job{}, domain.ErrInvalidJobID
	}
	return uc.repository.Start(ctx, input.ID)
}
