package job

import (
	"context"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// CompleteJobInput contains the parameters needed to complete a job.
type CompleteJobInput struct {
	ID string
}

// CompleteJob moves an in-progress job to completed.
type CompleteJob struct {
	repository JobRepository
	notifier   apprecovery.PendingJobNotifier
}

// NewCompleteJob injects the repository and a notifier for retries that may
// become possible after completed assignments release technicians.
func NewCompleteJob(repository JobRepository, notifier apprecovery.PendingJobNotifier) *CompleteJob {
	return &CompleteJob{repository: repository, notifier: notifier}
}

func (uc *CompleteJob) Execute(ctx context.Context, input CompleteJobInput) (domain.Job, error) {
	if input.ID == "" {
		return domain.Job{}, domain.ErrInvalidJobID
	}
	completed, err := uc.repository.Complete(ctx, input.ID)
	if err != nil {
		return domain.Job{}, err
	}
	// Complete returns only after its transaction commits, so recovery can now
	// safely query for work that the released technicians may be able to accept.
	if uc.notifier != nil {
		uc.notifier.NotifyPendingJobs()
	}
	return completed, nil
}
