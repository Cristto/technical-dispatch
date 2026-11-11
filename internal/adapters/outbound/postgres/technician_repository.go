package postgres

import (
	"context"

	db "github.com/Cristto/technical-dispatch/internal/adapters/outbound/postgres/generated"
	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	"github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type TechnicianRepository struct {
	queries *db.Queries
}

func NewTechnicianRepository(queries *db.Queries) outbound.TechnicianRepository {
	return &TechnicianRepository{queries: queries}
}

func (r *TechnicianRepository) Register(ctx context.Context, tech technician.Technician) (technician.Technician, error) {
	record, err := r.queries.RegisterTechnician(ctx, db.RegisterTechnicianParams{
		Name:      tech.Name,
		Latitude:  tech.Latitude,
		Longitude: tech.Longitude,
	})
	if err != nil {
		return technician.Technician{}, err
	}

	return technician.Technician{
		ID:            record.ID.String(),
		Name:          record.Name,
		Latitude:      record.Latitude,
		Longitude:     record.Longitude,
		Status:        record.Status,
		AcceptingJobs: record.AcceptingJobs,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}, nil
}
