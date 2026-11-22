package kafka

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
	kafkago "github.com/segmentio/kafka-go"
)

const validTechnicianID = "550e8400-e29b-41d4-a716-446655440000"

type unavailableRepositoryStub struct {
	mu          sync.Mutex
	err         error
	failures    int
	calls       []string
	state       map[string]bool
	effectCount int
}

func (s *unavailableRepositoryStub) Register(context.Context, domain.Technician) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func (s *unavailableRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func (s *unavailableRepositoryStub) UpdateAvailability(context.Context, string, bool) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func (s *unavailableRepositoryStub) MarkUnavailable(_ context.Context, id string) (domain.Technician, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, id)
	if s.failures > 0 {
		s.failures--
		err := s.err
		if s.failures == 0 {
			s.err = nil
		}
		return domain.Technician{}, err
	}
	if s.err != nil {
		return domain.Technician{}, s.err
	}
	if s.state == nil {
		s.state = make(map[string]bool)
	}
	if !s.state[id] {
		s.state[id] = true
		s.effectCount++
	}
	return domain.Technician{ID: id, Status: domain.StatusUnavailable}, nil
}

func (s *unavailableRepositoryStub) List(context.Context, *string, *bool) ([]domain.Technician, error) {
	return nil, nil
}

func (s *unavailableRepositoryStub) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func (s *unavailableRepositoryStub) effectCountValue() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.effectCount
}

func newUnavailableHandler(repository *unavailableRepositoryStub) *TechnicianUnavailableHandler {
	return NewTechnicianUnavailableHandler(apptechnician.NewMarkUnavailable(repository))
}

func validUnavailableEvent() []byte {
	return []byte(fmt.Sprintf(`{"eventId":"evt-001","eventType":"technician.unavailable","occurredAt":"2026-11-20T18:30:00Z","data":{"technicianId":"%s"}}`, validTechnicianID))
}

func TestTechnicianUnavailableHandlerExecutesMarkUnavailable(t *testing.T) {
	repository := &unavailableRepositoryStub{}
	handler := newUnavailableHandler(repository)

	if err := handler.Handle(context.Background(), validUnavailableEvent()); err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if repository.callCount() != 1 {
		t.Fatalf("MarkUnavailable calls = %d, want 1", repository.callCount())
	}
	if got := repository.calls[0]; got != validTechnicianID {
		t.Errorf("technician ID = %q, want %q", got, validTechnicianID)
	}
}

func TestTechnicianUnavailableHandlerRejectsInvalidMessages(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
	}{
		{name: "invalid JSON", payload: []byte(`{"eventType":`)},
		{name: "missing technician ID", payload: []byte(`{"eventId":"evt-001","eventType":"technician.unavailable","occurredAt":"2026-11-20T18:30:00Z","data":{}}`)},
		{name: "invalid technician ID", payload: []byte(`{"eventId":"evt-001","eventType":"technician.unavailable","occurredAt":"2026-11-20T18:30:00Z","data":{"technicianId":"bad-id"}}`)},
		{name: "missing event ID", payload: []byte(fmt.Sprintf(`{"eventType":"technician.unavailable","occurredAt":"2026-11-20T18:30:00Z","data":{"technicianId":"%s"}}`, validTechnicianID))},
		{name: "invalid occurredAt", payload: []byte(fmt.Sprintf(`{"eventId":"evt-001","eventType":"technician.unavailable","occurredAt":"yesterday","data":{"technicianId":"%s"}}`, validTechnicianID))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &unavailableRepositoryStub{}
			err := newUnavailableHandler(repository).Handle(context.Background(), test.payload)
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("Handle() error = %v, want ErrInvalidEvent", err)
			}
			if repository.callCount() != 0 {
				t.Fatalf("MarkUnavailable calls = %d, want 0", repository.callCount())
			}
		})
	}
}

func TestTechnicianUnavailableHandlerIgnoresOtherEventTypes(t *testing.T) {
	repository := &unavailableRepositoryStub{}
	err := newUnavailableHandler(repository).Handle(context.Background(), []byte(`{"eventType":"job.created"}`))
	if !errors.Is(err, ErrIgnoredEvent) {
		t.Fatalf("Handle() error = %v, want ErrIgnoredEvent", err)
	}
	if repository.callCount() != 0 {
		t.Fatalf("MarkUnavailable calls = %d, want 0", repository.callCount())
	}
}

func TestTechnicianUnavailableHandlerReturnsUseCaseFailure(t *testing.T) {
	wantErr := errors.New("database unavailable")
	repository := &unavailableRepositoryStub{err: wantErr}
	err := newUnavailableHandler(repository).Handle(context.Background(), validUnavailableEvent())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Handle() error = %v, want wrapped use case error", err)
	}
	if errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("Handle() error = %v, use case error must be retried", err)
	}
}

