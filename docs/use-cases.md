# Technical Dispatch — Use Cases

## 1. Overview

**Technical Dispatch** is a concurrent technician-assignment backend developed in Go. Technicians register their location and availability; jobs request a number of technicians at a given location. The assignment engine selects the closest available technicians and processes multiple jobs concurrently.

### Technology and responsibilities

- **Go:** HTTP API, goroutines, buffered channels, worker pool, fan-out/fan-in, cancellation and graceful shutdown.
- **PostgreSQL:** source of truth for technicians, jobs, active assignments and history; transactional concurrency control.
- **Kafka:** external events for unexpected technician unavailability and jobs created by other systems.
- **Python simulator:** separate tool to exercise the HTTP API, publish Kafka events and measure concurrent behaviour.

### Scope and decisions

- No technician specialities, experience levels, service radii, job priorities or frontend in the initial scope.
- A job specifies **latitude**, **longitude** and the **number of technicians required**.
- Technicians have **latitude**, **longitude** and an availability state.
- Selection prioritises **available technicians closest to the job**, measured by straight-line (Haversine) distance, with technician ID as the deterministic tie-breaker.
- Assignment is **all or nothing**: a job receives every required technician or stays pending.
- A technician may have **at most one active assignment**.
- PostgreSQL is the shared state. No in-memory replica of technician availability is maintained.
- Channels carry transient work notifications; PostgreSQL retains durable work state and supports recovery after restart.

## 2. Status model

### Technician

- `AVAILABLE`: accepts new assignments and is not assigned to an active job.
- `BUSY`: currently has an active assignment.
- `UNAVAILABLE`: not accepting new assignments.

**Important:** a technician can request not to accept new work while busy. The implementation must preserve that preference (for example, with a separate `accepting_jobs` field) so completing the current job does not automatically make them available. An unexpected Kafka breakdown also makes them unavailable and may trigger reassignment.

### Job

`PENDING → ASSIGNED → IN_PROGRESS → COMPLETED`

A job may transition to `CANCELLED` where cancellation is allowed. If an assigned technician becomes unavailable unexpectedly, the affected job enters a state requiring reassignment; the existing assignment history is preserved. Reassignment of an already started job must follow explicit rules rather than silently restarting it.

## 3. UC01 — Technician Management

**Goal:** register technicians and manage their location and willingness to accept work.

| ID | Use case | Behaviour |
|---|---|---|
| UC01.1 | Register Technician | Register a technician with a name and coordinates. New technicians may initially accept assignments. |
| UC01.2 | Update Location | Update a technician's latitude and longitude as they move. Future assignments use the latest committed location. |
| UC01.3 | Update Availability | Allow a technician to accept or stop accepting new jobs. This must not silently cancel an ongoing assignment. |
| UC01.4 | List Technicians | List technicians and filter by availability/status; no pagination in the first version. |

**Rules:** coordinates must be valid; a technician cannot be assigned to two active jobs; records and historical relationships are retained rather than physically deleted. Registration and renewed availability can notify the assignment engine to retry pending jobs.

## 4. UC02 — Job Management

**Goal:** create, inspect and manage the lifecycle of jobs.

| ID | Use case | Behaviour |
|---|---|---|
| UC02.1 | Create Job | Create a job with location and required technician count; persist it as `PENDING` before notifying the dispatcher. |
| UC02.2 | Get / List Jobs | Retrieve a job and its assigned technicians; list jobs with optional status filtering, without initial pagination. |
| UC02.3 | Cancel Job | Cancel an eligible job and release its assignments atomically while retaining history. |
| UC02.4 | Start Job | Move a fully assigned job from `ASSIGNED` to `IN_PROGRESS`. |
| UC02.5 | Complete Job | Move a started job to `COMPLETED`, close its assignments and release technicians who accept new work. |

**Rules:** `required_technicians >= 1`; no specialty or priority. Invalid status transitions must be rejected. Start, completion and cancellation will be triggered through HTTP by the Python simulator. Completing or cancelling work can trigger retries of pending jobs.

