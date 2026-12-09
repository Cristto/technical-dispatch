-- name: CreateJob :one
INSERT INTO jobs (latitude, longitude, required_technicians, status)
VALUES (sqlc.arg(latitude), sqlc.arg(longitude), sqlc.arg(required_technicians), 'PENDING')
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;

-- name: RecordProcessedJobEvent :one
INSERT INTO processed_events (topic, event_id, job_id)
VALUES (sqlc.arg(topic), sqlc.arg(event_id), sqlc.arg(job_id))
ON CONFLICT (topic, event_id) DO NOTHING
RETURNING job_id;

-- name: GetJobForProcessedEvent :one
SELECT j.id, j.latitude, j.longitude, j.required_technicians, j.status,
       j.created_at, j.updated_at, j.started_at, j.completed_at, j.cancelled_at
FROM jobs AS j
JOIN processed_events AS e ON e.job_id = j.id
WHERE e.topic = sqlc.arg(topic)
  AND e.event_id = sqlc.arg(event_id);

-- name: GetJob :one
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE id = $1;

-- name: Listjobs :many
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
ORDER BY created_at DESC, id ASC;

-- name: ListJobsByStatus :many
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE status = $1::varchar
ORDER BY created_at DESC, id ASC;

-- Return one bounded page of pending jobs. The tuple cursor matches the stable
-- ordering, letting UC03.3 rotate across old pending rows without changing job state.
-- name: ListPendingJobsAfterCursor :many
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE status = 'PENDING'
  AND (
    NOT sqlc.arg(has_cursor)::boolean
    OR (created_at, id) > (sqlc.arg(cursor_created_at)::timestamptz, sqlc.arg(cursor_id)::uuid)
  )
ORDER BY created_at ASC, id ASC
LIMIT sqlc.arg(batch_size)::integer;

-- name: CancelJob :one
UPDATE jobs
SET status = 'CANCELLED',
    cancelled_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND status IN ('PENDING', 'ASSIGNED', 'IN_PROGRESS')
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;

-- name: StartJob :one
UPDATE jobs
SET status = 'IN_PROGRESS',
    started_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND status = 'ASSIGNED'
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;

-- Completion is composed from these queries inside one repository transaction:
-- lock and validate the job, mark it completed, then release its active reservations.
-- name: LockJobForCompletion :one
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE id = sqlc.arg(job_id)
FOR UPDATE;

-- name: CompleteJob :one
UPDATE jobs
SET status = 'COMPLETED',
    completed_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(job_id)
  AND status = 'IN_PROGRESS'
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;

-- name: ReleaseJobAssignments :many
UPDATE assignments
SET released_at = NOW(),
    release_reason = 'COMPLETED'
WHERE job_id = sqlc.arg(job_id)
  AND released_at IS NULL
RETURNING technician_id;

-- name: ReleaseTechnicianAfterCompletion :execrows
UPDATE technicians
SET status = CASE WHEN accepting_jobs THEN 'AVAILABLE' ELSE 'UNAVAILABLE' END,
    updated_at = NOW()
WHERE id = sqlc.arg(technician_id)
  AND status = 'BUSY';

-- name: LockJobForAssignment :one
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE id = sqlc.arg(job_id)
FOR UPDATE;

-- name: CountActiveJobAssignments :one
SELECT count(*)::bigint
FROM assignments
WHERE job_id = sqlc.arg(job_id)
  AND released_at IS NULL;

-- name: LockEligibleTechniciansForJob :many
SELECT t.id
FROM technicians AS t
WHERE t.status = 'AVAILABLE'
  AND t.accepting_jobs = TRUE
ORDER BY
  2 * ASIN(SQRT(LEAST(
    1::double precision,
    POWER(SIN(RADIANS(t.latitude - sqlc.arg(latitude)) / 2), 2)
      + COS(RADIANS(sqlc.arg(latitude)))
      * COS(RADIANS(t.latitude))
      * POWER(SIN(RADIANS(t.longitude - sqlc.arg(longitude)) / 2), 2)
  ))) ASC,
  t.id ASC
LIMIT sqlc.arg(technicians_needed)
FOR UPDATE OF t SKIP LOCKED;

-- name: CreateAssignment :exec
INSERT INTO assignments (job_id, technician_id)
VALUES (sqlc.arg(job_id), sqlc.arg(technician_id));

-- name: MarkTechnicianBusy :execrows
UPDATE technicians
SET status = 'BUSY',
    updated_at = NOW()
WHERE id = sqlc.arg(technician_id)
  AND status = 'AVAILABLE'
  AND accepting_jobs = TRUE;

-- name: MarkJobAssigned :one
UPDATE jobs
SET status = 'ASSIGNED',
    updated_at = NOW()
WHERE id = sqlc.arg(job_id)
  AND status = 'PENDING'
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;