func TestTechnicianUnavailableHandlerDuplicateEventHasNoDuplicateEffect(t *testing.T) {
	repository := &unavailableRepositoryStub{}
	handler := newUnavailableHandler(repository)
	payload := validUnavailableEvent()
	for range 2 {
		if err := handler.Handle(context.Background(), payload); err != nil {
			t.Fatalf("Handle() error = %v", err)
		}
	}
	if got := repository.callCount(); got != 2 {
		t.Errorf("MarkUnavailable calls = %d, want 2 deliveries", got)
	}
	if got := repository.effectCountValue(); got != 1 {
		t.Errorf("idempotent state effects = %d, want 1", got)
	}
}

type consumerReaderStub struct {
	messages     chan kafkago.Message
	fetched      chan int64
	committed    chan int64
	closeCh      chan struct{}
	closeOnce    sync.Once
	mu           sync.Mutex
	commitErrors int
}

func newConsumerReaderStub(messages ...kafkago.Message) *consumerReaderStub {
	queue := make(chan kafkago.Message, len(messages))
	for _, message := range messages {
		queue <- message
	}
	return &consumerReaderStub{
		messages:  queue,
		fetched:   make(chan int64, 10),
		committed: make(chan int64, 10),
		closeCh:   make(chan struct{}),
	}
}

func (r *consumerReaderStub) FetchMessage(ctx context.Context) (kafkago.Message, error) {
	if err := ctx.Err(); err != nil {
		return kafkago.Message{}, err
	}
	select {
	case <-ctx.Done():
		return kafkago.Message{}, ctx.Err()
	case <-r.closeCh:
		return kafkago.Message{}, errors.New("reader closed")
	case message := <-r.messages:
		r.fetched <- message.Offset
		return message, nil
	}
}

func (r *consumerReaderStub) CommitMessages(ctx context.Context, messages ...kafkago.Message) error {
	r.mu.Lock()
	if r.commitErrors > 0 {
		r.commitErrors--
		r.mu.Unlock()
		return errors.New("temporary commit failure")
	}
	r.mu.Unlock()
	for _, message := range messages {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case r.committed <- message.Offset:
		}
	}
	return nil
}

func (r *consumerReaderStub) Close() error {
	r.closeOnce.Do(func() { close(r.closeCh) })
	return nil
}

func TestConsumerCommitsInvalidMessageBeforeFollowingValidMessage(t *testing.T) {
	repository := &unavailableRepositoryStub{}
	reader := newConsumerReaderStub(
		kafkago.Message{Topic: "technician.events", Partition: 0, Offset: 10, Value: []byte(`{invalid`)},
		kafkago.Message{Topic: "technician.events", Partition: 0, Offset: 11, Value: validUnavailableEvent()},
	)
	consumer := NewTechnicianUnavailableConsumer(reader, newUnavailableHandler(repository), nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- consumer.Run(ctx) }()

	if got := awaitOffset(t, reader.committed); got != 10 {
		t.Fatalf("first committed offset = %d, want invalid message offset 10", got)
	}
	if got := awaitOffset(t, reader.committed); got != 11 {
		t.Fatalf("second committed offset = %d, want valid message offset 11", got)
	}
	if repository.callCount() != 1 {
		t.Errorf("MarkUnavailable calls = %d, want 1", repository.callCount())
	}

	cancel()
	if err := awaitConsumerExit(t, done); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestConsumerRetriesProcessingAndCommitWithoutFetchingAhead(t *testing.T) {
	repository := &unavailableRepositoryStub{err: errors.New("temporary database failure"), failures: 1}
	reader := newConsumerReaderStub(
		kafkago.Message{Topic: "technician.events", Partition: 0, Offset: 20, Value: validUnavailableEvent()},
		kafkago.Message{Topic: "technician.events", Partition: 0, Offset: 21, Value: validUnavailableEvent()},
	)
	reader.commitErrors = 1
	consumer := NewTechnicianUnavailableConsumer(reader, newUnavailableHandler(repository), nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- consumer.Run(ctx) }()

	if got := awaitOffset(t, reader.committed); got != 20 {
		t.Fatalf("first committed offset = %d, want 20", got)
	}
	if got := awaitOffset(t, reader.committed); got != 21 {
		t.Fatalf("second committed offset = %d, want 21", got)
	}
	if repository.callCount() != 3 {
		t.Errorf("MarkUnavailable calls = %d, want 3 (retry first, then second)", repository.callCount())
	}
	if got := awaitOffset(t, reader.fetched); got != 20 {
		t.Fatalf("first fetched offset = %d, want 20", got)
	}
	if got := awaitOffset(t, reader.fetched); got != 21 {
		t.Fatalf("second fetched offset = %d, want 21 after offset 20 commit", got)
	}

	cancel()
	if err := awaitConsumerExit(t, done); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func awaitOffset(t *testing.T, offsets <-chan int64) int64 {
	t.Helper()
	select {
	case offset := <-offsets:
		return offset
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for Kafka offset operation")
		return 0
	}
}

func awaitConsumerExit(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for consumer shutdown")
		return nil
	}
}
