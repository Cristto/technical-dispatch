-- name: ListAssignments :many
SELECT id, job_id, technician_id, assigned_at, released_at, release_reason
FROM assignments
WHERE (sqlc.narg(active)::boolean IS NULL OR (released_at IS NULL) = sqlc.narg(active)::boolean)
  AND (sqlc.narg(job_id)::uuid IS NULL OR job_id = sqlc.narg(job_id)::uuid)
  AND (sqlc.narg(technician_id)::uuid IS NULL OR technician_id = sqlc.narg(technician_id)::uuid)
  AND (sqlc.narg(release_reason)::varchar IS NULL OR release_reason = sqlc.narg(release_reason)::varchar)
ORDER BY assigned_at DESC, id DESC;
