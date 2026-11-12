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
- `internal/infrastructure/kafka`: Kafka connection and publishing infrastructure.
- `internal/runtime/dispatcher`: bounded transient queue, worker pool, fan-out / fan-in,
  backpressure, cancellation, and graceful worker shutdown. Queue messages remain
  transient; PostgreSQL is the durable source of truth.

Technician HTTP routes are composed in `cmd/api/main.go` using constructor injection.
The same PostgreSQL repository instance is shared by all technician use cases. Keep
transport DTOs, persistence records, and domain entities separate. Transactional job
assignment should have its own application repository contract so atomicity and
concurrency requirements stay explicit.
