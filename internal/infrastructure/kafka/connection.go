package kafka

import (
	"errors"
	"strings"

	kafkago "github.com/segmentio/kafka-go"
)

// NewReader creates a synchronous-commit reader for one topic and consumer group.
func NewReader(brokers, topic, group string) (*kafkago.Reader, error) {
	addresses := make([]string, 0)
	for _, address := range strings.Split(brokers, ",") {
		if address = strings.TrimSpace(address); address != "" {
			addresses = append(addresses, address)
		}
	}
	if len(addresses) == 0 {
		return nil, errors.New("kafka: at least one broker address is required")
	}
	if strings.TrimSpace(topic) == "" {
		return nil, errors.New("kafka: topic is required")
	}
	if strings.TrimSpace(group) == "" {
		return nil, errors.New("kafka: consumer group is required")
	}

	return kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        addresses,
		Topic:          topic,
		GroupID:        group,
		CommitInterval: 0,
	}), nil
}
