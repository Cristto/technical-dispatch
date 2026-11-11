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

const StatusAvailable = "AVAILABLE"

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
	if math.IsNaN(t.Latitude) || math.IsInf(t.Latitude, 0) || t.Latitude < -90 || t.Latitude > 90 {
		return fmt.Errorf("%w: latitude must be between -90 and 90", ErrInvalidTechnician)
	}
	if math.IsNaN(t.Longitude) || math.IsInf(t.Longitude, 0) || t.Longitude < -180 || t.Longitude > 180 {
		return fmt.Errorf("%w: longitude must be between -180 and 180", ErrInvalidTechnician)
	}
	return nil
}
