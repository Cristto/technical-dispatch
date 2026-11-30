package postgres

import (
	"time"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
	"github.com/Cristto/technical-dispatch/internal/domain/technician"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	"github.com/jackc/pgx/v5/pgtype"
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

func jobFromRecord(record db.Job) domain.Job {
	// Keep sqlc and pgtype representations out of the domain model.
	return domain.Job{
		ID:                  record.ID.String(),
		Latitude:            record.Latitude,
		Longitude:           record.Longitude,
		RequiredTechnicians: int(record.RequiredTechnicians),
		Status:              record.Status,
		CreatedAt:           record.CreatedAt.Time,
		UpdatedAt:           record.UpdatedAt.Time,
		StartedAt:           nullableTime(record.StartedAt),
		CompletedAt:         nullableTime(record.CompletedAt),
		CancelledAt:         nullableTime(record.CancelledAt),
	}
}

// nullableTime converts a pgtype.Timestamptz into a *time.Time,
// returning nil when the underlying value is not valid (i.e. the column is NULL).
func nullableTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func nullableText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}
