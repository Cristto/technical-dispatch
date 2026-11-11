package postgres

import (
	"context"
	"errors"
	"fmt"

	db "github.com/Cristto/technical-dispatch/internal/adapters/outbound/postgres/generated"
	"github.com/Cristto/technical-dispatch/internal/domain/technician"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type TechnicianRepository struct {
	queries *db.Queries
}

func NewTechnicianRepository(queries *db.Queries) *TechnicianRepository {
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

	return technicianFromRecord(record), nil
}

func (r *TechnicianRepository) UpdateLocation(ctx context.Context, id string, latitude, longitude float64) (technician.Technician, error) {
	var technicianID pgtype.UUID
	if err := technicianID.Scan(id); err != nil {
		return technician.Technician{}, fmt.Errorf("%w: %v", technician.ErrInvalidTechnicianID, err)
	}

	record, err := r.queries.UpdateTechnicianLocation(ctx, db.UpdateTechnicianLocationParams{
		Latitude:  latitude,
		Longitude: longitude,
		ID:        technicianID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return technician.Technician{}, technician.ErrTechnicianNotFound
		}
		return technician.Technician{}, err
	}
	return technicianFromRecord(record), nil
}

func (r *TechnicianRepository) UpdateAvailability(ctx context.Context, id string, acceptingJobs bool) (technician.Technician, error) {
	var technicianID pgtype.UUID
	if err := technicianID.Scan(id); err != nil {
		return technician.Technician{}, fmt.Errorf("%w: %v", technician.ErrInvalidTechnicianID, err)
	}

	record, err := r.queries.UpdateTechnicianAvailability(ctx, db.UpdateTechnicianAvailabilityParams{
		AcceptingJobs: acceptingJobs,
		ID:            technicianID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return technician.Technician{}, technician.ErrTechnicianNotFound
		}
		return technician.Technician{}, err
	}
	return technicianFromRecord(record), nil
}

func (r *TechnicianRepository) List(ctx context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error) {
	params := db.ListTechniciansParams{}
	if statusFilter != nil {
		params.StatusFilter = pgtype.Text{String: *statusFilter, Valid: true}
	}
	if acceptingJobsFilter != nil {
		params.AcceptingJobsFilter = pgtype.Bool{Bool: *acceptingJobsFilter, Valid: true}
	}

	records, err := r.queries.ListTechnicians(ctx, params)
	if err != nil {
		return nil, err
	}
	technicians := make([]technician.Technician, 0, len(records))
	for _, record := range records {
		technicians = append(technicians, technicianFromRecord(record))
	}
	return technicians, nil
}

func technicianFromRecord(record db.Technician) technician.Technician {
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
