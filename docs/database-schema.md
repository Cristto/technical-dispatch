# Technical Dispatch — Database Schema

## 1. Purpose

This document defines the PostgreSQL data model for **Technical Dispatch**, based on `docs/use-cases.md`. PostgreSQL is the source of truth for technicians, jobs, assignments, and processed Kafka events. The Go dispatcher uses transient notifications; it does not store authoritative availability or pending work in memory.

The schema is implemented incrementally through SQL migrations managed by **Dbmate**:

1. **UC01:** `technicians`
2. **UC02:** `jobs`
3. **UC03:** `assignments`, concurrency constraints, and assignment-related indexes
4. **UC04:** `processed_events` and Kafka idempotency

## 2. Entity relationship diagram

```mermaid
erDiagram
    TECHNICIANS ||--o{ ASSIGNMENTS : receives
    JOBS ||--o{ ASSIGNMENTS : requires

    TECHNICIANS {
        uuid id PK
        varchar name
        double latitude
        double longitude
        varchar status
        boolean accepting_jobs
        timestamptz created_at
        timestamptz updated_at
    }
    JOBS {
        uuid id PK
        double latitude
        double longitude
        integer required_technicians
        varchar status
        timestamptz created_at
        timestamptz updated_at
        timestamptz started_at
        timestamptz completed_at
        timestamptz cancelled_at
    }
    ASSIGNMENTS {
        uuid id PK
        uuid job_id FK
        uuid technician_id FK
        timestamptz assigned_at
        timestamptz released_at
        varchar release_reason
    }
    PROCESSED_EVENTS {
        uuid event_id PK
        varchar topic
        timestamptz processed_at
    }
```

`processed_events` is independent of the domain relationships: it tracks Kafka message processing, not a permanent foreign key to a particular technician or job. Jobs and technicians form a **many-to-many historical relationship** through `assignments`. A technician may have **at most one active assignment** at a time.

## 3. Tables

### 3.1 `technicians` — UC01

Stores technicians' locations, current operational states, and preferences about receiving future work.

| Column | PostgreSQL type | Constraints / default | Purpose |
|---|---|---|---|
| `id` | `UUID` | PK, `DEFAULT gen_random_uuid()` | Technician identifier |
| `name` | `VARCHAR(150)` | NOT NULL, nonblank | Technician name |
| `latitude` | `DOUBLE PRECISION` | NOT NULL, -90 to 90 | Latest committed latitude |
| `longitude` | `DOUBLE PRECISION` | NOT NULL, -180 to 180 | Latest committed longitude |
| `status` | `VARCHAR(20)` | NOT NULL, `DEFAULT 'AVAILABLE'` | `AVAILABLE`, `BUSY`, `UNAVAILABLE` |
| `accepting_jobs` | `BOOLEAN` | NOT NULL, `DEFAULT TRUE` | Preference about accepting future jobs |
| `created_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Registration time |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Last modification time |

**State rules**

- `AVAILABLE`: no active assignment, accepting new work.
- `BUSY`: active assignment; `accepting_jobs` may be true or false.
- `UNAVAILABLE`: not eligible for dispatch (e.g. opted out or an unexpected breakdown).
- Changing `accepting_jobs` while `BUSY` does not terminate an ongoing assignment. On normal job completion, a technician becomes `AVAILABLE` only if `accepting_jobs = TRUE`; otherwise `UNAVAILABLE`.
- A Kafka breakdown makes the technician `UNAVAILABLE` and interrupts its active assignment, if any, in one transaction. Recovery to `AVAILABLE` requires an explicit availability update; simply completing a job must never reverse a breakdown.
- The status/preference pair is **not** sufficient by itself to distinguish a voluntary opt-out from a breakdown. If automatic breakdown recovery is later required, introduce a separate operational/block reason instead of inferring it from `accepting_jobs`.
- No physical deletion: historical assignments retain their foreign keys.

**Constraints:** `CHECK (length(btrim(name)) > 0)`, coordinate-range checks, status-enumeration check. Enforce matching status and active-assignment conditions through transactional application logic and the active-assignment index (not with an invalid cross-table `CHECK`).

### 3.2 `jobs` — UC02

Stores jobs created via HTTP or Kafka, including their required staffing and lifecycle.

| Column | PostgreSQL type | Constraints / default | Purpose |
|---|---|---|---|
| `id` | `UUID` | PK, `DEFAULT gen_random_uuid()` | Job identifier |
| `latitude` | `DOUBLE PRECISION` | NOT NULL, -90 to 90 | Job latitude |
| `longitude` | `DOUBLE PRECISION` | NOT NULL, -180 to 180 | Job longitude |
| `required_technicians` | `INTEGER` | NOT NULL, `CHECK (required_technicians >= 1)` | Number of technicians needed |
| `status` | `VARCHAR(30)` | NOT NULL, `DEFAULT 'PENDING'` | Job state |
| `created_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Creation time |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Last modification time |
| `started_at` | `TIMESTAMPTZ` | NULL | Start timestamp |
| `completed_at` | `TIMESTAMPTZ` | NULL | Completion timestamp |
| `cancelled_at` | `TIMESTAMPTZ` | NULL | Cancellation timestamp |

