---
author: Cristo
branch: feature/list-assignments
status: in-progress
---
# List assignments

## Intent
Expose assignment records through a read-only HTTP endpoint so clients can inspect active and historical technician allocations.

## Scope
Add `GET /assignments` with optional AND-combined `active`, `job_id`, `technician_id`, and `release_reason` filters. Return `{"assignments":[]}` for no matches, reject invalid filters with 400, and order by `assigned_at DESC, id DESC`. Do not add pagination, joins, state changes, or dispatcher behavior.

## Checklist
- [x] Add a sqlc query and generate its Go method; evidence: generated query and params exist.
- [x] Add the application listing contract and PostgreSQL mapping; evidence: `go build ./...` succeeds.
- [x] Add HTTP validation, response mapping, and route registration; evidence: `go build ./...` succeeds and `GET /assignments` is registered.
- [x] Verify the project; evidence: `go build ./...` and `go test ./...` both succeed.
- [x] Add a Bruno UC05 collection; evidence: collection contains all six documented queries, combined and incompatible filters, and invalid boolean, UUID, and reason requests.

## Evidence
- Current branch is `feature/list-assignments` and the working tree was clean before this feature.
- Assignment schema already stores `assigned_at`, `released_at`, and constrained `release_reason` values.
- `sqlc generate` completed successfully.
- `go build ./...` completed successfully.
- `go test ./...` completed successfully for all packages.
- `rsc risk` classified the code changes as tier 1; the fresh-context review approved with no confirmed defects.
- `bruno/UC05 - Assignments` contains requests for the six query forms, filter combinations, and invalid-filter responses.

## Next
Run the UC05 Bruno collection against a local API and inspect the responses.
