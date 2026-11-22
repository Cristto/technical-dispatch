package kafka

import (
	"context"
	"errors"
	"log/slog"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

const (
	initialRetryBackoff = 100 * time.Millisecond
	maximumRetryBackoff = 5 * time.Second
)

// MessageReader is the kafka-go reader behavior required by the consumer.
type MessageReader interface {
	FetchMessage(context.Context) (kafkago.Message, error)
	CommitMessages(context.Context, ...kafkago.Message) error
	Close() error
}

// TechnicianUnavailableConsumer processes one message at a time so a failed
// message cannot be overtaken by later messages from its partition.
type TechnicianUnavailableConsumer struct {
	reader  MessageReader
	handler *TechnicianUnavailableHandler
	logger  *slog.Logger
}

// NewTechnicianUnavailableConsumer injects the kafka-go reader and application handler.
func NewTechnicianUnavailableConsumer(reader MessageReader, handler *TechnicianUnavailableHandler, logger *slog.Logger) *TechnicianUnavailableConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &TechnicianUnavailableConsumer{reader: reader, handler: handler, logger: logger}
}

// Run reads, processes, and commits messages until the context is cancelled.
func (c *TechnicianUnavailableConsumer) Run(ctx context.Context) error {
	return runConsumer(ctx, c.reader, c.handler.Handle, "technician event", c.logger)
}

type eventHandler func(context.Context, []byte) error

func runConsumer(ctx context.Context, reader MessageReader, handler eventHandler, eventName string, logger *slog.Logger) error {
	backoff := initialRetryBackoff
	for {
		message, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			logger.Error("fetch Kafka event failed; retrying", "event_type", eventName, "error", err)
			if !waitForRetry(ctx, backoff) {
				return nil
			}
			backoff = nextRetryBackoff(backoff)
			continue
		}
		backoff = initialRetryBackoff

		for {
			err := handler(ctx, message.Value)
			switch {
			case err == nil:
				// Processing succeeded; proceed to the synchronous offset commit.
			case errors.Is(err, ErrIgnoredEvent):
				logger.Debug("ignoring Kafka topic event", "event_type", eventName, "topic", message.Topic, "partition", message.Partition, "offset", message.Offset, "error", err)
			case errors.Is(err, ErrInvalidEvent):
				logger.Warn("rejecting invalid Kafka event", "event_type", eventName, "topic", message.Topic, "partition", message.Partition, "offset", message.Offset, "error", err)
			default:
				if ctx.Err() != nil {
					return nil
				}
				logger.Error("process Kafka event failed; retrying without committing offset", "event_type", eventName, "topic", message.Topic, "partition", message.Partition, "offset", message.Offset, "error", err)
				if !waitForRetry(ctx, backoff) {
					return nil
				}
				backoff = nextRetryBackoff(backoff)
				continue
			}
			break
		}

		for {
			if err := reader.CommitMessages(ctx, message); err == nil {
				backoff = initialRetryBackoff
				break
			} else {
				if ctx.Err() != nil {
					return nil
				}
				logger.Error("commit Kafka event offset failed; retrying", "event_type", eventName, "topic", message.Topic, "partition", message.Partition, "offset", message.Offset, "error", err)
				if !waitForRetry(ctx, backoff) {
					return nil
				}
				backoff = nextRetryBackoff(backoff)
			}
		}
	}
}

// Close closes the underlying kafka-go reader.
func (c *TechnicianUnavailableConsumer) Close() error {
	return c.reader.Close()
}

func waitForRetry(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func nextRetryBackoff(current time.Duration) time.Duration {
	if current >= maximumRetryBackoff/2 {
		return maximumRetryBackoff
	}
	return current * 2
}
