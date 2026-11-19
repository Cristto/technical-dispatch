package postgres

import (
	"context"
	"errors"
	"fmt"

	apprecovery "github.com/Cristto/technical-dispatch/internal/application/recovery"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
	db "github.com/Cristto/technical-dispatch/internal/infrastructure/postgres/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// JobRepository adapts PostgreSQL/sqlc operations to the application repository contract.
type JobRepository struct {
	queries *db.Queries
}

var _ apprecovery.PendingJobRepository = (*JobRepository)(nil)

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

func (r *JobRepository) Get(ctx context.Context, id string) (domain.Job, error) {
	var jobID pgtype.UUID
	if err := jobID.Scan(id); err != nil {
		return domain.Job{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}

	record, err := r.queries.GetJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, err
	}

	return jobFromRecord(record), nil
}

func (r *JobRepository) List(ctx context.Context, statusFilter *string) ([]domain.Job, error) {
	var filter string
	if statusFilter != nil {
		filter = *statusFilter
	}

	records, err := r.queries.ListJobs(ctx, filter)
	if err != nil {
		return nil, err
	}

	jobs := make([]domain.Job, 0, len(records))
	for _, record := range records {
		jobs = append(jobs, jobFromRecord(record))
	}
	return jobs, nil
}

// ListPendingJobs executes the generated keyset query and maps its SQL rows to
// domain jobs. It holds no transaction while callers submit IDs to the dispatcher.
func (r *JobRepository) ListPendingJobs(ctx context.Context, after *apprecovery.Cursor, limit int) ([]domain.Job, error) {
	params := db.ListPendingJobsAfterCursorParams{BatchSize: int32(limit)}
	if after != nil {
		// A valid cursor resumes strictly after the last submitted (created_at, id)
		// tuple; without one, sqlc asks PostgreSQL for the first page.
		params.HasCursor = true
		params.CursorCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		if err := params.CursorID.Scan(after.ID); err != nil {
			return nil, fmt.Errorf("pending jobs cursor: %w", err)
		}
	}
	records, err := r.queries.ListPendingJobsAfterCursor(ctx, params)
	if err != nil {
		return nil, err
	}
	jobs := make([]domain.Job, 0, len(records))
	for _, record := range records {
		jobs = append(jobs, jobFromRecord(record))
	}
	return jobs, nil
}

func (r *JobRepository) Cancel(ctx context.Context, id string) (domain.Job, error) {
	var jobID pgtype.UUID
	if err := jobID.Scan(id); err != nil {
		return domain.Job{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}

	record, err := r.queries.CancelJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, err
	}

	return jobFromRecord(record), nil
}

func (r *JobRepository) Start(ctx context.Context, id string) (domain.Job, error) {
	var jobID pgtype.UUID
	if err := jobID.Scan(id); err != nil {
		return domain.Job{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}

	record, err := r.queries.StartJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, err
	}

	return jobFromRecord(record), nil
}

func (r *JobRepository) Complete(ctx context.Context, id string) (domain.Job, error) {
	var jobID pgtype.UUID
	if err := jobID.Scan(id); err != nil {
		return domain.Job{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}

	record, err := r.queries.CompleteJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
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
