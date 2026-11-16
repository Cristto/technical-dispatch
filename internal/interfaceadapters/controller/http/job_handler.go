package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	app "github.com/Cristto/technical-dispatch/internal/application/job"
	domain "github.com/Cristto/technical-dispatch/internal/domain/job"
)

// CreateJobHandler translates an HTTP request into an application call.
type CreateJobHandler struct {
	create *app.CreateJob
}

// NewCreateJobHandler receives the concrete use case because controllers call application behavior directly.
func NewCreateJobHandler(create *app.CreateJob) *CreateJobHandler {
	return &CreateJobHandler{create: create}
}

type createJobRequest struct {
	Latitude            *float64 `json:"latitude"`
	Longitude           *float64 `json:"longitude"`
	RequiredTechnicians *int     `json:"required_technicians"`
}

type createJobResponse struct {
	ID                  string    `json:"id"`
	Latitude            float64   `json:"latitude"`
	Longitude           float64   `json:"longitude"`
	RequiredTechnicians int       `json:"required_technicians"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (h *CreateJobHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req createJobRequest
	decoder := json.NewDecoder(r.Body)
	// Reject unknown fields and trailing JSON so one request maps to exactly one input.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}
	if req.Latitude == nil || req.Longitude == nil || req.RequiredTechnicians == nil {
		writeError(w, http.StatusBadRequest, "latitude, longitude, and required_technicians are required")
		return
	}

	created, err := h.create.Execute(r.Context(), app.CreateJobInput{
		Latitude:            *req.Latitude,
		Longitude:           *req.Longitude,
		RequiredTechnicians: *req.RequiredTechnicians,
	})
	if err != nil {
		writeJobError(w, err, "could not create job")
		return
	}

	writeJobResponse(w, http.StatusCreated, created)
}

// GetJobHandler translates an HTTP request into a job retrieval call.
type GetJobHandler struct {
	get *app.GetJob
}

// NewGetJobHandler injects the use case that performs the lookup.
func NewGetJobHandler(get *app.GetJob) *GetJobHandler {
	return &GetJobHandler{get: get}
}

type getJobResponse struct {
	ID                  string     `json:"id"`
	Latitude            float64    `json:"latitude"`
	Longitude           float64    `json:"longitude"`
	RequiredTechnicians int        `json:"required_technicians"`
	Status              string     `json:"status"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	StartedAt           *time.Time `json:"started_at"`
	CompletedAt         *time.Time `json:"completed_at"`
	CancelledAt         *time.Time `json:"cancelled_at"`
}

func (h *GetJobHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "job ID is required")
		return
	}

	job, err := h.get.Execute(r.Context(), app.GetJobInput{ID: id})
	if err != nil {
		writeJobError(w, err, "could not retrieve job")
		return
	}

	writeGetJobResponse(w, http.StatusOK, job)
}

func writeGetJobResponse(w http.ResponseWriter, status int, job domain.Job) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(getJobResponse{
		ID:                  job.ID,
		Latitude:            job.Latitude,
		Longitude:           job.Longitude,
		RequiredTechnicians: job.RequiredTechnicians,
		Status:              job.Status,
		CreatedAt:           job.CreatedAt,
		UpdatedAt:           job.UpdatedAt,
		StartedAt:           job.StartedAt,
		CompletedAt:         job.CompletedAt,
		CancelledAt:         job.CancelledAt,
	})
}

// ListJobsHandler translates HTTP filters into a job listing request.
type ListJobsHandler struct {
	list *app.ListJobs
}

// NewListJobsHandler injects the use case that validates filters and retrieves jobs.
func NewListJobsHandler(list *app.ListJobs) *ListJobsHandler {
	return &ListJobsHandler{list: list}
}

type listJobsResponse struct {
	Jobs []getJobResponse `json:"jobs"`
}

func (h *ListJobsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var statusFilter *string
	if value, ok := r.URL.Query()["status"]; ok {
		status := ""
		if len(value) > 0 {
			status = value[0]
		}
		statusFilter = &status
	}

	jobs, err := h.list.Execute(r.Context(), app.ListJobsInput{
		StatusFilter: statusFilter,
	})
	if err != nil {
		writeJobError(w, err, "could not list jobs")
		return
	}

	response := listJobsResponse{Jobs: make([]getJobResponse, 0, len(jobs))}
	for _, job := range jobs {
		response.Jobs = append(response.Jobs, getJobResponse{
			ID:                  job.ID,
			Latitude:            job.Latitude,
			Longitude:           job.Longitude,
			RequiredTechnicians: job.RequiredTechnicians,
			Status:              job.Status,
			CreatedAt:           job.CreatedAt,
			UpdatedAt:           job.UpdatedAt,
			StartedAt:           job.StartedAt,
			CompletedAt:         job.CompletedAt,
			CancelledAt:         job.CancelledAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func writeJobResponse(w http.ResponseWriter, status int, job domain.Job) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(createJobResponse{
		ID:                  job.ID,
		Latitude:            job.Latitude,
		Longitude:           job.Longitude,
		RequiredTechnicians: job.RequiredTechnicians,
		Status:              job.Status,
		CreatedAt:           job.CreatedAt,
		UpdatedAt:           job.UpdatedAt,
	})
}

func writeJobError(w http.ResponseWriter, err error, internalMessage string) {
	// Expose expected domain errors while keeping unexpected infrastructure details private.
	switch {
	case errors.Is(err, domain.ErrInvalidJob), errors.Is(err, domain.ErrInvalidJobID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrJobNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, internalMessage)
	}
}
