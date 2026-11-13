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
