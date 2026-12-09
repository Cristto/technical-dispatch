package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	appassignment "github.com/Cristto/technical-dispatch/internal/application/assignment"
	assignmentdomain "github.com/Cristto/technical-dispatch/internal/domain/assignment"
)

// ListAssignmentsHandler translates HTTP filters into an assignment history query.
type ListAssignmentsHandler struct {
	list *appassignment.ListAssignments
}

func NewListAssignmentsHandler(list *appassignment.ListAssignments) *ListAssignmentsHandler {
	return &ListAssignmentsHandler{list: list}
}

type assignmentResponse struct {
	ID            string     `json:"id"`
	JobID         string     `json:"job_id"`
	TechnicianID  string     `json:"technician_id"`
	AssignedAt    time.Time  `json:"assigned_at"`
	ReleasedAt    *time.Time `json:"released_at"`
	ReleaseReason *string    `json:"release_reason"`
}

type listAssignmentsResponse struct {
	Assignments []assignmentResponse `json:"assignments"`
}

func (h *ListAssignmentsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	query := r.URL.Query()
	activeValue, err := singleQueryValue(query, "active")
	if err != nil {
		writeError(w, http.StatusBadRequest, "active must be supplied once")
		return
	}
	var activeFilter *bool
	if activeValue != nil {
		if *activeValue != "true" && *activeValue != "false" {
			writeError(w, http.StatusBadRequest, "active must be true or false")
			return
		}
		active := *activeValue == "true"
		activeFilter = &active
	}

	jobID, err := singleQueryValue(query, "job_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "job_id must be supplied once")
		return
	}
	technicianID, err := singleQueryValue(query, "technician_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "technician_id must be supplied once")
		return
	}
	releaseReason, err := singleQueryValue(query, "release_reason")
	if err != nil {
		writeError(w, http.StatusBadRequest, "release_reason must be supplied once")
		return
	}

	assignments, err := h.list.Execute(r.Context(), appassignment.ListAssignmentsInput{
		Active:        activeFilter,
		JobID:         jobID,
		TechnicianID:  technicianID,
		ReleaseReason: releaseReason,
	})
	if err != nil {
		if errors.Is(err, assignmentdomain.ErrInvalidFilter) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, "could not list assignments")
		}
		return
	}

	response := listAssignmentsResponse{Assignments: make([]assignmentResponse, 0, len(assignments))}
	for _, assignment := range assignments {
		response.Assignments = append(response.Assignments, assignmentResponse{
			ID:            assignment.ID,
			JobID:         assignment.JobID,
			TechnicianID:  assignment.TechnicianID,
			AssignedAt:    assignment.AssignedAt,
			ReleasedAt:    assignment.ReleasedAt,
			ReleaseReason: assignment.ReleaseReason,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func singleQueryValue(query map[string][]string, key string) (*string, error) {
	values, exists := query[key]
	if !exists {
		return nil, nil
	}
	if len(values) != 1 {
		return nil, errors.New("query parameter must be supplied once")
	}
	value := values[0]
	return &value, nil
}
