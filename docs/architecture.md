# Package architecture

The backend is a modular monolith organized around Clean Architecture. Dependencies
point inward: adapters call application use cases, application code depends on
domain types and outbound ports, and domain packages remain infrastructure-free.

```text
cmd/api
  -> adapters/inbound (HTTP, Kafka, scheduler)
  -> runtime/dispatcher -> application/ports/inbound
  -> application/usecase -> domain + application/ports/outbound
  -> adapters/outbound (PostgreSQL, Kafka)
```

## Package responsibilities

- `internal/domain/{technician,job,assignment}`: entities, value objects, and
  business invariants. No database, transport, or goroutine lifecycle code.
- `internal/application/ports/inbound`: use-case contracts shared by HTTP,
  Kafka, scheduler, and dispatcher entry points.
- `internal/application/ports/outbound`: repository and transactional operation
  contracts required by use cases.
- `internal/application/usecase/{technician,job,assignment}`: orchestration and
  application rules. Assignment persistence must be atomic through an outbound
  port; SQL locking stays in the PostgreSQL adapter.
- `internal/adapters/inbound`: translate external inputs into use-case calls.
  The scheduler rediscovers durable pending jobs; Kafka acknowledges only after
  successful application processing.
- `internal/adapters/outbound`: infrastructure implementations of outbound ports.
- `internal/runtime/dispatcher`: bounded transient queue, worker pool, fan-out /
  fan-in, backpressure, cancellation, and graceful worker shutdown. Workers invoke
  inbound use-case ports and never implement business rules themselves.

PostgreSQL is the durable source of truth. Queue messages contain identifiers and
may be lost on process restart; startup and periodic recovery discover work again
from persisted state. A technician's one-active-assignment invariant must be
enforced transactionally in PostgreSQL as well as by application logic.

Keep transport DTOs, database records, and domain entities separate. Avoid importing
adapter packages from domain or application packages, and avoid a generic shared
package until a concrete shared concept exists.
