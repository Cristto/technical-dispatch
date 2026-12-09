---
author: Cristo
branch: refactor/monorepo
status: done
---
# Split job listing queries

## Intent
Use separate generated PostgreSQL methods for listing all jobs and listing jobs by status.

## Scope
Replace the optional-status `ListJobs` query with `Listjobs` and `ListJobsByStatus`. Update the PostgreSQL repository to choose the unfiltered query when no status is supplied and the status query otherwise.

## Checklist
- [x] Define both SQL queries; evidence: `backend/sql/queries/job.sql` has distinct unfiltered and status-filtered queries.
- [x] Regenerate sqlc code; evidence: generated methods `Listjobs` and `ListJobsByStatus` exist in `backend/internal/infrastructure/postgres/generated/job.sql.go`.
- [x] Route repository calls based on the optional status; evidence: `JobRepository.List` uses the corresponding generated method.

## Evidence
- `sqlc generate` completed successfully.
- `go build ./...` completed successfully from `backend/`.
- Tests were not run.

## Next
No further implementation work.
