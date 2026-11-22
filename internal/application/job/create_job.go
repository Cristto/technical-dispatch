package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// CreateJobInput contains the data needed to create a job.
type CreateJobInput struct {
	Latitude            float64
	Longitude           float64
	RequiredTechnicians int
}

// CreateJob applies the creation rules before persisting a job.
type CreateJob struct {
	repository JobRepository
}

// NewCreateJob injects the repository contract so the use case stays independent of PostgreSQL.
func NewCreateJob(repository JobRepository) *CreateJob {
	return &CreateJob{repository: repository}
}

func (uc *CreateJob) Execute(ctx context.Context, input CreateJobInput) (domain.Job, error) {
	job, err := pendingJob(input)
	if err != nil {
		return domain.Job{}, err
	}
	return uc.repository.Create(ctx, job)
}

func pendingJob(input CreateJobInput) (domain.Job, error) {
	job := domain.Job{
		Latitude:            input.Latitude,
		Longitude:           input.Longitude,
		RequiredTechnicians: input.RequiredTechnicians,
		Status:              domain.StatusPending,
	}
	// Validate the complete domain entity before making the repository call.
	if err := job.Validate(); err != nil {
		return domain.Job{}, err
	}
	return job, nil
}
