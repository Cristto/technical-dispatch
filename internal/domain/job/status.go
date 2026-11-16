package job

import "fmt"

const StatusPending = "PENDING"
const StatusAssigned = "ASSIGNED"
const StatusInProgress = "IN_PROGRESS"
const StatusReassignmentRequired = "REASSIGNMENT_REQUIRED"
const StatusCompleted = "COMPLETED"
const StatusCancelled = "CANCELLED"

// ValidateStatus accepts only the statuses exposed by the job domain.
func ValidateStatus(status string) error {
	switch status {
	case StatusPending, StatusAssigned, StatusInProgress, StatusReassignmentRequired, StatusCompleted, StatusCancelled:
		return nil
	default:
		return fmt.Errorf("%w: invalid status %q", ErrInvalidJob, status)
	}
}
