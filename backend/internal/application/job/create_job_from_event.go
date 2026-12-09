package job

import (
	"context"
	"errors"
	"strings"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// ProcessedJobRepository creates a job and records its source event atomically.
type ProcessedJobRepository interface {
	CreateFromEvent(ctx context.Context, topic, eventID string, job domain.Job) (domain.Job, error)
}

// CreateJobFromEvent creates an external job once for each topic and event ID.
type CreateJobFromEvent struct {
	repository ProcessedJobRepository
}

// NewCreateJobFromEvent injects the repository that atomically creates jobs and event markers.
func NewCreateJobFromEvent(repository ProcessedJobRepository) *CreateJobFromEvent {
	return &CreateJobFromEvent{repository: repository}
}

// Execute validates the job and persists it idempotently using the source event identity.
func (uc *CreateJobFromEvent) Execute(ctx context.Context, topic, eventID string, input CreateJobInput) (domain.Job, error) {
	if strings.TrimSpace(topic) == "" || strings.TrimSpace(eventID) == "" {
		return domain.Job{}, errors.New("job event topic and event ID are required")
	}
	job, err := pendingJob(input)
	if err != nil {
		return domain.Job{}, err
	}
	return uc.repository.CreateFromEvent(ctx, topic, eventID, job)
}
