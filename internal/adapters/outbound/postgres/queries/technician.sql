-- name: RegisterTechnician :one
INSERT INTO technicians (name, latitude, longitude, status, accepting_jobs)
VALUES (sqlc.arg(name), sqlc.arg(latitude), sqlc.arg(longitude), 'AVAILABLE', TRUE)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;
