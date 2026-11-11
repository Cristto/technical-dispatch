package outbound

import (
	"context"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type TechnicianRepository interface {
	Register(ctx context.Context, tech technician.Technician) (technician.Technician, error)
}
