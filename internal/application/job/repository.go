package job

import (
	"context"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// JobRepository is the application-owned storage contract for job operations.
// Infrastructure packages implement it, allowing use cases to depend on behavior rather than a database.
type JobRepository interface {
	Create(ctx context.Context, job domain.Job) (domain.Job, error)
	Get(ctx context.Context, id string) (domain.Job, error)
	List(ctx context.Context, statusFilter *string) ([]domain.Job, error)
	Cancel(ctx context.Context, id string) (domain.Job, error)
	Start(ctx context.Context, id string) (domain.Job, error)
	Complete(ctx context.Context, id string) (domain.Job, error)
}
