package assignment

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidFilter = errors.New("invalid assignment filter")

const (
	ReleaseReasonCompleted   = "COMPLETED"
	ReleaseReasonCancelled   = "CANCELLED"
	ReleaseReasonInterrupted = "INTERRUPTED"
	ReleaseReasonReassigned  = "REASSIGNED"
)

// Assignment is a historical record of a technician reservation for a job.
type Assignment struct {
	ID            string
	JobID         string
	TechnicianID  string
	AssignedAt    time.Time
	ReleasedAt    *time.Time
	ReleaseReason *string
}

func ValidateUUID(value string) error {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return fmt.Errorf("%w: value must be a UUID", ErrInvalidFilter)
	}
	compact := strings.ReplaceAll(value, "-", "")
	if _, err := hex.DecodeString(compact); err != nil {
		return fmt.Errorf("%w: value must be a UUID", ErrInvalidFilter)
	}
	return nil
}

func ValidateReleaseReason(value string) error {
	switch value {
	case ReleaseReasonCompleted, ReleaseReasonCancelled, ReleaseReasonInterrupted, ReleaseReasonReassigned:
		return nil
	default:
		return fmt.Errorf("%w: unknown release_reason", ErrInvalidFilter)
	}
}
