package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

const jobCreatedEventType = "job.created"

type jobCreatedEventHeader struct {
	EventType string `json:"eventType"`
}

type jobCreatedEvent struct {
	EventID    string `json:"eventId"`
	EventType  string `json:"eventType"`
	OccurredAt string `json:"occurredAt"`
	Data       struct {
		Latitude            *float64 `json:"latitude"`
		Longitude           *float64 `json:"longitude"`
		RequiredTechnicians *int     `json:"requiredTechnicians"`
	} `json:"data"`
}

type jobEventSubmitter func(context.Context, string) (bool, error)

// JobCreatedHandler validates external job events, persists them idempotently,
// and submits the resulting job to the existing dispatcher.
type JobCreatedHandler struct {
	create    *appjob.CreateJobFromEvent
	submitter jobEventSubmitter
	jobTopic  string
}

// NewJobCreatedHandler injects the application use case and assignment dispatcher.
func NewJobCreatedHandler(create *appjob.CreateJobFromEvent, submitter jobEventSubmitter, jobTopic string) *JobCreatedHandler {
	return &JobCreatedHandler{create: create, submitter: submitter, jobTopic: jobTopic}
}

// Handle validates and processes one job.created event.
func (h *JobCreatedHandler) Handle(ctx context.Context, payload []byte) error {
	var header jobCreatedEventHeader
	if err := json.Unmarshal(payload, &header); err != nil {
		return fmt.Errorf("%w: decode JSON envelope: %v", ErrInvalidEvent, err)
	}
	if strings.TrimSpace(header.EventType) == "" {
		return fmt.Errorf("%w: eventType is required", ErrInvalidEvent)
	}
	if header.EventType != jobCreatedEventType {
		return fmt.Errorf("%w: %q", ErrIgnoredEvent, header.EventType)
	}

	var event jobCreatedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("%w: decode job.created event: %v", ErrInvalidEvent, err)
	}
	eventID := strings.TrimSpace(event.EventID)
	if eventID == "" || len(eventID) > 255 {
		return fmt.Errorf("%w: eventId must contain 1 to 255 characters", ErrInvalidEvent)
	}
	if _, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(event.OccurredAt)); err != nil {
		return fmt.Errorf("%w: occurredAt must be RFC3339: %v", ErrInvalidEvent, err)
	}
	if event.Data.Latitude == nil || event.Data.Longitude == nil || event.Data.RequiredTechnicians == nil {
		return fmt.Errorf("%w: data.latitude, data.longitude, and data.requiredTechnicians are required", ErrInvalidEvent)
	}

	job, err := h.create.Execute(ctx, h.jobTopic, eventID, appjob.CreateJobInput{
		Latitude:            *event.Data.Latitude,
		Longitude:           *event.Data.Longitude,
		RequiredTechnicians: *event.Data.RequiredTechnicians,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidJob) {
			return fmt.Errorf("%w: invalid job data: %v", ErrInvalidEvent, err)
		}
		return fmt.Errorf("create external job: %w", err)
	}
	submitted, err := h.submitter(ctx, job.ID)
	if err != nil {
		return fmt.Errorf("submit external job %s to dispatcher: %w", job.ID, err)
	}
	if !submitted {
		slog.Warn("job persisted but dispatcher queue is full; pending-job recovery will retry", "job_id", job.ID)
	}
	return nil
}

// JobCreatedConsumer consumes job.created events with the same ordered retry
// and synchronous offset commit behavior as the technician event consumer.
type JobCreatedConsumer struct {
	reader  MessageReader
	handler *JobCreatedHandler
	logger  *slog.Logger
}

// NewJobCreatedConsumer injects its kafka-go reader, handler, and logger.
func NewJobCreatedConsumer(reader MessageReader, handler *JobCreatedHandler, logger *slog.Logger) *JobCreatedConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &JobCreatedConsumer{reader: reader, handler: handler, logger: logger}
}

// Run reads, processes, and commits job events until the context is cancelled.
func (c *JobCreatedConsumer) Run(ctx context.Context) error {
	return runConsumer(ctx, c.reader, c.handler.Handle, "job.created", c.logger)
}

// Close closes the underlying kafka-go reader.
func (c *JobCreatedConsumer) Close() error {
	return c.reader.Close()
}
