package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Cristto/technical-dispatch/internal/domain/technician"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TechnicianRepository adapts PostgreSQL/sqlc operations to the application repository contract.
type TechnicianRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// NewTechnicianRepository injects the pool and generated queries used by the adapter.
func NewTechnicianRepository(pool *pgxpool.Pool, queries *db.Queries) *TechnicianRepository {
	return &TechnicianRepository{pool: pool, queries: queries}
}

func (r *TechnicianRepository) Register(ctx context.Context, tech technician.Technician) (technician.Technician, error) {
	// Database defaults provide the initial status and availability for new records.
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
		// Translate malformed external IDs into a domain error understood by the controller.
		return technician.Technician{}, fmt.Errorf("%w: %v", technician.ErrInvalidTechnicianID, err)
	}

	record, err := r.queries.UpdateTechnicianAvailability(ctx, db.UpdateTechnicianAvailabilityParams{
		AcceptingJobs: acceptingJobs,
		ID:            technicianID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// A valid UUID with no matching row represents a missing technician.
			return technician.Technician{}, technician.ErrTechnicianNotFound
		}
		return technician.Technician{}, err
	}
	return technicianFromRecord(record), nil
}

func (r *TechnicianRepository) MarkUnavailable(ctx context.Context, id string) (technician.Technician, error) {
	var technicianID pgtype.UUID
	if err := technicianID.Scan(id); err != nil {
		return technician.Technician{}, fmt.Errorf("%w: %v", technician.ErrInvalidTechnicianID, err)
	}

	for attempt := 0; attempt < 5; attempt++ {
		updated, retry, err := r.markUnavailableOnce(ctx, technicianID)
		if err != nil {
			return technician.Technician{}, err
		}
		if !retry {
			return updated, nil
		}
	}
	return technician.Technician{}, errors.New("mark technician unavailable: active assignments changed repeatedly")
}

func (r *TechnicianRepository) markUnavailableOnce(ctx context.Context, technicianID pgtype.UUID) (technician.Technician, bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: begin transaction: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			_ = tx.Rollback(context.Background())
		}
	}()
	queries := r.queries.WithTx(tx)

	lockedJobIDs, err := queries.LockJobsForTechnicianOutage(ctx, technicianID)
	if err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: lock affected jobs: %w", err)
	}
	if _, err := queries.LockTechnicianForOutage(ctx, technicianID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return technician.Technician{}, false, technician.ErrTechnicianNotFound
		}
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: lock technician: %w", err)
	}

	activeJobIDs, err := queries.ListActiveAssignmentJobIDsForTechnician(ctx, technicianID)
	if err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: recheck active assignments: %w", err)
	}
	lockedJobs := make(map[string]struct{}, len(lockedJobIDs))
	for _, jobID := range lockedJobIDs {
		lockedJobs[jobID.String()] = struct{}{}
	}
	for _, jobID := range activeJobIDs {
		if _, locked := lockedJobs[jobID.String()]; !locked {
			// UC03.1 may have committed an assignment while the initial job lock
			// query was waiting. Retry after rolling back so its job is locked first.
			return technician.Technician{}, true, nil
		}
	}

	updatedRecord, err := queries.MarkTechnicianUnavailable(ctx, technicianID)
	if err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: update technician: %w", err)
	}
	releasedJobIDs, err := queries.ReleaseTechnicianAssignments(ctx, technicianID)
	if err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: release assignments: %w", err)
	}
	for _, jobID := range releasedJobIDs {
		if _, err := queries.ReopenJobAfterTechnicianOutage(ctx, jobID); err != nil {
			return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: reopen job: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return technician.Technician{}, false, fmt.Errorf("mark technician unavailable: commit transaction: %w", err)
	}
	finished = true
	return technicianFromRecord(updatedRecord), false, nil
}

func (r *TechnicianRepository) List(ctx context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]technician.Technician, error) {
	// sqlc uses nullable wrapper types to represent omitted optional filters.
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
