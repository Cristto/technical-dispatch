package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// RecoverySettings reads PENDING_RECOVERY_INTERVAL and
// PENDING_RECOVERY_BATCH_SIZE. Defaults are 30 seconds and 100 jobs per scan;
// invalid values fail during startup rather than silently disabling recovery.
func RecoverySettings() (time.Duration, int, error) {
	interval := 30 * time.Second
	if value := strings.TrimSpace(os.Getenv("PENDING_RECOVERY_INTERVAL")); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil || parsed <= 0 {
			return 0, 0, fmt.Errorf("config: PENDING_RECOVERY_INTERVAL must be a positive duration")
		}
		interval = parsed
	}
	batchSize, err := positiveIntFromEnv("PENDING_RECOVERY_BATCH_SIZE", 100)
	if err != nil {
		return 0, 0, err
	}
	if int64(batchSize) > int64(1<<31-1) {
		// The generated sqlc query binds its LIMIT argument as PostgreSQL INTEGER.
		return 0, 0, fmt.Errorf("config: PENDING_RECOVERY_BATCH_SIZE exceeds PostgreSQL integer range")
	}
	return interval, batchSize, nil
}