## 5. UC03 — Concurrent Assignment Engine

**Goal:** assign eligible technicians to jobs safely, then coordinate concurrent job processing and recovery.

| ID | Use case | Behaviour |
|---|---|---|
| UC03.1 | Assign Technicians | In a PostgreSQL transaction, select and lock the closest eligible available technicians, create assignment records, update technician and job states, and commit all changes atomically. |
| UC03.2 | Concurrent Dispatch | Process multiple jobs concurrently using goroutines, channels, and a configurable worker pool. Coordinate when and how jobs are processed; technician selection and reservation belong to UC03.1. |
| UC03.3 | Recover Pending Jobs | Retry pending jobs after relevant availability notifications and periodically scan for pending work, so correctness does not depend on transient notifications. |
| UC03.4 | Reassign Technicians | On an unexpected technician breakdown, preserve assignment history and find suitable replacement technicians without creating conflicting assignments. |

### UC03.1 assignment rules

This use case uses PostgreSQL transactions and row-level locks for concurrency control; it does not implement Go goroutines, channels, or a worker pool.

1. Read the job's current state and ensure a concurrent worker is not already processing the same attempt.
2. Find available technicians by straight-line distance to the job (Haversine), with a deterministic tie-breaker.
3. Lock candidate technician rows with `SELECT ... FOR UPDATE SKIP LOCKED` **inside a transaction** to prevent simultaneous reservations of the same technician. Locked candidates are skipped, so the selected set is the closest currently unlocked set, not necessarily the globally closest set.
4. If fewer than the required number can be reserved, roll back and leave the job `PENDING`. A skipped locked row does not prove that no suitable technician exists.
5. If enough candidates exist, persist all assignment rows and technician/job state changes **in the same transaction**, then commit.
6. Enforce the one-active-job-per-technician invariant in the database (not only in Go logic).

### UC03.2 concurrency mechanisms

- Goroutines + worker pool: concurrent job processing with a configurable maximum.
- Buffered channels: bounded, transient queues of job IDs and results.
- Fan-out: multiple workers receive from the jobs channel.
- Fan-in: worker results converge into a common results channel.
- `select` / `context.Context`: cancellation, shutdown and timed operations.
- `sync.WaitGroup`: wait for active workers on shutdown.
- Backpressure: bounded queues and controlled database concurrency.
- Recovery: pending or interrupted jobs are rediscovered in PostgreSQL after restart; do not rely on channels for durable messaging.

The transaction should be kept short: no long-running external work while technician rows are locked. Distances are geographical approximations, **not travel times**.

## 6. UC04 — Kafka Event Processing

**Goal:** process external events asynchronously by reusing application use cases.

| ID | Event / use case | Behaviour |
|---|---|---|
| UC04.1 | Technician Breakdown (`technician.unavailable`) | Consume the event from `technician.events` and invoke `MarkUnavailable`; if the technician has an active assignment, record the interruption and return the job to pending. |
| UC04.2 | External Job Created (`job.created`) | Create a job from an external system and submit it to the same assignment flow as an HTTP-created job. |

**Topics:** `KAFKA_TECHNICIAN_TOPIC` (configured as `technician.events`) and `KAFKA_JOB_TOPIC` (configured as `job.events`). Each topic carries its event type in the envelope.

UC04.1 uses this envelope:

```json
{
  "eventId": "evt-001",
  "eventType": "technician.unavailable",
  "occurredAt": "2026-11-20T18:30:00Z",
  "data": {
    "technicianId": "550e8400-e29b-41d4-a716-446655440000"
  }
}
```

**Rules:** `eventId` is a non-empty producer identifier, `occurredAt` is RFC3339, and `technicianId` is a UUID. UC04.1 reuses the idempotency of `MarkUnavailable`; it does not add a separate processed-event marker or change UC03. Ignore and commit other event types. Log and commit malformed or permanently invalid events. Commit a valid event only after `MarkUnavailable` succeeds. Retry temporary processing and commit errors with bounded exponential backoff, keeping the current message in hand so later messages are not processed first. Process one message at a time.

