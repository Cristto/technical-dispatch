---
type: constitution
title: technical-dispatch — Constitution
description: Ratified principles for correctness and maintainability.
tags: [sdd, constitution]
topic: sdd
status: ratified
version: v1.0.0
ratified: 2026-11-23
last_amended: 2026-11-23
---

# technical-dispatch — Constitution

## 1. Architecture and stack

1. Keep the Go backend within the existing Clean Architecture dependency direction and package responsibilities. The domain remains independent of transport and infrastructure. Follow `AGENTS.md` and [docs/architecture.md](../../../docs/architecture.md).
2. Use PostgreSQL through pgx/v5 and sqlc, and Kafka through kafka-go. Define or update SQL queries before dependent implementation; regenerate sqlc output and never edit generated files by hand. Follow `AGENTS.md`.

## 2. Concurrency and consistency

3. Treat PostgreSQL as the durable source of truth. In-memory queues and notifications are bounded, transient delivery mechanisms; pending work must remain discoverable after restart. Follow [docs/architecture.md](../../../docs/architecture.md).
4. Keep each assignment attempt atomic: assignment history, technician state, and job state must commit together or roll back together. Enforce shared-state invariants in PostgreSQL as well as application logic. Keep transactions short and use the locking and retry behavior documented in [docs/database-schema.md](../../../docs/database-schema.md).
5. Bound worker and queue concurrency, propagate cancellation, and shut workers down cleanly. Changes to these paths must preserve backpressure and pending-job recovery behavior.

## 3. Idempotency and event handling

6. Retried assignment and outage operations must not create duplicate effects. For UC04.2, implement transactional deduplication of external Kafka job events: create the job and its processed-event marker in one transaction, and commit the Kafka offset only after successful processing or a documented terminal rejection. Follow [docs/database-schema.md](../../../docs/database-schema.md) and [docs/use-cases.md](../../../docs/use-cases.md). This is a UC04.2 requirement, not a claim that the capability is already implemented.

## 4. Verification and maintainability

7. Unit tests must verify observable application and concurrency behavior without requiring external services. Integration tests must cover behavior that depends on PostgreSQL or Kafka transaction, locking, or delivery semantics. Include relevant retry, concurrent-operation, and rollback cases. Follow `AGENTS.md` authorization rules before executing tests, including the requirement for explicit permission.
8. Keep changes focused and follow established naming, validation, and error-handling patterns. Prefer the smallest implementation that meets the use case; add no abstraction or dependency without a concrete need. Follow `AGENTS.md`.

## 5. Decisions and authorship

9. Record only significant architectural decisions, including options considered and rationale, in `02-DOCS/wiki/harness/decisions.md`. Keep project documentation aligned when behavior changes, and link existing docs instead of duplicating their detailed mechanics.
10. Commits and pull requests remain authored by the responsible human using the configured Git identity. Do not add AI co-authorship or generated-by footers.

## Definition of Done

- The change follows the architecture and relevant use-case constraints.
- Shared database invariants remain protected under concurrent operations; retries do not create duplicate effects.
- Relevant unit and integration tests are added or updated. Any test execution follows the authorization rule in `AGENTS.md`.
- SQL changes have regenerated sqlc output; generated files were not hand-edited.
- Relevant docs and significant decision records are updated.
- No unverified test or check is reported as passing.

## Amendment log

| Date | Version | Change | Why |
|------|---------|--------|-----|
| 2026-11-23 | v1.0.0 | Initial constitution ratified. | Establish durable correctness and maintainability rules from existing project guidance. |
