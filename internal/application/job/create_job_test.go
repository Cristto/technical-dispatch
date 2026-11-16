package job

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

type jobRepositoryStub struct {
	created domain.Job
	err     error
	called  bool
}

func (s *jobRepositoryStub) Create(_ context.Context, job domain.Job) (domain.Job, error) {
	s.called = true
	s.created = job
	if s.err != nil {
		return domain.Job{}, s.err
	}
	job.ID = "new-id"
	return job, nil
}

func (*jobRepositoryStub) Get(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*jobRepositoryStub) List(_ context.Context, _ *string) ([]domain.Job, error) {
	return nil, nil
}

func (*jobRepositoryStub) Cancel(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*jobRepositoryStub) Start(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func (*jobRepositoryStub) Complete(_ context.Context, _ string) (domain.Job, error) {
	return domain.Job{}, nil
}

func TestCreateJobExecutePersistsValidJob(t *testing.T) {
	repository := &jobRepositoryStub{}
	useCase := NewCreateJob(repository)

	got, err := useCase.Execute(context.Background(), CreateJobInput{
		Latitude:            40.4168,
		Longitude:           -3.7038,
		RequiredTechnicians: 2,
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !repository.called {
		t.Fatal("repository.Create() was not called")
	}
	if repository.created.Status != domain.StatusPending {
		t.Errorf("created status = %q, want %q", repository.created.Status, domain.StatusPending)
	}
	if repository.created.RequiredTechnicians != 2 {
		t.Errorf("required_technicians = %d, want 2", repository.created.RequiredTechnicians)
	}
	if got.ID != "new-id" {
		t.Errorf("ID = %q, want new-id", got.ID)
	}
}

func TestCreateJobExecuteRejectsInvalidCoordinates(t *testing.T) {
	repository := &jobRepositoryStub{}
	useCase := NewCreateJob(repository)

	_, err := useCase.Execute(context.Background(), CreateJobInput{
		Latitude:            91,
		Longitude:           0,
		RequiredTechnicians: 1,
	})
	if !errors.Is(err, domain.ErrInvalidJob) {
		t.Fatalf("Execute() error = %v, want invalid job", err)
	}
	if repository.called {
		t.Fatal("repository.Create() called for invalid coordinates")
	}
}

func TestCreateJobExecuteRejectsZeroTechnicians(t *testing.T) {
	repository := &jobRepositoryStub{}
	useCase := NewCreateJob(repository)

	_, err := useCase.Execute(context.Background(), CreateJobInput{
		Latitude:            0,
		Longitude:           0,
		RequiredTechnicians: 0,
	})
	if !errors.Is(err, domain.ErrInvalidJob) {
		t.Fatalf("Execute() error = %v, want invalid job", err)
	}
	if repository.called {
		t.Fatal("repository.Create() called for zero technicians")
	}
}

func TestCreateJobExecuteRejectsNegativeTechnicians(t *testing.T) {
	repository := &jobRepositoryStub{}
	useCase := NewCreateJob(repository)

	_, err := useCase.Execute(context.Background(), CreateJobInput{
		Latitude:            0,
		Longitude:           0,
		RequiredTechnicians: -1,
	})
	if !errors.Is(err, domain.ErrInvalidJob) {
		t.Fatalf("Execute() error = %v, want invalid job", err)
	}
	if repository.called {
		t.Fatal("repository.Create() called for negative technicians")
	}
}

func TestCreateJobExecutePassesThroughRepositoryError(t *testing.T) {
	repository := &jobRepositoryStub{err: errors.New("db error")}
	useCase := NewCreateJob(repository)

	_, err := useCase.Execute(context.Background(), CreateJobInput{
		Latitude:            40.4,
		Longitude:           -3.7,
		RequiredTechnicians: 1,
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want repository error")
	}
	if !repository.called {
		t.Fatal("repository.Create() was not called")
	}
}
