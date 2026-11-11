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

	"github.com/Cristto/technical-dispatch/internal/application/ports/outbound"
	"github.com/Cristto/technical-dispatch/internal/application/usecase/technician"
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

var _ outbound.TechnicianRepository = (*registerRepositoryStub)(nil)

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
			handler := NewRegisterTechnicianHandler(technician.NewRegisterTechnician(repository))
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
	handler := NewRegisterTechnicianHandler(technician.NewRegisterTechnician(repository))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/technicians", strings.NewReader(`{"name":"Ada","latitude":1,"longitude":2}`))

	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