**Status values:** `PENDING`, `ASSIGNED`, `IN_PROGRESS`, `REASSIGNMENT_REQUIRED`, `COMPLETED`, `CANCELLED`.

Normal progression: `PENDING → ASSIGNED → IN_PROGRESS → COMPLETED`; cancellation is allowed only from eligible nonterminal states according to the use case. `REASSIGNMENT_REQUIRED` is an **explicit proposed extension** to cover a breakdown during an already-started job: it must not silently restart or reassign the job. The application must define the subsequent operator/action workflow before automating transitions out of it.

**All-or-nothing:** a `PENDING` job only changes to `ASSIGNED` when all `required_technicians` have been reserved atomically. If there are too few eligible technicians, no partial reservations persist.

### 3.3 `assignments` — UC03

Records every technician-to-job assignment attempt that was successfully committed, retaining the historical record after release or interruption.

| Column | PostgreSQL type | Constraints / default | Purpose |
|---|---|---|---|
| `id` | `UUID` | PK, `DEFAULT gen_random_uuid()` | Assignment identifier |
| `job_id` | `UUID` | NOT NULL, FK → `jobs(id)` | Assigned job |
| `technician_id` | `UUID` | NOT NULL, FK → `technicians(id)` | Assigned technician |
| `assigned_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Time of reservation |
| `released_at` | `TIMESTAMPTZ` | NULL | NULL means active; non-NULL means historical |
| `release_reason` | `VARCHAR(30)` | NULL | Why an assignment ended |

Suggested `release_reason` values: `COMPLETED`, `CANCELLED`, `INTERRUPTED`, `REASSIGNED` (nullable while active). Check that `released_at` and `release_reason` are either both null or both non-null, and that `released_at >= assigned_at`.

**Critical database constraint:**

```sql
CREATE UNIQUE INDEX uq_assignments_active_technician
ON assignments (technician_id)
WHERE released_at IS NULL;
```

This prevents one technician from having two simultaneously active assignments **even if two workers race**. Also create:

```sql
CREATE INDEX idx_assignments_job_active
ON assignments (job_id)
WHERE released_at IS NULL;

CREATE INDEX idx_assignments_job_history
ON assignments (job_id, assigned_at DESC);
```

**Breakdown and reassignment policy (initial design):**

- If a technician breaks down while the job is `ASSIGNED` but not started: end the affected assignment and the other provisional assignments, retain their history, return the job to `PENDING`, and retry the **full set**. This preserves all-or-nothing semantics.
- If the job is already `IN_PROGRESS`: mark the failed technician's assignment `INTERRUPTED` and set the job to `REASSIGNMENT_REQUIRED`. Preserve the other technicians' active assignments; do **not** reassign or restart automatically until explicit rules for in-progress work are implemented.
- Cancellation/completion closes relevant active assignment rows and updates eligible technicians atomically.

No cascade delete on the foreign keys: preserve historical relationships.

### 3.4 `processed_events` — UC04

Provides Kafka consumer idempotency. Each consumed event has a unique identifier supplied by the event producer.

| Column | PostgreSQL type | Constraints / default | Purpose |
|---|---|---|---|
| `event_id` | `UUID` | PK | Unique Kafka event ID |
| `topic` | `VARCHAR(150)` | NOT NULL | Source topic |
| `processed_at` | `TIMESTAMPTZ` | NOT NULL, `DEFAULT NOW()` | Successful processing time |

**Rules**

- UC04.1 does not require a `processed_events` marker: it delegates duplicate safety to the idempotent `MarkUnavailable` operation. Events whose application operation is not intrinsically idempotent (including the planned `job.created` event) must insert the `event_id` marker and change domain state in **the same PostgreSQL transaction**.
- An existing `event_id` means the event has already been handled; do not repeat its effects.
- Commit/acknowledge an event offset only after its application operation succeeds (including a successfully detected duplicate).
- If event IDs are globally unique, `event_id` is sufficient as the primary key. If uniqueness is only guaranteed per producer/topic, change this to a composite key such as `(topic, event_id)`.
- An external job event must create its job exactly once even after Kafka redelivery.

## 4. Relationships and integrity

| Relationship | Cardinality | Enforcement |
|---|---|---|
| Technician → Assignments | 1:N historically | `assignments.technician_id` FK |
| Job → Assignments | 1:N historically | `assignments.job_id` FK |
| Technician → Active assignments | 1:0..1 | Unique partial index on `technician_id WHERE released_at IS NULL` |
| Job → Active assignments | 1:0..N | Application transaction ensures exact required count when assigned |
| Processed event → Domain entities | No required FK | Consumer application transaction ties event processing to state changes |

An assignment belongs to **one** technician and **one** job. A technician can participate in many jobs over time, and a job can involve multiple technicians and multiple recorded assignment rounds.

## 5. Additional indexes

Introduce indexes when their queries arrive; keep the first migration focused on UC01.

```sql
-- UC01: technician listings/filtering and eligibility
CREATE INDEX idx_technicians_status_accepting
ON technicians (status, accepting_jobs);

