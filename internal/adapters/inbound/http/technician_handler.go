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
		if errors.Is(err, domain.ErrInvalidTechnician) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "could not register technician")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(registerTechnicianResponse{
		ID:            registered.ID,
		Name:          registered.Name,
		Latitude:      registered.Latitude,
		Longitude:     registered.Longitude,
		Status:        registered.Status,
		AcceptingJobs: registered.AcceptingJobs,
		CreatedAt:     registered.CreatedAt,
		UpdatedAt:     registered.UpdatedAt,
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	http.Error(w, message, status)
}
