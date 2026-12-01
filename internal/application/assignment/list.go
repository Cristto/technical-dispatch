package assignment

import (
	"context"

	assignmentdomain "github.com/Cristto/technical-dispatch/internal/domain/assignment"
)

// ListAssignmentsInput contains optional AND-combined assignment filters.
type ListAssignmentsInput struct {
	Active        *bool
	JobID         *string
	TechnicianID  *string
	ReleaseReason *string
}

// ListAssignments retrieves assignment records without changing entity state.
type ListAssignments struct {
	reader AssignmentReader
}

func NewListAssignments(reader AssignmentReader) *ListAssignments {
	return &ListAssignments{reader: reader}
}

func (uc *ListAssignments) Execute(ctx context.Context, input ListAssignmentsInput) ([]assignmentdomain.Assignment, error) {
	if input.JobID != nil {
		if err := assignmentdomain.ValidateUUID(*input.JobID); err != nil {
			return nil, err
		}
	}
	if input.TechnicianID != nil {
		if err := assignmentdomain.ValidateUUID(*input.TechnicianID); err != nil {
			return nil, err
		}
	}
	if input.ReleaseReason != nil {
		if err := assignmentdomain.ValidateReleaseReason(*input.ReleaseReason); err != nil {
			return nil, err
		}
	}
	return uc.reader.List(ctx, input)
}