-- UC02/UC03: retry and recovery scans
CREATE INDEX idx_jobs_status_created
ON jobs (status, created_at, id);
```

Coordinates use `DOUBLE PRECISION` and the **Haversine** formula for straight-line distance. Initially calculate/rank candidates using SQL inside the selection query, with `technician.id` as the deterministic tie-breaker; do not add PostGIS or geographic-radius fields without a new requirement. Validate coordinates in both Go and PostgreSQL. For SQL numeric calculations ensure candidate selection excludes invalid floating-point values (notably `NaN`).

## 6. Transaction boundaries and concurrency

1. Persist a newly created job with `PENDING` before placing its ID on a transient Go channel.
2. Lock the job row to prevent two workers processing the same job concurrently.
3. In a short transaction, select eligible technicians ordered by Haversine distance and technician ID, locking selected rows with `FOR UPDATE SKIP LOCKED`. A closer locked technician may be skipped in favour of a farther unlocked technician.
4. If fewer than the required number are secured, roll back; a skipped locked row may become available on a later retry.
5. Otherwise insert **all** assignments, mark selected technicians `BUSY`, mark the job `ASSIGNED`, and commit together.
6. Recheck pending jobs after relevant availability changes and on periodic recovery scans. A buffered channel is only an optimization, **not** the durable queue.
7. Keep external calls and Kafka publication outside row-lock transactions unless protected by an explicit transactional messaging design.

The assignment policy accepts `SKIP LOCKED` semantics: when a nearer technician is locked, assignment may use a farther unlocked technician to avoid waiting on that row.

## 7. Migration plan

| Migration | When | Contents |
|---|---|---|
| `create_technicians` | UC01 | `technicians` table, validations, relevant indexes |
| `create_jobs` | UC02 | `jobs` table, state checks, retry index |
| `create_assignments` | UC03 | FKs, history fields, partial unique constraint and history indexes |
| `create_processed_events` | UC04 | Kafka idempotency table |

Using Dbmate:

```powershell
dbmate new create_technicians
# Edit the generated -- migrate:up and -- migrate:down sections
dbmate up
dbmate status
```

This document defines the **target schema**, not an instruction to create all tables during UC01. Each use case introduces only the migration it needs.

## 8. Open design decisions

- **Started-job interruption:** The documentation deliberately prevents automatic reassignment of `IN_PROGRESS` work. Define who may authorize continuation and which status transitions are valid before implementing that flow.
- **Status semantics:** `status` tracks current dispatch eligibility/assignment state, while `accepting_jobs` preserves technician preference. If forced downtime and voluntary unavailability need distinct recovery rules, add a dedicated reason or health state.
- **Audit detail:** Assignment timestamps and release reasons provide basic history; an event log is not required by the current use cases.

## 9. Out of scope

No authentication, users, specialties, geographic radius, priorities, routing, billing, frontend, or distributed multi-instance scheduling. No table is needed for the transient Go work queue or Python simulator.
