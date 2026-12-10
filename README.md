# Technical Dispatch

**Concurrent field-service dispatch backend built with Go, PostgreSQL and Kafka.**

Technical Dispatch manages field technicians and service jobs, selecting nearby eligible technicians and coordinating assignments safely under concurrent workloads. PostgreSQL is the durable source of truth; an in-memory dispatcher provides bounded processing, while recovery scans rediscover pending work.

The project explores practical backend engineering challenges: **concurrency, transactional consistency, idempotency, failure recovery and event-driven integration**.

The primary focus of this repository is the Go backend. The React/TypeScript frontend and Python simulator are companion demonstration tools: they make the application's behavior visible and help exercise its HTTP API and Kafka event flows. They are not required components of the backend runtime.

## Features

- **Technician management:** register technicians, update locations and availability, and filter technician listings.
- **Job lifecycle:** create, list, retrieve, cancel, start and complete service jobs.
- **Proximity-based assignment:** choose eligible technicians using Haversine distance, with a deterministic technician-ID tie-breaker.
- **Concurrent dispatch:** process assignment requests through a bounded Go worker pool and queue.
- **Durable recovery:** rediscover pending jobs from PostgreSQL after restarts or temporary queue pressure.
- **Reassignment:** release affected assignments when a technician becomes unavailable and make impacted jobs eligible for reassignment.
- **Kafka integration:** technician-unavailability events and external job creation are part of the event-driven design. Check the implementation status of each use case before treating it as complete; transactional deduplication for external job events (UC04.2) is a project requirement, not a claimed completed feature.

## Known Limitations

- **In-progress job reassignment:** When a technician becomes unavailable, affected jobs may return to `PENDING`, including jobs already in progress. The intended design distinguishes these cases using `REASSIGNMENT_REQUIRED`, which is not yet implemented.
- **Kafka event deduplication:** Transactional deduplication for externally created jobs remains a planned improvement.

## Architecture

Technical Dispatch is a **modular monolith following Clean Architecture**. Domain rules do not depend on HTTP, Kafka or PostgreSQL. Application use cases coordinate behavior through ports; infrastructure adapters implement persistence and event delivery.

```mermaid
flowchart TD
    HTTP[HTTP API] --> UC[Application use cases]
    Kafka[Kafka consumers] --> UC
    Kafka --> Dispatcher
    UC --> Ports[Repository ports]
    Dispatcher[Bounded dispatcher / worker pool] --> Assign[Assignment use case]
    Recovery[Pending-job recovery scheduler] --> Dispatcher
    Assign --> Ports
    Ports --> PG[(PostgreSQL)]
    Recovery --> PG
```

*Conceptual view of the main components; see the architecture documentation for the package-level design.*

### Concurrency and consistency

- The dispatcher limits the number of active workers and queued job IDs, providing backpressure instead of unbounded goroutine creation.
- Assignment attempts use PostgreSQL transactions and row-level locking, including `FOR UPDATE SKIP LOCKED`, to coordinate competing workers.
- Assignment and technician-outage transactions update job state, technician state and assignment records together: each transaction commits all its writes or rolls them all back.
- Assignment retries are designed to be idempotent, and periodic recovery scans make pending work discoverable after interruptions.
- Cancellation and orderly shutdown are part of the dispatcher design.

## Technology

