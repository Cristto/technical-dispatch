package technician

import (
	"context"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// UpdateAvailabilityInput states whether the technician accepts new jobs.
type UpdateAvailabilityInput struct {
	AcceptingJobs bool
}

type UpdateAvailability struct {
	repository TechnicianRepository
	notifier   apprecovery.PendingJobNotifier
}

// NewUpdateAvailability injects the repository and an optional recovery notifier.
func NewUpdateAvailability(repository TechnicianRepository, notifier apprecovery.PendingJobNotifier) *UpdateAvailability {
	return &UpdateAvailability{repository: repository, notifier: notifier}
}

func (uc *UpdateAvailability) Execute(ctx context.Context, id string, input UpdateAvailabilityInput) (domain.Technician, error) {
	// The repository applies the status transition atomically with the availability change.
	// The repository commits the preference and status update before returning.
	updated, err := uc.repository.UpdateAvailability(ctx, id, input.AcceptingJobs)
	if err != nil {
		return domain.Technician{}, err
	}
	if input.AcceptingJobs && updated.Status == domain.StatusAvailable && uc.notifier != nil {
		// Busy technicians are not eligible yet, so only an AVAILABLE technician
		// who accepts work triggers a pending-job scan.
		uc.notifier.NotifyPendingJobs()
	}
	return updated, nil
}
