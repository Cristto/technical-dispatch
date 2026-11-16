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
