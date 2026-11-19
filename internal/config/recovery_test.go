package config

import (
	"testing"
	"time"
)

// An unset environment uses the agreed startup interval and bounded page size.
func TestRecoverySettingsDefaults(t *testing.T) {
	t.Setenv("PENDING_RECOVERY_INTERVAL", "")
	t.Setenv("PENDING_RECOVERY_BATCH_SIZE", "")
	interval, batchSize, err := RecoverySettings()
	if err != nil {
		t.Fatalf("RecoverySettings() error = %v", err)
	}
	if interval != 30*time.Second || batchSize != 100 {
		t.Fatalf("settings = (%s, %d), want (30s, 100)", interval, batchSize)
	}
}

// Operators can adjust both scan cadence and query page size without code changes.
func TestRecoverySettingsReadsOverrides(t *testing.T) {
	t.Setenv("PENDING_RECOVERY_INTERVAL", "250ms")
	t.Setenv("PENDING_RECOVERY_BATCH_SIZE", "25")
	interval, batchSize, err := RecoverySettings()
	if err != nil {
		t.Fatalf("RecoverySettings() error = %v", err)
	}
	if interval != 250*time.Millisecond || batchSize != 25 {
		t.Fatalf("settings = (%s, %d), want (250ms, 25)", interval, batchSize)
	}
}

// Invalid, non-positive, or SQL-unrepresentable settings fail during startup.
func TestRecoverySettingsRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name     string
		interval string
		batch    string
	}{
		{name: "invalid interval", interval: "soon", batch: "100"},
		{name: "non-positive interval", interval: "0s", batch: "100"},
		{name: "invalid batch", interval: "30s", batch: "many"},
		{name: "non-positive batch", interval: "30s", batch: "0"},
		{name: "batch exceeds PostgreSQL integer range", interval: "30s", batch: "2147483648"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PENDING_RECOVERY_INTERVAL", tt.interval)
			t.Setenv("PENDING_RECOVERY_BATCH_SIZE", tt.batch)
			if _, _, err := RecoverySettings(); err == nil {
				t.Fatal("RecoverySettings() error = nil, want invalid configuration error")
			}
		})
	}
}
