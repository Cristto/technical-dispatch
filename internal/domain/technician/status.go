package technician

import "fmt"

const StatusAvailable = "AVAILABLE"
const StatusBusy = "BUSY"
const StatusUnavailable = "UNAVAILABLE"

// ValidateStatus accepts only the statuses exposed by the technician domain.
func ValidateStatus(status string) error {
	switch status {
	case StatusAvailable, StatusBusy, StatusUnavailable:
		return nil
	default:
		return fmt.Errorf("%w: invalid status", ErrInvalidTechnician)
	}
}
