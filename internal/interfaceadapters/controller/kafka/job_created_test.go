package kafka

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
	kafkago "github.com/segmentio/kafka-go"
)

type processedJobRepositoryStub struct {
	job     domain.Job
	topic   string
	eventID string
	err     error
	calls   int
}

func (s *processedJobRepositoryStub) CreateFromEvent(_ context.Context, topic, eventID string, job domain.Job) (domain.Job, error) {
	s.calls++
	s.topic = topic
	s.eventID = eventID
	s.job = job
	if s.err != nil {
		return domain.Job{}, s.err
	}
	job.ID = "job-123"
	return job, nil
}

func TestJobCreatedHandlerCreatesAndSubmitsJob(t *testing.T) {
	repository := &processedJobRepositoryStub{}
	var submittedID string
	handler := NewJobCreatedHandler(
		appjob.NewCreateJobFromEvent(repository),
		func(_ context.Context, jobID string) (bool, error) {
			submittedID = jobID
			return true, nil
		},
		"job.events",
	)

	if err := handler.Handle(context.Background(), validJobCreatedEvent("evt-123")); err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if repository.calls != 1 || repository.topic != "job.events" || repository.eventID != "evt-123" {
		t.Fatalf("CreateFromEvent() = calls %d, topic %q, eventID %q", repository.calls, repository.topic, repository.eventID)
	}
	if repository.job.Latitude != 40.4 || repository.job.Longitude != -3.7 || repository.job.RequiredTechnicians != 2 || repository.job.Status != domain.StatusPending {
		t.Errorf("created job input = %+v", repository.job)
	}
	if submittedID != "job-123" {
		t.Errorf("submitted job ID = %q, want job-123", submittedID)
	}
}

func TestJobCreatedHandlerRejectsInvalidEvents(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
	}{
		{name: "malformed JSON", payload: []byte(`{"eventType":`)},
		{name: "missing event ID", payload: validJobCreatedEvent("")},
		{name: "missing timestamp", payload: []byte(`{"eventId":"evt-1","eventType":"job.created","data":{"latitude":40,"longitude":-3,"requiredTechnicians":1}}`)},
		{name: "missing job field", payload: []byte(`{"eventId":"evt-1","eventType":"job.created","occurredAt":"2026-11-20T18:30:00Z","data":{"latitude":40,"longitude":-3}}`)},
		{name: "invalid job coordinates", payload: []byte(`{"eventId":"evt-1","eventType":"job.created","occurredAt":"2026-11-20T18:30:00Z","data":{"latitude":91,"longitude":-3,"requiredTechnicians":1}}`)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &processedJobRepositoryStub{}
			submitted := false
			handler := NewJobCreatedHandler(appjob.NewCreateJobFromEvent(repository), func(context.Context, string) (bool, error) {
				submitted = true
				return true, nil
			}, "job.events")
			if err := handler.Handle(context.Background(), test.payload); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("Handle() error = %v, want ErrInvalidEvent", err)
			}
			if repository.calls != 0 || submitted {
				t.Fatalf("invalid event side effects: repository calls %d, submitted %v", repository.calls, submitted)
			}
		})
	}
}

func TestJobCreatedConsumerCommitsWhenDispatcherQueueIsFull(t *testing.T) {
	repository := &processedJobRepositoryStub{}
	reader := newConsumerReaderStub(kafkago.Message{
		Topic: "job.events", Partition: 0, Offset: 31, Value: validJobCreatedEvent("evt-full-queue"),
	})
	handler := NewJobCreatedHandler(appjob.NewCreateJobFromEvent(repository), func(context.Context, string) (bool, error) {
		return false, nil
	}, "job.events")
	consumer := NewJobCreatedConsumer(reader, handler, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- consumer.Run(ctx) }()

	if got := awaitOffset(t, reader.committed); got != 31 {
		cancel()
		t.Fatalf("committed offset = %d, want 31", got)
	}
	if repository.calls != 1 {
		cancel()
		t.Fatalf("CreateFromEvent() calls = %d, want 1", repository.calls)
	}
	cancel()
	if err := awaitConsumerExit(t, done); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func validJobCreatedEvent(eventID string) []byte {
	return []byte(fmt.Sprintf(`{"eventId":%q,"eventType":"job.created","occurredAt":"%s","data":{"latitude":40.4,"longitude":-3.7,"requiredTechnicians":2}}`, eventID, time.Now().UTC().Format(time.RFC3339Nano)))
}
