package postgres

import (
	"github.com/Cristto/technical-dispatch/internal/domain/technician"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
)

func technicianFromRecord(record db.Technician) technician.Technician {
	// Keep sqlc and pgtype representations out of the domain model.
	return technician.Technician{
		ID:            record.ID.String(),
		Name:          record.Name,
		Latitude:      record.Latitude,
		Longitude:     record.Longitude,
		Status:        record.Status,
		AcceptingJobs: record.AcceptingJobs,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}
}
