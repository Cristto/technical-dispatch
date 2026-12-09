package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	app "github.com/Cristto/technical-dispatch/internal/application/technician"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type registerRepositoryStub struct {
	tech technicianRecord
	err  error
}

type technicianRecord struct {
	name string
}

func (s *registerRepositoryStub) Register(_ context.Context, tech domain.Technician) (domain.Technician, error) {
	s.tech.name = tech.Name
	if s.err != nil {
		return domain.Technician{}, s.err
	}
	tech.ID = "tech-1"
	tech.CreatedAt = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	tech.UpdatedAt = tech.CreatedAt
	return tech, nil
}

func (*registerRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func (*registerRepositoryStub) UpdateAvailability(context.Context, string, bool) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*registerRepositoryStub) MarkUnavailable(context.Context, string) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func (*registerRepositoryStub) List(context.Context, *string, *bool) ([]domain.Technician, error) {
	return nil, nil
}

func TestRegisterTechnicianHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{name: "created", method: http.MethodPost, body: `{"name":"Ada","latitude":51.5,"longitude":-0.1}`, wantStatus: http.StatusCreated},
		{name: "missing coordinate", method: http.MethodPost, body: `{"name":"Ada","latitude":51.5}`, wantStatus: http.StatusBadRequest},
		{name: "unknown field", method: http.MethodPost, body: `{"name":"Ada","latitude":1,"longitude":2,"status":"BUSY"}`, wantStatus: http.StatusBadRequest},
		{name: "second JSON value", method: http.MethodPost, body: `{"name":"Ada","latitude":1,"longitude":2} {}`, wantStatus: http.StatusBadRequest},
		{name: "wrong method", method: http.MethodGet, body: `{}`, wantStatus: http.StatusMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &registerRepositoryStub{}
			// HTTP mapping is under test here; UC03.3 notification behavior is tested at the use-case boundary.
			handler := NewRegisterTechnicianHandler(app.NewRegisterTechnician(repository, nil))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, "/technicians", strings.NewReader(tt.body))

			handler.ServeHTTP(recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantStatus == http.StatusCreated {
				var got registerTechnicianResponse
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Status != domain.StatusAvailable || !got.AcceptingJobs {
					t.Errorf("initial availability = (%q, %t), want (AVAILABLE, true)", got.Status, got.AcceptingJobs)
				}
			}
		})
	}
}

func TestRegisterTechnicianHandlerReturnsInternalError(t *testing.T) {
	repository := &registerRepositoryStub{err: errors.New("database unavailable")}
	handler := NewRegisterTechnicianHandler(app.NewRegisterTechnician(repository, nil))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/technicians", strings.NewReader(`{"name":"Ada","latitude":1,"longitude":2}`))

	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

type locationHandlerRepositoryStub struct {
	updated domain.Technician
	err     error
}

func (s *locationHandlerRepositoryStub) UpdateLocation(_ context.Context, _ string, latitude, longitude float64) (domain.Technician, error) {
	s.updated.Latitude = latitude
	s.updated.Longitude = longitude
	return s.updated, s.err
}

func (*locationHandlerRepositoryStub) Register(context.Context, domain.Technician) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*locationHandlerRepositoryStub) UpdateAvailability(context.Context, string, bool) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*locationHandlerRepositoryStub) MarkUnavailable(context.Context, string) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*locationHandlerRepositoryStub) List(context.Context, *string, *bool) ([]domain.Technician, error) {
	return nil, nil
}

func TestUpdateTechnicianLocationHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		id         string
		err        error
		wantStatus int
	}{
		{name: "updated", body: `{"latitude":40.4,"longitude":-3.7}`, id: "tech-1", wantStatus: http.StatusOK},
		{name: "missing coordinate", body: `{"latitude":40.4}`, id: "tech-1", wantStatus: http.StatusBadRequest},
		{name: "invalid coordinate", body: `{"latitude":91,"longitude":0}`, id: "tech-1", wantStatus: http.StatusBadRequest},
		{name: "invalid technician ID", body: `{"latitude":0,"longitude":0}`, id: "bad-id", err: domain.ErrInvalidTechnicianID, wantStatus: http.StatusBadRequest},
		{name: "technician not found", body: `{"latitude":0,"longitude":0}`, id: "missing", err: domain.ErrTechnicianNotFound, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &locationHandlerRepositoryStub{updated: domain.Technician{ID: tt.id}, err: tt.err}
			handler := NewUpdateTechnicianLocationHandler(app.NewUpdateLocation(repository))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPut, "/technicians/"+tt.id+"/location", strings.NewReader(tt.body))
			request.SetPathValue("id", tt.id)

			handler.ServeHTTP(recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var got registerTechnicianResponse
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Latitude != 40.4 || got.Longitude != -3.7 {
					t.Errorf("response coordinates = (%v, %v), want (40.4, -3.7)", got.Latitude, got.Longitude)
				}
			}
		})
	}
}

type availabilityHandlerRepositoryStub struct {
	updated       domain.Technician
	acceptingJobs bool
	err           error
}

