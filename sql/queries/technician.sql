-- name: RegisterTechnician :one
INSERT INTO technicians (name, latitude, longitude, status, accepting_jobs)
VALUES (sqlc.arg(name), sqlc.arg(latitude), sqlc.arg(longitude), 'AVAILABLE', TRUE)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;

-- name: ListTechnicians :many
SELECT id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at
FROM technicians
WHERE (sqlc.narg(status_filter)::varchar IS NULL OR status = UPPER(sqlc.narg(status_filter)::varchar))
  AND (sqlc.narg(accepting_jobs_filter)::boolean IS NULL OR accepting_jobs = sqlc.narg(accepting_jobs_filter)::boolean)
ORDER BY created_at DESC, id ASC;

-- name: UpdateTechnicianAvailability :one
-- Keep BUSY unchanged: availability controls future assignments and must not alter active work.
UPDATE technicians
SET accepting_jobs = sqlc.arg(accepting_jobs),
    status = CASE
        WHEN status = 'BUSY' THEN status
        WHEN sqlc.arg(accepting_jobs) THEN 'AVAILABLE'
        ELSE 'UNAVAILABLE'
    END,
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;

-- name: UpdateTechnicianLocation :one
UPDATE technicians
SET latitude = sqlc.arg(latitude),
    longitude = sqlc.arg(longitude),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;

-- Lock jobs before locking the technician to match job completion's lock order.
-- A follow-up active-assignment read detects assignments committed while this
-- query waited, allowing the repository to retry with their jobs locked.
-- name: LockJobsForTechnicianOutage :many
SELECT j.id
FROM jobs AS j
WHERE EXISTS (
    SELECT 1
    FROM assignments AS a
    WHERE a.job_id = j.id
      AND a.technician_id = sqlc.arg(technician_id)
      AND a.released_at IS NULL
)
ORDER BY j.id
FOR UPDATE OF j;

-- name: ListActiveAssignmentJobIDsForTechnician :many
SELECT job_id
FROM assignments
WHERE technician_id = sqlc.arg(technician_id)
  AND released_at IS NULL
ORDER BY job_id;

-- name: LockTechnicianForOutage :one
SELECT id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at
FROM technicians
WHERE id = sqlc.arg(technician_id)
FOR UPDATE;

-- name: MarkTechnicianUnavailable :one
UPDATE technicians
SET status = 'UNAVAILABLE',
    accepting_jobs = FALSE,
    updated_at = NOW()
WHERE id = sqlc.arg(technician_id)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;

-- name: ReleaseTechnicianAssignments :many
UPDATE assignments
SET released_at = NOW(),
    release_reason = 'INTERRUPTED'
WHERE technician_id = sqlc.arg(technician_id)
  AND released_at IS NULL
RETURNING job_id;

-- name: ReopenJobAfterTechnicianOutage :execrows
UPDATE jobs
SET status = 'PENDING',
    updated_at = NOW()
WHERE id = sqlc.arg(job_id)
  AND status NOT IN ('COMPLETED', 'CANCELLED');
