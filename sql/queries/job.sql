-- name: CreateJob :one
INSERT INTO jobs (latitude, longitude, required_technicians, status)
VALUES (sqlc.arg(latitude), sqlc.arg(longitude), sqlc.arg(required_technicians), 'PENDING')
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;

-- name: GetJob :one
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE id = $1;

-- name: ListJobs :many
SELECT id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at
FROM jobs
WHERE ($1::varchar IS NULL OR status = $1::varchar)
ORDER BY created_at DESC, id ASC;
