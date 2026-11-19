package assignment

import (
	"context"

	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// AssignTechniciansInput identifies the pending job to staff.
type AssignTechniciansInput struct {
	JobID string
}

// AssignTechnicians reserves the required technicians atomically for a pending job.
type AssignTechnicians struct {
	repository AssignmentRepository
}

// NewAssignTechnicians injects the transactional assignment repository.
func NewAssignTechnicians(repository AssignmentRepository) *AssignTechnicians {
	return &AssignTechnicians{repository: repository}
}

// Execute assigns technicians when the job is pending and enough candidates can be locked.
// If there are not enough candidates, it returns the unchanged pending job.
func (uc *AssignTechnicians) Execute(ctx context.Context, input AssignTechniciansInput) (jobdomain.Job, error) {
	if input.JobID == "" {
		return jobdomain.Job{}, jobdomain.ErrInvalidJobID
	}
	return uc.repository.AssignTechnicians(ctx, input.JobID)
}
