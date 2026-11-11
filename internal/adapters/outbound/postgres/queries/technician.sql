-- name: RegisterTechnician :one
INSERT INTO technicians (name, latitude, longitude, status, accepting_jobs)
VALUES (sqlc.arg(name), sqlc.arg(latitude), sqlc.arg(longitude), 'AVAILABLE', TRUE)
RETURNING id, name, latitude, longitude, status, accepting_jobs, created_at, updated_at;

-- name: UpdateTechnicianAvailability :one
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