func (s *availabilityHandlerRepositoryStub) UpdateAvailability(_ context.Context, _ string, acceptingJobs bool) (domain.Technician, error) {
	s.acceptingJobs = acceptingJobs
	s.updated.AcceptingJobs = acceptingJobs
	return s.updated, s.err
}

func (*availabilityHandlerRepositoryStub) Register(context.Context, domain.Technician) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*availabilityHandlerRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*availabilityHandlerRepositoryStub) MarkUnavailable(context.Context, string) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*availabilityHandlerRepositoryStub) List(context.Context, *string, *bool) ([]domain.Technician, error) {
	return nil, nil
}

func TestUpdateTechnicianAvailabilityHandler(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		id         string
		err        error
		wantStatus int
	}{
		{name: "stop accepting jobs while busy", body: `{"accepting_jobs":false}`, id: "tech-1", wantStatus: http.StatusOK},
		{name: "resume accepting jobs", body: `{"accepting_jobs":true}`, id: "tech-1", wantStatus: http.StatusOK},
		{name: "missing preference", body: `{}`, id: "tech-1", wantStatus: http.StatusBadRequest},
		{name: "invalid technician ID", body: `{"accepting_jobs":false}`, id: "bad-id", err: domain.ErrInvalidTechnicianID, wantStatus: http.StatusBadRequest},
		{name: "technician not found", body: `{"accepting_jobs":false}`, id: "missing", err: domain.ErrTechnicianNotFound, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &availabilityHandlerRepositoryStub{updated: domain.Technician{ID: tt.id, Status: "BUSY"}, err: tt.err}
			handler := NewUpdateTechnicianAvailabilityHandler(app.NewUpdateAvailability(repository, nil))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPut, "/technicians/"+tt.id+"/availability", strings.NewReader(tt.body))
			request.SetPathValue("id", tt.id)

			handler.ServeHTTP(recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var got registerTechnicianResponse
				if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Status != "BUSY" || got.AcceptingJobs != repository.acceptingJobs {
					t.Errorf("availability response = (%q, %t), want (BUSY, %t)", got.Status, got.AcceptingJobs, repository.acceptingJobs)
				}
			}
		})
	}
}

type listHandlerRepositoryStub struct {
	statusFilter        *string
	acceptingJobsFilter *bool
	technicians         []domain.Technician
	err                 error
	called              bool
}

func (s *listHandlerRepositoryStub) List(_ context.Context, statusFilter *string, acceptingJobsFilter *bool) ([]domain.Technician, error) {
	s.called = true
	s.statusFilter = statusFilter
	s.acceptingJobsFilter = acceptingJobsFilter
	return s.technicians, s.err
}

func (*listHandlerRepositoryStub) Register(context.Context, domain.Technician) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*listHandlerRepositoryStub) UpdateLocation(context.Context, string, float64, float64) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*listHandlerRepositoryStub) UpdateAvailability(context.Context, string, bool) (domain.Technician, error) {
	return domain.Technician{}, nil
}
func (*listHandlerRepositoryStub) MarkUnavailable(context.Context, string) (domain.Technician, error) {
	return domain.Technician{}, nil
}

func TestListTechniciansHandler(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{name: "unfiltered list", target: "/technicians", wantStatus: http.StatusOK},
		{name: "filters", target: "/technicians?status=BUSY&accepting_jobs=false", wantStatus: http.StatusOK},
		{name: "invalid status", target: "/technicians?status=OFFLINE", wantStatus: http.StatusBadRequest},
		{name: "invalid accepting filter", target: "/technicians?accepting_jobs=maybe", wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &listHandlerRepositoryStub{technicians: []domain.Technician{{ID: "tech-1", Name: "Ada", Status: "BUSY"}}}
			handler := NewListTechniciansHandler(app.NewListTechnicians(repository))
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, tt.target, nil)

			handler.ServeHTTP(recorder, request)
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if tt.wantStatus != http.StatusOK {
				if repository.called {
					t.Fatal("repository.List() called for invalid filter")
				}
				return
			}
			if !repository.called {
				t.Fatal("repository.List() was not called")
			}
			if strings.Contains(tt.target, "status=BUSY") && (repository.statusFilter == nil || *repository.statusFilter != "BUSY") {
				t.Errorf("status filter = %v, want BUSY", repository.statusFilter)
			}
			if strings.Contains(tt.target, "accepting_jobs=false") && (repository.acceptingJobsFilter == nil || *repository.acceptingJobsFilter) {
				t.Errorf("accepting_jobs filter = %v, want false", repository.acceptingJobsFilter)
			}
			var got listTechniciansResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if len(got.Technicians) != 1 || got.Technicians[0].ID != "tech-1" {
				t.Errorf("technicians = %v, want one technician with ID tech-1", got.Technicians)
			}
		})
	}
}

func TestListTechniciansHandlerReturnsEmptyArray(t *testing.T) {
	repository := &listHandlerRepositoryStub{}
	handler := NewListTechniciansHandler(app.NewListTechnicians(repository))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/technicians", nil)

	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if body := strings.TrimSpace(recorder.Body.String()); body != `{"technicians":[]}` {
		t.Errorf("body = %s, want {\"technicians\":[]}", body)
	}
}
