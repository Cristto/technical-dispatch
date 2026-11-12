package kafka

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kafkago "github.com/segmentio/kafka-go"
)

// Connect dials the first reachable broker in the comma-separated broker list.
// The caller owns the returned connection and must close it during shutdown.
func Connect(ctx context.Context, brokers string) (*kafkago.Conn, error) {
	addresses := strings.Split(brokers, ",")
	var failures []error
	for _, address := range addresses {
		address = strings.TrimSpace(address)
		if address == "" {
			continue
		}
		conn, err := (&kafkago.Dialer{}).DialContext(ctx, "tcp", address)
		if err == nil {
			return conn, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", address, err))
	}
	if len(failures) == 0 {
		return nil, errors.New("kafka: at least one broker address is required")
	}
	return nil, fmt.Errorf("kafka: could not connect to any broker: %w", errors.Join(failures...))
}
