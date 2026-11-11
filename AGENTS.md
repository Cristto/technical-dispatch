# AGENTS

## Coding Guidelines

All comments in the code must be written in **English**.

## General
- Write all comments, documentation, and technical text in English.
- Follow Clean Architecture using the existing `domain`, `application` and `adapters` layers.
- Keep business logic independent of infrastructure.
- Use Go idioms, explicit error handling and constructor injection.
- Use PostgreSQL with pgx/v5 and sqlc, without ORM.
- Use Kafka with franz-go.
- Avoid unnecessary interfaces, abstractions and dependencies.

## Implementation
- Before implementing a new use case, inspect an existing completed use case and its tests.
- Follow existing architecture, naming conventions, validation, error handling and testing patterns.
- Adapt implementations to business requirements; do not blindly copy code.
- Reuse existing components and preserve unrelated functionality.
- Keep database transactions atomic and handle concurrency and Kafka idempotency correctly.
- Before implementing a use case that requires database access, define or update the SQL queries first.
- Run `sqlc generate` before implementing the Go repository and application logic.
- Use the generated sqlc methods and types. Never modify generated code manually.
- If the database schema changes, create the corresponding migration before generating code.

## Testing
- Use Go's `testing` package and `testify` when needed.
- Follow existing test patterns and verify observable behavior.
- Use integration tests when database or Kafka interaction is required.
- Never run tests without explicit permission.
- If tests fail, report the cause before modifying production code.

## Agent Behavior
- Keep changes minimal and focused.
- Do not refactor, reorganize or inspect unrelated code unnecessarily.
- Do not expand the requested scope.
- Ask before making changes that affect unrelated functionality.
