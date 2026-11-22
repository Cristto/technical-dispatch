package kafka

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	apptechnician "github.com/Cristto/technical-dispatch/internal/application/technician"
	domain "github.com/Cristto/technical-dispatch/internal/domain/technician"
)

const technicianUnavailableEventType = "technician.unavailable"

var (
	// ErrInvalidEvent marks a permanently invalid event that can be logged and committed.
	ErrInvalidEvent = errors.New("invalid technician event")
	// ErrIgnoredEvent marks a valid event type this UC04.1 consumer does not handle.
	ErrIgnoredEvent = errors.New("ignored event type")
)

type technicianEventHeader struct {
	EventType string `json:"eventType"`
}

type technicianUnavailableEvent struct {
	EventID    string `json:"eventId"`
	EventType  string `json:"eventType"`
	OccurredAt string `json:"occurredAt"`
	Data       struct {
		TechnicianID string `json:"technicianId"`
	} `json:"data"`
}

// TechnicianUnavailableHandler validates technician.unavailable events and
// delegates all state changes to the existing MarkUnavailable use case.
type TechnicianUnavailableHandler struct {
	markUnavailable *apptechnician.MarkUnavailable
}

// NewTechnicianUnavailableHandler injects the existing application use case.
func NewTechnicianUnavailableHandler(markUnavailable *apptechnician.MarkUnavailable) *TechnicianUnavailableHandler {
	return &TechnicianUnavailableHandler{markUnavailable: markUnavailable}
}

// Handle validates one event and applies its business operation.
func (h *TechnicianUnavailableHandler) Handle(ctx context.Context, payload []byte) error {
	var header technicianEventHeader
	if err := json.Unmarshal(payload, &header); err != nil {
		return fmt.Errorf("%w: decode JSON envelope: %v", ErrInvalidEvent, err)
	}
	if strings.TrimSpace(header.EventType) == "" {
		return fmt.Errorf("%w: eventType is required", ErrInvalidEvent)
	}
	if header.EventType != technicianUnavailableEventType {
		return fmt.Errorf("%w: %q", ErrIgnoredEvent, header.EventType)
	}

	var event technicianUnavailableEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("%w: decode technician.unavailable event: %v", ErrInvalidEvent, err)
	}
	if strings.TrimSpace(event.EventID) == "" {
		return fmt.Errorf("%w: eventId is required", ErrInvalidEvent)
	}
	if _, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(event.OccurredAt)); err != nil {
		return fmt.Errorf("%w: occurredAt must be RFC3339: %v", ErrInvalidEvent, err)
	}
	technicianID := strings.TrimSpace(event.Data.TechnicianID)
	if !isUUID(technicianID) {
		return fmt.Errorf("%w: data.technicianId must be a UUID", ErrInvalidEvent)
	}

	if _, err := h.markUnavailable.Execute(ctx, technicianID); err != nil {
		if errors.Is(err, domain.ErrTechnicianNotFound) {
			return fmt.Errorf("%w: technician %s does not exist", ErrInvalidEvent, technicianID)
		}
		return fmt.Errorf("mark technician unavailable: %w", err)
	}
	return nil
}

func isUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	compact := strings.ReplaceAll(value, "-", "")
	if len(compact) != 32 {
		return false
	}
	_, err := hex.DecodeString(compact)
	return err == nil
}
