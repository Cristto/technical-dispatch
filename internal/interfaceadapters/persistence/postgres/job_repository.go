package postgres

import (
	"context"
	"fmt"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	"github.com/jackc/pgx/v5/pgtype"
)

// JobRepository adapts PostgreSQL/sqlc operations to the application repository contract.
type JobRepository struct {
	queries *db.Queries
}

// NewJobRepository injects sqlc's generated query methods into the persistence adapter.
func NewJobRepository(queries *db.Queries) *JobRepository {
	return &JobRepository{queries: queries}
}

func (r *JobRepository) Create(ctx context.Context, job domain.Job) (domain.Job, error) {
	record, err := r.queries.CreateJob(ctx, db.CreateJobParams{
		Latitude:            job.Latitude,
		Longitude:           job.Longitude,
		RequiredTechnicians: int32(job.RequiredTechnicians),
	})
	if err != nil {
		return domain.Job{}, err
	}

	return jobFromRecord(record), nil
}

// ScanJobID converts a string UUID into a pgtype.UUID, returning a domain error for malformed IDs.
func ScanJobID(id string) (pgtype.UUID, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}
	return uuid, nil
}
