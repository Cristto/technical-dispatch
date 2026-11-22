//go:build integration

package kafka

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	appjob "github.com/Cristto/technical-dispatch/internal/application/job"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
	kafkainfra "github.com/Cristto/technical-dispatch/internal/infrastructure/kafka"
	kafkago "github.com/segmentio/kafka-go"
)

func TestJobCreatedConsumerWithKafkaBroker(t *testing.T) {
	brokers, err := integrationKafkaBrokers(t)
	if err != nil {
		t.Fatalf("read Kafka broker configuration: %v", err)
	}
	addresses := splitBrokerAddresses(brokers)
	if len(addresses) == 0 {
		t.Fatal("KAFKA_BROKERS contains no broker addresses")
	}

	var randomBytes [12]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		t.Fatalf("generate isolated Kafka identifiers: %v", err)
	}
	suffix := hex.EncodeToString(randomBytes[:])
	topic := "uc042-test-" + suffix
	group := "uc042-test-" + suffix
	admin := &kafkago.Client{Addr: kafkago.TCP(addresses[0])}
	createCtx, createCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer createCancel()
	created, err := admin.CreateTopics(createCtx, &kafkago.CreateTopicsRequest{Topics: []kafkago.TopicConfig{{
		Topic: topic, NumPartitions: 1, ReplicationFactor: 1,
	}}})
	if err != nil {
		t.Fatalf("create Kafka test topic %q: %v", topic, err)
	}
	if topicErr := created.Errors[topic]; topicErr != nil {
		t.Fatalf("create Kafka test topic %q: %v", topic, topicErr)
	}
	if err := waitForKafkaTopicReady(createCtx, admin, topic); err != nil {
		t.Fatalf("wait for Kafka test topic %q: %v", topic, err)
	}

	writer := &kafkago.Writer{Addr: kafkago.TCP(addresses...), Topic: topic, Balancer: &kafkago.Hash{}}
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Errorf("close Kafka test writer: %v", err)
		}
	})
	validEvent := validJobCreatedEvent("evt-" + suffix)
	writeCtx, writeCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer writeCancel()
	if err := writer.WriteMessages(writeCtx,
		kafkago.Message{Key: []byte("invalid"), Value: []byte(`{"eventType":`)},
		kafkago.Message{Key: []byte("valid"), Value: validEvent},
		kafkago.Message{Key: []byte("duplicate"), Value: validEvent},
	); err != nil {
		t.Fatalf("publish Kafka test events: %v", err)
	}

	repository := &integrationProcessedJobRepository{jobs: make(map[string]domain.Job)}
	submitted := &integrationJobSubmitter{}
	consumer := newIntegrationJobConsumer(t, brokers, topic, group, repository, submitted)
	done, stop := startIntegrationConsumer(t, consumer)
	waitForIntegrationJobCalls(t, repository, 2)
	stop()
	if err := waitForIntegrationConsumer(t, done); err != nil {
		t.Fatalf("stop first job consumer: %v", err)
	}
	if got := submitted.count(); got != 2 {
		t.Fatalf("dispatcher submissions = %d, want two deliveries of one job", got)
	}
	if got := submitted.uniqueJobIDs(); got != 1 {
		t.Fatalf("unique dispatched job IDs = %d, want 1", got)
	}

	// Restart with the same isolated group; committed job events must not be replayed.
	restarted := newIntegrationJobConsumer(t, brokers, topic, group, repository, submitted)
	restartedDone, stopRestarted := startIntegrationConsumer(t, restarted)
	time.Sleep(750 * time.Millisecond)
	if got := repository.callCount(); got != 2 {
		t.Errorf("CreateFromEvent calls after restart = %d, want 2", got)
	}
	if got := submitted.count(); got != 2 {
		t.Errorf("dispatcher submissions after restart = %d, want 2", got)
	}
	stopRestarted()
	if err := waitForIntegrationConsumer(t, restartedDone); err != nil {
		t.Fatalf("stop restarted job consumer: %v", err)
	}
}

func newIntegrationJobConsumer(t *testing.T, brokers, topic, group string, repository *integrationProcessedJobRepository, submitter *integrationJobSubmitter) *JobCreatedConsumer {
	t.Helper()
	reader, err := kafkainfra.NewReader(brokers, topic, group)
	if err != nil {
		t.Fatalf("create job Kafka reader: %v", err)
	}
	handler := NewJobCreatedHandler(
		appjob.NewCreateJobFromEvent(repository),
		submitter.submit,
		topic,
	)
	return NewJobCreatedConsumer(reader, handler, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

type integrationProcessedJobRepository struct {
	mu    sync.Mutex
	jobs  map[string]domain.Job
	calls int
}

func (r *integrationProcessedJobRepository) CreateFromEvent(_ context.Context, topic, eventID string, job domain.Job) (domain.Job, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	key := topic + ":" + eventID
	if existing, ok := r.jobs[key]; ok {
		return existing, nil
	}
	job.ID = "job-" + eventID
	r.jobs[key] = job
	return job, nil
}

func (r *integrationProcessedJobRepository) callCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls
}

type integrationJobSubmitter struct {
	mu  sync.Mutex
	ids []string
}

func (s *integrationJobSubmitter) submit(_ context.Context, jobID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids = append(s.ids, jobID)
	return true, nil
}

func (s *integrationJobSubmitter) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.ids)
}

func (s *integrationJobSubmitter) uniqueJobIDs() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	unique := make(map[string]struct{}, len(s.ids))
	for _, id := range s.ids {
		unique[id] = struct{}{}
	}
	return len(unique)
}

func waitForIntegrationJobCalls(t *testing.T, repository *integrationProcessedJobRepository, want int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if repository.callCount() >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("CreateFromEvent calls = %d, want at least %d", repository.callCount(), want)
}
