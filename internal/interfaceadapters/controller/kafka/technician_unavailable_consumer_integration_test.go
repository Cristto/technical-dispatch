//go:build integration

package kafka

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	kafkainfra "github.com/Cristto/technical-dispatch/internal/infrastructure/kafka"
	kafkago "github.com/segmentio/kafka-go"
)

func TestTechnicianUnavailableConsumerWithKafkaBroker(t *testing.T) {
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
	topic := "uc041-test-" + suffix
	group := "uc041-test-" + suffix
	admin := &kafkago.Client{Addr: kafkago.TCP(addresses[0])}
	createCtx, createCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer createCancel()
	created, err := admin.CreateTopics(createCtx, &kafkago.CreateTopicsRequest{
		Topics: []kafkago.TopicConfig{{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		}},
	})
	if err != nil {
		t.Fatalf("create Kafka test topic %q: %v", topic, err)
	}
	if topicErr := created.Errors[topic]; topicErr != nil {
		t.Fatalf("create Kafka test topic %q: %v", topic, topicErr)
	}
	if err := waitForKafkaTopicReady(createCtx, admin, topic); err != nil {
		t.Fatalf("wait for Kafka test topic %q: %v", topic, err)
	}

	writer := &kafkago.Writer{
		Addr:     kafkago.TCP(addresses...),
		Topic:    topic,
		Balancer: &kafkago.Hash{},
	}
	t.Cleanup(func() {
		if err := writer.Close(); err != nil {
			t.Errorf("close Kafka test writer: %v", err)
		}
	})

	repository := &unavailableRepositoryStub{}
	payload := integrationUnavailableEvent(t, suffix)
	writeCtx, writeCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer writeCancel()
	if err := writer.WriteMessages(writeCtx,
		kafkago.Message{Key: []byte("invalid"), Value: []byte(`{"eventType":`)},
		kafkago.Message{Key: []byte("valid"), Value: payload},
		kafkago.Message{Key: []byte("duplicate"), Value: payload},
	); err != nil {
		t.Fatalf("publish Kafka test events: %v", err)
	}

	consumer, err := newIntegrationConsumer(brokers, topic, group, repository)
	if err != nil {
		t.Fatalf("create Kafka consumer: %v", err)
	}
	consumerDone, stopConsumer := startIntegrationConsumer(t, consumer)
	waitForRepositoryCalls(t, repository, 2)
	stopConsumer()
	if err := waitForIntegrationConsumer(t, consumerDone); err != nil {
		t.Fatalf("stop first consumer: %v", err)
	}
	if got := repository.effectCountValue(); got != 1 {
		t.Fatalf("idempotent effects after duplicate deliveries = %d, want 1", got)
	}

	// Restart with the same isolated group. The committed records must not be delivered again.
	restartedConsumer, err := newIntegrationConsumer(brokers, topic, group, repository)
	if err != nil {
		t.Fatalf("create restarted Kafka consumer: %v", err)
	}
	restartedDone, stopRestarted := startIntegrationConsumer(t, restartedConsumer)
	time.Sleep(750 * time.Millisecond)
	if got := repository.callCount(); got != 2 {
		t.Errorf("MarkUnavailable calls after consumer restart = %d, want 2", got)
	}
	stopRestarted()
	if err := waitForIntegrationConsumer(t, restartedDone); err != nil {
		t.Fatalf("stop restarted consumer: %v", err)
	}
}

func waitForKafkaTopicReady(ctx context.Context, admin *kafkago.Client, topic string) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var lastErr error
	for {
		metadata, err := admin.Metadata(ctx, &kafkago.MetadataRequest{Topics: []string{topic}})
		if err != nil {
			lastErr = err
		} else if len(metadata.Topics) == 1 {
			kafkaTopic := metadata.Topics[0]
			if kafkaTopic.Error != nil {
				lastErr = kafkaTopic.Error
			} else if len(kafkaTopic.Partitions) == 1 {
				partition := kafkaTopic.Partitions[0]
				if partition.Error == nil && partition.Leader.Host != "" && partition.Leader.Port > 0 {
					return nil
				}
				lastErr = partition.Error
			}
		}

		select {
		case <-ctx.Done():
			if lastErr != nil {
				return fmt.Errorf("timed out waiting for partition and leader: %w", lastErr)
			}
			return fmt.Errorf("timed out waiting for partition and leader")
		case <-ticker.C:
		}
	}
}

func integrationKafkaBrokers(t *testing.T) (string, error) {
	t.Helper()
	if value := strings.TrimSpace(os.Getenv("KAFKA_BROKERS")); value != "" {
		return value, nil
	}
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("resolve integration test source path")
	}
	root := filepath.Join(filepath.Dir(sourceFile), "..", "..", "..", "..")
	file, err := os.Open(filepath.Join(root, ".env"))
	if err != nil {
		return "", fmt.Errorf("open project .env: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(key) != "KAFKA_BROKERS" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if value == "" {
			return "", fmt.Errorf("KAFKA_BROKERS is empty in project .env")
		}
		return value, nil
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read project .env: %w", err)
	}
	return "", fmt.Errorf("KAFKA_BROKERS is not set in the environment or project .env")
}

func newIntegrationConsumer(brokers, topic, group string, repository *unavailableRepositoryStub) (*TechnicianUnavailableConsumer, error) {
	reader, err := kafkainfra.NewReader(brokers, topic, group)
	if err != nil {
		return nil, err
	}
	handler := NewTechnicianUnavailableHandler(apptechnician.NewMarkUnavailable(repository))
	return NewTechnicianUnavailableConsumer(reader, handler, slog.New(slog.NewTextHandler(io.Discard, nil))), nil
}

type integrationKafkaConsumer interface {
	Run(context.Context) error
	Close() error
}

func startIntegrationConsumer(t *testing.T, consumer integrationKafkaConsumer) (<-chan error, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- consumer.Run(ctx) }()
	var closeOnce sync.Once
	stop := func() {
		closeOnce.Do(func() {
			cancel()
			if err := consumer.Close(); err != nil {
				t.Errorf("close Kafka consumer: %v", err)
			}
		})
	}
	t.Cleanup(stop)
	return done, stop
}

func waitForIntegrationConsumer(t *testing.T, done <-chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Kafka consumer to stop")
		return nil
	}
}

func waitForRepositoryCalls(t *testing.T, repository *unavailableRepositoryStub, want int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if repository.callCount() >= want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("MarkUnavailable calls = %d, want at least %d", repository.callCount(), want)
}

func integrationUnavailableEvent(t *testing.T, eventID string) []byte {
	t.Helper()
	event := struct {
		EventID    string `json:"eventId"`
		EventType  string `json:"eventType"`
		OccurredAt string `json:"occurredAt"`
		Data       struct {
			TechnicianID string `json:"technicianId"`
		} `json:"data"`
	}{
		EventID:    "evt-" + eventID,
		EventType:  technicianUnavailableEventType,
		OccurredAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	event.Data.TechnicianID = validTechnicianID
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal Kafka test event: %v", err)
	}
	return payload
}

func splitBrokerAddresses(brokers string) []string {
	addresses := strings.Split(brokers, ",")
	result := addresses[:0]
	for _, address := range addresses {
		if address = strings.TrimSpace(address); address != "" {
			result = append(result, address)
		}
	}
	return result
}
