package technician

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// MarkUnavailable records a technician outage and releases its active assignments.
type MarkUnavailable struct {
	repository TechnicianRepository
}

// NewMarkUnavailable injects the repository that applies the outage transaction.
func NewMarkUnavailable(repository TechnicianRepository) *MarkUnavailable {
	return &MarkUnavailable{repository: repository}
}

// Execute marks a technician unavailable without cancelling any in-flight use case.
func (uc *MarkUnavailable) Execute(ctx context.Context, id string) (domain.Technician, error) {
	return uc.repository.MarkUnavailable(ctx, id)
}
