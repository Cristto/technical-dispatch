# Review guide

Start each review summary with a finding count.

Prioritize findings that can cause:

- conflicting or partial technician assignments;
- lost pending work during queue pressure, cancellation, or restart;
- duplicate effects or premature Kafka offset commits;
- goroutine leaks or shutdown races.

Skip generated sqlc code under `internal/infrastructure/postgres/generated/`; review its source queries instead.

Report at most three low-priority nits per review. No project-specific always-human path is established in the current documentation.
