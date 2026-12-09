package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// DatabaseURL returns DATABASE_URL from the process environment, falling back
// to the project .env file when the variable is not set.
func DatabaseURL() (string, error) {
	return valueFromEnvOrDotEnv("DATABASE_URL")
}

// KafkaBrokers returns KAFKA_BROKERS from the process environment, falling
// back to the project .env file.
func KafkaBrokers() (string, error) {
	return valueFromEnvOrDotEnv("KAFKA_BROKERS")
}

// KafkaConsumerGroup returns KAFKA_CONSUMER_GROUP from the process environment,
// falling back to the project .env file.
func KafkaConsumerGroup() (string, error) {
	return valueFromEnvOrDotEnv("KAFKA_CONSUMER_GROUP")
}

// KafkaTechnicianTopic returns KAFKA_TECHNICIAN_TOPIC from the process
// environment, falling back to the project .env file.
func KafkaTechnicianTopic() (string, error) {
	return valueFromEnvOrDotEnv("KAFKA_TECHNICIAN_TOPIC")
}

// KafkaJobTopic returns KAFKA_JOB_TOPIC from the process environment, falling
// back to the project .env file.
func KafkaJobTopic() (string, error) {
	return valueFromEnvOrDotEnv("KAFKA_JOB_TOPIC")
}

func DispatcherSettings() (workers, queueSize int, err error) {
	workers, err = positiveIntFromEnv("DISPATCHER_WORKERS", 4)
	if err != nil {
		return 0, 0, err
	}
	queueSize, err = positiveIntFromEnv("DISPATCHER_QUEUE_SIZE", 100)
	if err != nil {
		return 0, 0, err
	}
	return workers, queueSize, nil
}

func positiveIntFromEnv(name string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, fmt.Errorf("config: %s must be a positive integer", name)
	}
	return parsed, nil
}

func valueFromEnvOrDotEnv(name string) (string, error) {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value, nil
	}

	file, err := os.Open(".env")
	if err != nil {
		return "", fmt.Errorf("config: open .env: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != name {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if value == "" {
			return "", fmt.Errorf("config: %s is empty", name)
		}
		return value, nil
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("config: read .env: %w", err)
	}
	return "", fmt.Errorf("config: %s is not set in environment or .env", name)
}
