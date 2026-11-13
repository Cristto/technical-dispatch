package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	app "github.com/Cristto/technical-dispatch/internal/application/technician"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

// RegisterTechnicianHandler translates an HTTP registration request into an application call.
type RegisterTechnicianHandler struct {
	register *app.RegisterTechnician
}

// NewRegisterTechnicianHandler receives the concrete use case because controllers call application behavior directly.
func NewRegisterTechnicianHandler(register *app.RegisterTechnician) *RegisterTechnicianHandler {
	return &RegisterTechnicianHandler{register: register}
}

// Pointer fields distinguish a missing coordinate from its valid zero value.
type registerTechnicianRequest struct {
	Name      string   `json:"name"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type registerTechnicianResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Latitude      float64   `json:"latitude"`
	Longitude     float64   `json:"longitude"`
	Status        string    `json:"status"`
	AcceptingJobs bool      `json:"accepting_jobs"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (h *RegisterTechnicianHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req registerTechnicianRequest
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
	if req.Latitude == nil || req.Longitude == nil {
		writeError(w, http.StatusBadRequest, "name, latitude, and longitude are required")
		return
	}

	registered, err := h.register.Execute(r.Context(), app.RegisterTechnicianInput{
		Name:      req.Name,
		Latitude:  *req.Latitude,
		Longitude: *req.Longitude,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not register technician")
		return
	}

	writeTechnicianResponse(w, http.StatusCreated, registered)
}

// UpdateTechnicianLocationHandler handles HTTP requests to change a technician's coordinates.
type UpdateTechnicianLocationHandler struct {
	update *app.UpdateLocation
}

// NewUpdateTechnicianLocationHandler injects the use case that performs location updates.
func NewUpdateTechnicianLocationHandler(update *app.UpdateLocation) *UpdateTechnicianLocationHandler {
	return &UpdateTechnicianLocationHandler{update: update}
}

type updateTechnicianLocationRequest struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

func (h *UpdateTechnicianLocationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "technician ID is required")
		return
	}

	var req updateTechnicianLocationRequest
	decoder := json.NewDecoder(r.Body)
	// Pointer fields below make omitted coordinates detectable independently of zero values.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}
	if req.Latitude == nil || req.Longitude == nil {
		writeError(w, http.StatusBadRequest, "latitude and longitude are required")
		return
	}

	updated, err := h.update.Execute(r.Context(), id, app.UpdateLocationInput{
		Latitude:  *req.Latitude,
		Longitude: *req.Longitude,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not update technician location")
		return
	}
	writeTechnicianResponse(w, http.StatusOK, updated)
}

// UpdateTechnicianAvailabilityHandler handles HTTP requests to change job acceptance.
type UpdateTechnicianAvailabilityHandler struct {
	update *app.UpdateAvailability
}

// NewUpdateTechnicianAvailabilityHandler injects the use case that applies availability rules.
func NewUpdateTechnicianAvailabilityHandler(update *app.UpdateAvailability) *UpdateTechnicianAvailabilityHandler {
	return &UpdateTechnicianAvailabilityHandler{update: update}
}

type updateTechnicianAvailabilityRequest struct {
	AcceptingJobs *bool `json:"accepting_jobs"`
}

func (h *UpdateTechnicianAvailabilityHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.Header().Set("Allow", http.MethodPut)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "technician ID is required")
		return
	}

	var req updateTechnicianAvailabilityRequest
	decoder := json.NewDecoder(r.Body)
	// A pointer allows false to be accepted while still detecting an omitted field.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}
	if req.AcceptingJobs == nil {
		writeError(w, http.StatusBadRequest, "accepting_jobs is required")
		return
	}

	updated, err := h.update.Execute(r.Context(), id, app.UpdateAvailabilityInput{
		AcceptingJobs: *req.AcceptingJobs,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not update technician availability")
		return
	}
	writeTechnicianResponse(w, http.StatusOK, updated)
}

// ListTechniciansHandler translates HTTP filters into a technician listing request.
type ListTechniciansHandler struct {
	list *app.ListTechnicians
}

// NewListTechniciansHandler injects the use case that validates filters and retrieves technicians.
func NewListTechniciansHandler(list *app.ListTechnicians) *ListTechniciansHandler {
	return &ListTechniciansHandler{list: list}
}

type listTechniciansResponse struct {
	Technicians []registerTechnicianResponse `json:"technicians"`
}

func (h *ListTechniciansHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var statusFilter *string
	// Preserve absence as nil so it remains distinct from an explicitly empty query value.
	if value, ok := r.URL.Query()["status"]; ok {
		status := ""
		if len(value) > 0 {
			status = value[0]
		}
		statusFilter = &status
	}
	var acceptingJobsFilter *bool
	// Parse only when supplied; false is a meaningful filter, not an absent value.
	if value, ok := r.URL.Query()["accepting_jobs"]; ok {
		if len(value) == 0 || (value[0] != "true" && value[0] != "false") {
			writeError(w, http.StatusBadRequest, "accepting_jobs must be true or false")
			return
		}
		acceptingJobs, err := strconv.ParseBool(value[0])
		if err != nil {
			writeError(w, http.StatusBadRequest, "accepting_jobs must be true or false")
			return
		}
		acceptingJobsFilter = &acceptingJobs
	}

	technicians, err := h.list.Execute(r.Context(), app.ListTechniciansInput{
		StatusFilter:        statusFilter,
		AcceptingJobsFilter: acceptingJobsFilter,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not list technicians")
		return
	}

	response := listTechniciansResponse{Technicians: make([]registerTechnicianResponse, 0, len(technicians))}
	for _, technician := range technicians {
		response.Technicians = append(response.Technicians, registerTechnicianResponse{
			ID:            technician.ID,
			Name:          technician.Name,
			Latitude:      technician.Latitude,
			Longitude:     technician.Longitude,
			Status:        technician.Status,
			AcceptingJobs: technician.AcceptingJobs,
			CreatedAt:     technician.CreatedAt,
			UpdatedAt:     technician.UpdatedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func writeTechnicianResponse(w http.ResponseWriter, status int, technician domain.Technician) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(registerTechnicianResponse{
		ID:            technician.ID,
		Name:          technician.Name,
		Latitude:      technician.Latitude,
		Longitude:     technician.Longitude,
		Status:        technician.Status,
		AcceptingJobs: technician.AcceptingJobs,
		CreatedAt:     technician.CreatedAt,
		UpdatedAt:     technician.UpdatedAt,
	})
}

func writeTechnicianError(w http.ResponseWriter, err error, internalMessage string) {
	// Expose expected domain errors while keeping unexpected infrastructure details private.
	switch {
	case errors.Is(err, domain.ErrInvalidTechnician), errors.Is(err, domain.ErrInvalidTechnicianID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrTechnicianNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, internalMessage)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	http.Error(w, message, status)
}
