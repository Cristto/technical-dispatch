package assignment

import (
	"context"
	"errors"
	"testing"

	jobdomain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type assignmentRepositoryStub struct {
	job    jobdomain.Job
	err    error
	jobID  string
	called bool
}

func (s *assignmentRepositoryStub) AssignTechnicians(_ context.Context, jobID string) (jobdomain.Job, error) {
	s.called = true
	s.jobID = jobID
	return s.job, s.err
}

func TestAssignTechniciansExecuteReturnsRepositoryResult(t *testing.T) {
	repository := &assignmentRepositoryStub{job: jobdomain.Job{ID: "job-1", Status: jobdomain.StatusAssigned}}
	useCase := NewAssignTechnicians(repository)

	got, err := useCase.Execute(context.Background(), AssignTechniciansInput{JobID: "job-1"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called || repository.jobID != "job-1" {
		t.Fatalf("AssignTechnicians() called = %v with job ID %q", repository.called, repository.jobID)
	}
	if got.Status != jobdomain.StatusAssigned {
		t.Errorf("status = %q, want %q", got.Status, jobdomain.StatusAssigned)
	}
}

func TestAssignTechniciansExecuteRejectsEmptyJobID(t *testing.T) {
	repository := &assignmentRepositoryStub{}
	useCase := NewAssignTechnicians(repository)

	_, err := useCase.Execute(context.Background(), AssignTechniciansInput{})
	if !errors.Is(err, jobdomain.ErrInvalidJobID) {
		t.Fatalf("Execute() error = %v, want invalid job ID", err)
	}
	if repository.called {
		t.Fatal("AssignTechnicians() called with an empty job ID")
	}
}

func TestAssignTechniciansExecutePassesThroughRepositoryError(t *testing.T) {
	repository := &assignmentRepositoryStub{err: errors.New("database error")}
	useCase := NewAssignTechnicians(repository)

	_, err := useCase.Execute(context.Background(), AssignTechniciansInput{JobID: "job-1"})
	if err == nil {
		t.Fatal("Execute() error = nil, want repository error")
	}
}