| Area | Technology |
| --- | --- |
| Backend | Go |
| Database | PostgreSQL, pgx/v5 |
| SQL | sqlc |
| Migrations | Dbmate |
| Messaging | Apache Kafka, kafka-go |
| Demonstration frontend | React 19, TypeScript, Vite, TanStack Query, Zustand, Leaflet, React Leaflet, Lucide React, Tailwind CSS |
| Demonstration simulator | Python, confluent-kafka, httpx, python-dotenv |
| API testing | Bruno |
| AI-assisted workflow | OpenAI Codex, [rsc-harness](https://github.com/ericrisco/rsc-harness) |

GitHub identifies the additional languages from the tracked source files: the frontend's `.ts`/`.tsx` files are counted as TypeScript, and the simulator's `.py` files as Python. React is a library, not a separate language category.

## Getting started

### Requirements

- Go (use the version declared in [`go.mod`](go.mod))
- PostgreSQL
- Kafka, for event-driven features
- [Dbmate](https://github.com/amacneil/dbmate)

PostgreSQL and Kafka must be started separately; this repository does not currently provide a Docker Compose environment.

### Configuration

Create a `.env` file at the repository root for the required connection settings, or set them in the process environment:

```dotenv
DATABASE_URL=postgres://postgres:postgres@localhost:5434/technical_dispatch?sslmode=disable
KAFKA_BROKERS=localhost:9092
KAFKA_CONSUMER_GROUP=technical-dispatch
KAFKA_TECHNICIAN_TOPIC=technician.events
KAFKA_JOB_TOPIC=job.events
```

The PostgreSQL port above is an example for a local container mapped to `5434`; change it to match your setup. Never commit real credentials or secrets.

The optional runtime settings below are read from the process environment only; putting them in `.env` does not configure them.

| Variable | Default | Purpose |
| --- | --- | --- |
| `DISPATCHER_WORKERS` | `4` | Concurrent assignment workers |
| `DISPATCHER_QUEUE_SIZE` | `100` | Maximum in-memory queued job IDs |
| `PENDING_RECOVERY_INTERVAL` | `30s` | Interval between recovery scans |
| `PENDING_RECOVERY_BATCH_SIZE` | `100` | Maximum jobs considered per recovery batch |

### Migrate and run

From the repository root:

```sh
dbmate --migrations-dir sql/migrations up
go run ./cmd/api
```

The HTTP API is configured to listen at `http://localhost:8080` in the documented local setup. Ensure required services are reachable before starting it.

## HTTP API

> The documented routes currently have no authentication. Do not expose this service publicly without adding appropriate access controls.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `POST` | `/technicians` | Register a technician |
| `PUT` | `/technicians/{id}/location` | Update coordinates |
| `PUT` | `/technicians/{id}/availability` | Update availability |
| `GET` | `/technicians` | List technicians; optional `status` and `accepting_jobs` filters |
| `POST` | `/jobs` | Create a job and request dispatch |
| `GET` | `/jobs/{id}` | Retrieve a job |
| `GET` | `/jobs` | List jobs; optional `status` filter |
| `DELETE` | `/jobs/{id}` | Cancel an eligible job |
| `PATCH` | `/jobs/{id}/start` | Start an assigned job |
| `PATCH` | `/jobs/{id}/complete` | Complete an in-progress job |

Example job creation:

```sh
curl -X POST http://localhost:8080/jobs \
  -H 'Content-Type: application/json' \
  -d '{"latitude":40.4168,"longitude":-3.7038,"required_technicians":2}'
```

The `bruno/` directory contains local HTTP request collections.

## Tests

Run the standard Go test suite:

```sh
go test ./...
```

If integration tests are guarded by the `integration` build tag, run them with the required PostgreSQL and Kafka services available:

```sh
go test -tags=integration ./...
```

Integration tests exercise behavior that depends on real database transactions, row locking and external messaging. Verify the repository's test configuration and use a dedicated test database before running them.

## AI development harness

This repository includes an **AI-assisted development harness for OpenAI Codex**, configured with [rsc-harness](https://github.com/ericrisco/rsc-harness).

Its purpose is to make agent-assisted changes more consistent and reviewable, rather than replacing engineering judgment:

- **Persistent project guidance:** `AGENTS.md` and the project constitution define architectural boundaries and engineering principles.
- **Targeted context:** architecture, schema and use-case documents help the agent locate relevant code without needing to explore the entire repository for every task.
- **Structured workflows:** specification-driven planning can be used for substantial changes, while smaller tasks can remain lightweight.
- **Review criteria:** checks focus on assignment correctness, transaction safety, retries, lost work and goroutine lifecycle.
- **Human oversight:** generated changes still require code inspection, appropriate testing and review.

The harness is part of the **development workflow**, not a runtime dependency of the Go service.

## Project documentation

- [Use cases](docs/use-cases.md)
- [Architecture and package responsibilities](docs/architecture.md)
- [Database schema and transaction rules](docs/database-schema.md)
- [AI development constitution](02-DOCS/wiki/sdd/constitution.md)
