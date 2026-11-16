package job

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

var ErrInvalidJob = errors.New("invalid job")
var ErrInvalidJobID = errors.New("invalid job ID")
var ErrJobNotFound = errors.New("job not found")

// Job is the domain entity shared by UC02 operations.
type Job struct {
	ID                  string
	Latitude            float64
	Longitude           float64
	RequiredTechnicians int
	Status              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	StartedAt           *time.Time
	CompletedAt         *time.Time
	CancelledAt         *time.Time
}

// Validate checks all job constraints before persistence.
func (j Job) Validate() error {
	if err := ValidateCoordinates(j.Latitude, j.Longitude); err != nil {
		return err
	}
	if j.RequiredTechnicians < 1 {
		return fmt.Errorf("%w: required_technicians must be at least 1", ErrInvalidJob)
	}
	return ValidateStatus(j.Status)
}

// ValidateCoordinates is shared by registration and location updates.
func ValidateCoordinates(latitude, longitude float64) error {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return fmt.Errorf("%w: latitude must be between -90 and 90", ErrInvalidJob)
	}
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return fmt.Errorf("%w: longitude must be between -180 and 180", ErrInvalidJob)
	}
	return nil
}

// StatusValues returns the set of valid job status strings.
func StatusValues() []string {
	return []string{
		StatusPending,
		StatusAssigned,
		StatusInProgress,
		StatusReassignmentRequired,
		StatusCompleted,
		StatusCancelled,
	}
}

// TrimmedName is a helper for cases where a job needs a human-readable label.
// Jobs currently have no name field, but this keeps the pattern consistent.
func Trimmed(s string) string {
	return strings.TrimSpace(s)
}
