-- name: CreateJob :one
INSERT INTO jobs (latitude, longitude, required_technicians, status)
VALUES (sqlc.arg(latitude), sqlc.arg(longitude), sqlc.arg(required_technicians), 'PENDING')
RETURNING id, latitude, longitude, required_technicians, status, created_at, updated_at, started_at, completed_at, cancelled_at;
