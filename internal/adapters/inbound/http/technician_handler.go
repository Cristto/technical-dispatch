package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/Cristto/technical-dispatch/internal/application/ports/inbound"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

type RegisterTechnicianHandler struct {
	register inbound.RegisterTechnician
}

func NewRegisterTechnicianHandler(register inbound.RegisterTechnician) *RegisterTechnicianHandler {
	return &RegisterTechnicianHandler{register: register}
}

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

	registered, err := h.register.Execute(r.Context(), inbound.RegisterTechnicianInput{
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

type UpdateTechnicianLocationHandler struct {
	update inbound.UpdateTechnicianLocation
}

func NewUpdateTechnicianLocationHandler(update inbound.UpdateTechnicianLocation) *UpdateTechnicianLocationHandler {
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

	updated, err := h.update.Execute(r.Context(), id, inbound.UpdateTechnicianLocationInput{
		Latitude:  *req.Latitude,
		Longitude: *req.Longitude,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not update technician location")
		return
	}
	writeTechnicianResponse(w, http.StatusOK, updated)
}

type UpdateTechnicianAvailabilityHandler struct {
	update inbound.UpdateTechnicianAvailability
}

func NewUpdateTechnicianAvailabilityHandler(update inbound.UpdateTechnicianAvailability) *UpdateTechnicianAvailabilityHandler {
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

	updated, err := h.update.Execute(r.Context(), id, inbound.UpdateTechnicianAvailabilityInput{
		AcceptingJobs: *req.AcceptingJobs,
	})
	if err != nil {
		writeTechnicianError(w, err, "could not update technician availability")
		return
	}
	writeTechnicianResponse(w, http.StatusOK, updated)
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
