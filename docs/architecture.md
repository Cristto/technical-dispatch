# Package architecture

The backend is a modular monolith organized around Clean Architecture. Dependencies
point inward: interface adapters call application use cases, application code depends
on domain types, and the domain remains independent of all other layers.

```text
cmd/api
  -> infrastructure + interfaceadapters
  -> interfaceadapters/controller/http -> application/technician -> domain/technician
  -> interfaceadapters/persistence/postgres -> application/technician + infrastructure/postgres/generated
```

## Package responsibilities

- `internal/domain/{technician,job,assignment}`: business entities, value objects,
  states, and validation rules. Domain packages have no application, transport, or
  infrastructure dependencies.
- `internal/application/technician`: technician use cases, application inputs, and
  the `TechnicianRepository` interface. Use cases depend only on this interface and
  domain types.
- `internal/interfaceadapters/controller/http`: HTTP request and response DTOs,
  input decoding, and translation between HTTP and application calls.
- `internal/interfaceadapters/persistence/postgres`: PostgreSQL repository
  implementation and translation between domain entities and generated records.
- `internal/infrastructure/postgres`: connection pool setup and sqlc-generated code.
- `internal/infrastructure/kafka`: kafka-go reader configuration and Kafka publishing infrastructure.
- `internal/interfaceadapters/controller/kafka`: event envelope validation and adaptation to application use cases; Kafka consumer offsets are committed only after successful processing or terminal rejection.
- `internal/runtime/dispatcher`: bounded transient queue, worker pool, fan-out / fan-in,
  backpressure, cancellation, and graceful worker shutdown. Queue messages remain
  transient; PostgreSQL is the durable source of truth.
- `internal/application/recovery` and `internal/runtime/recovery`: bounded pending-job
queries and submission policy, plus startup, periodic, and availability-triggered scans.

Technician HTTP routes are composed in `cmd/api/main.go` using constructor injection.
The same PostgreSQL repository instance is shared by all technician use cases. Keep
transport DTOs, persistence records, and domain entities separate. Transactional job
assignment should have its own application repository contract so atomicity and
concurrency requirements stay explicit.

The runtime dispatcher is started by `cmd/api` and injected into the job creation
controller as a submission port. After `CreateJob.Execute` commits the pending job,
the controller submits its ID to the bounded in-memory queue. A full or stopped queue
is logged; the HTTP response still reflects the successfully persisted job. Enqueueing
is transient and does not promise execution. UC03.3 owns pending-job recovery. Configure
the pool with `DISPATCHER_WORKERS` (default `4`) and `DISPATCHER_QUEUE_SIZE` (default
`100`); both values must be positive integers.

UC03.3 performs one keyset-paginated batch per scan, ordered by `(created_at, id)`,
and rotates its in-memory cursor so older unassignable jobs do not block later work.
The cursor advances only for IDs accepted by the dispatcher and resets at the end
of the pending set. A restart resets this cursor; the next periodic scans continue
to discover pending jobs from PostgreSQL. Configure `PENDING_RECOVERY_INTERVAL`
(default `30s`) and `PENDING_RECOVERY_BATCH_SIZE` (default `100`). Availability
notifications from technician registration and eligible availability updates are
coalesced in memory; periodic scans cover missed notifications and restarts.
