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
	"github.com/jackc/pgx/v5/pgxpool"
)

// JobRepository adapts PostgreSQL/sqlc operations to the application repository contract.
type JobRepository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

var _ apprecovery.PendingJobRepository = (*JobRepository)(nil)

// NewJobRepository injects the pool for transactional completion and sqlc's
// generated methods for all job queries.
func NewJobRepository(pool *pgxpool.Pool, queries *db.Queries) *JobRepository {
	return &JobRepository{pool: pool, queries: queries}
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

func (r *JobRepository) CreateFromEvent(ctx context.Context, topic, eventID string, job domain.Job) (domain.Job, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Job{}, fmt.Errorf("create job from event: begin transaction: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			_ = tx.Rollback(context.Background())
		}
	}()
	queries := r.queries.WithTx(tx)

	record, err := queries.CreateJob(ctx, db.CreateJobParams{
		Latitude:            job.Latitude,
		Longitude:           job.Longitude,
		RequiredTechnicians: int32(job.RequiredTechnicians),
	})
	if err != nil {
		return domain.Job{}, fmt.Errorf("create job from event: create job: %w", err)
	}

	jobID := record.ID
	_, err = queries.RecordProcessedJobEvent(ctx, db.RecordProcessedJobEventParams{
		Topic:   topic,
		EventID: eventID,
		JobID:   jobID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// Another delivery already committed this event. Return its job so the
		// caller can safely resubmit it to the dispatcher before committing Kafka.
		existing, lookupErr := queries.GetJobForProcessedEvent(ctx, db.GetJobForProcessedEventParams{
			Topic:   topic,
			EventID: eventID,
		})
		if lookupErr != nil {
			return domain.Job{}, fmt.Errorf("create job from event: load duplicate job: %w", lookupErr)
		}
		return jobFromRecord(existing), nil
	}
	if err != nil {
		return domain.Job{}, fmt.Errorf("create job from event: record processed event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Job{}, fmt.Errorf("create job from event: commit transaction: %w", err)
	}
	finished = true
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
	var records []db.Job
	var err error
	if statusFilter == nil {
		records, err = r.queries.Listjobs(ctx)
	} else {
		records, err = r.queries.ListJobsByStatus(ctx, *statusFilter)
	}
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
	jobID, err := ScanJobID(id)
	if err != nil {
		return domain.Job{}, err
	}

	// Complete the job and release all of its active assignments and technicians
	// in one transaction. The row lock serializes duplicate completion requests.
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Job{}, fmt.Errorf("complete job: begin transaction: %w", err)
	}
	finished := false
	defer func() {
		if !finished {
			_ = tx.Rollback(context.Background())
		}
	}()
	queries := r.queries.WithTx(tx)

	current, err := queries.LockJobForCompletion(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, fmt.Errorf("complete job: lock job: %w", err)
	}
	if current.Status != domain.StatusInProgress {
		return domain.Job{}, domain.ErrJobNotFound
	}

	completed, err := queries.CompleteJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, fmt.Errorf("complete job: mark completed: %w", err)
	}

	technicianIDs, err := queries.ReleaseJobAssignments(ctx, jobID)
	if err != nil {
		return domain.Job{}, fmt.Errorf("complete job: release assignments: %w", err)
	}
	for _, technicianID := range technicianIDs {
		updated, err := queries.ReleaseTechnicianAfterCompletion(ctx, technicianID)
		if err != nil {
			return domain.Job{}, fmt.Errorf("complete job: release technician %s: %w", technicianID.String(), err)
		}
		if updated != 1 {
			return domain.Job{}, fmt.Errorf("complete job: technician %s was not busy when its assignment was released", technicianID.String())
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Job{}, fmt.Errorf("complete job: commit transaction: %w", err)
	}
	finished = true
	return jobFromRecord(completed), nil
}

// ScanJobID converts a string UUID into a pgtype.UUID, returning a domain error for malformed IDs.
func ScanJobID(id string) (pgtype.UUID, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: %v", domain.ErrInvalidJobID, err)
	}
	return uuid, nil
}