UC04.2 uses this envelope on `KAFKA_JOB_TOPIC`:

```json
{
  "eventId": "evt-002",
  "eventType": "job.created",
  "occurredAt": "2026-11-20T18:30:00Z",
  "data": {
    "latitude": 40.4168,
    "longitude": -3.7038,
    "requiredTechnicians": 2
  }
}
```

`eventId` must be non-empty and no longer than 255 characters. Job fields follow UC02 validation. Create the job and its `(topic, eventId)` processed-event record in one PostgreSQL transaction. On redelivery, return the job already associated with that event and resubmit its ID to the dispatcher before committing the Kafka offset. Other event types are ignored and committed; malformed or permanently invalid events are logged and committed. Temporary processing and commit errors retry the current message with bounded exponential backoff.

## 7. UC05 — Assignment Queries

**Goal:** inspect assignment records, including active reservations and assignment history, through a read-only HTTP endpoint.

| ID | Use case | Behaviour |
|---|---|---|
| UC05.1 | List All Assignments | `GET /assignments` returns active and historical assignment records. |
| UC05.2 | List Active Assignments | `GET /assignments?active=true` returns assignments that have not been released. |
| UC05.3 | List Historical Assignments | `GET /assignments?active=false` returns released assignments. |
| UC05.4 | List Assignments by Job | `GET /assignments?job_id=UUID` returns assignments associated with the specified job. |
| UC05.5 | List Assignments by Technician | `GET /assignments?technician_id=UUID` returns assignments associated with the specified technician. |
| UC05.6 | List Assignments by Release Reason | `GET /assignments?release_reason=INTERRUPTED` returns released assignments with the specified reason. |

**Rules:** all four query parameters (`active`, `job_id`, `technician_id`, and `release_reason`) are optional and combine with AND. With no filters, return all assignments. Return `200 OK` with `{"assignments":[]}` when there are no matches. Return `400 Bad Request` for an invalid UUID, boolean, or release reason. Order results by `assigned_at DESC, id DESC`. The first version has no pagination and needs no joins. This use case is read-only: it does not change entity state or interact with the dispatcher. Combining `active=true` with `release_reason=INTERRUPTED` returns an empty list.

## 8. Python simulator (separate from backend use cases)

The simulator will be a separate Python application similar to the one used for the banking project. It will:

1. Register technicians through HTTP.
2. Move technicians by updating their coordinates and toggle availability.
3. Create many jobs concurrently.
4. Publish Kafka breakdown and external-job events while assignments are running.
5. Start, complete and cancel jobs through HTTP.
6. Verify that no technician has two active assignments and that every assigned job has its required count.
7. Redeliver Kafka events to test idempotency.
8. Restart the backend and verify pending-work recovery.
9. Compare throughput and latency with different worker counts.

## 9. Implementation sequence

1. **Project setup:** Go module, folders, PostgreSQL, migrations, pgx/sqlc and basic HTTP server.
2. **UC01:** technician registration, location, availability and listing.
3. **UC02:** creation, retrieval, cancellation, start and completion of jobs.
4. **UC03.1:** implement transactional technician selection and assignment.
5. **UC03.2:** implement concurrent dispatch with goroutines, channels, and a worker pool.
6. **UC03.3:** implement availability-triggered retries and periodic recovery of pending jobs.
7. **UC03.4:** implement technician reassignment after unexpected breakdowns.
8. **UC04:** Kafka consumers and event idempotency.
9. **UC05:** read-only assignment listing and optional filters.
10. **Simulator and integration tests:** high-concurrency scenarios, recovery and performance measurements.

## 10. Use-case count

| Group | Count |
|---|---:|
| UC01 — Technician Management | 4 |
| UC02 — Job Management | 5 |
| UC03 — Concurrent Assignment Engine | 4 |
| UC04 — Kafka Event Processing | 2 |
| UC05 — Assignment Queries | 6 |
| **Total** | **21** |

**Out of scope for this version:** authentication, frontend, geographic service radius, skills/specialisations, job priority, route planning and distributed multi-instance scheduling.
