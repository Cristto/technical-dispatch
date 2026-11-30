package assignment

import (
	"context"

	assignmentdomain "github.com/Cristto/technical-dispatch/internal/domain/assignment"
	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// AssignmentRepository owns the atomic job and technician reservation operation.
type AssignmentRepository interface {
	AssignTechnicians(ctx context.Context, jobID string) (jobdomain.Job, error)
}

// AssignmentReader is the application-owned contract for querying assignment history.
type AssignmentReader interface {
	List(ctx context.Context, filters ListAssignmentsInput) ([]assignmentdomain.Assignment, error)
}
