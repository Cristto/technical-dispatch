package technician

import (
	"context"
	"strings"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// RegisterTechnicianInput contains the data needed to register a technician.
type RegisterTechnicianInput struct {
	Name      string
	Latitude  float64
	Longitude float64
}

// RegisterTechnician applies the registration rules before persisting a technician.
type RegisterTechnician struct {
	repository TechnicianRepository
	notifier   apprecovery.PendingJobNotifier
}

// NewRegisterTechnician injects the repository and an optional recovery notifier.
func NewRegisterTechnician(repository TechnicianRepository, notifier apprecovery.PendingJobNotifier) *RegisterTechnician {
	return &RegisterTechnician{repository: repository, notifier: notifier}
}

func (uc *RegisterTechnician) Execute(ctx context.Context, input RegisterTechnicianInput) (domain.Technician, error) {
	// Normalize the name once so storage and later reads use the same value.
	tech := domain.Technician{
		Name:          strings.TrimSpace(input.Name),
		Latitude:      input.Latitude,
		Longitude:     input.Longitude,
		Status:        domain.StatusAvailable,
		AcceptingJobs: true,
	}
	// Validate the complete domain entity before making the repository call.
	if err := tech.Validate(); err != nil {
		return domain.Technician{}, err
	}
	// Register returns only after persistence succeeds, so the notification is
	// emitted after the new AVAILABLE technician has been committed.
	registered, err := uc.repository.Register(ctx, tech)
	if err != nil {
		return domain.Technician{}, err
	}
	if uc.notifier != nil {
		uc.notifier.NotifyPendingJobs()
	}
	return registered, nil
}
