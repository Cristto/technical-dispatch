package technician

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidTechnician = errors.New("invalid technician")
var ErrInvalidTechnicianID = errors.New("invalid technician ID")
var ErrTechnicianNotFound = errors.New("technician not found")

const StatusAvailable = "AVAILABLE"
const StatusBusy = "BUSY"
const StatusUnavailable = "UNAVAILABLE"

func ValidateStatus(status string) error {
	switch status {
	case StatusAvailable, StatusBusy, StatusUnavailable:
		return nil
	default:
		return fmt.Errorf("%w: invalid status", ErrInvalidTechnician)
	}
}

type Technician struct {
	ID            string
	Name          string
	Latitude      float64
	Longitude     float64
	Status        string
	AcceptingJobs bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (t Technician) Validate() error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidTechnician)
	}
	if utf8.RuneCountInString(strings.TrimSpace(t.Name)) > 150 {
		return fmt.Errorf("%w: name must be at most 150 characters", ErrInvalidTechnician)
	}
	return ValidateCoordinates(t.Latitude, t.Longitude)
}

func ValidateCoordinates(latitude, longitude float64) error {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return fmt.Errorf("%w: latitude must be between -90 and 90", ErrInvalidTechnician)
	}
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return fmt.Errorf("%w: longitude must be between -180 and 180", ErrInvalidTechnician)
	}
	return nil
}
