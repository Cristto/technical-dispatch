package job

import (
	"errors"
	"math"
	"testing"
)

func TestJobValidate(t *testing.T) {
	tests := []struct {
		name    string
		job     Job
		wantErr bool
	}{
		{
			name:    "valid job",
			job:     Job{Latitude: 40.4, Longitude: -3.7, RequiredTechnicians: 2, Status: StatusPending},
			wantErr: false,
		},
		{
			name:    "minimum technicians",
			job:     Job{Latitude: 0, Longitude: 0, RequiredTechnicians: 1, Status: StatusPending},
			wantErr: false,
		},
		{
			name:    "zero technicians",
			job:     Job{Latitude: 0, Longitude: 0, RequiredTechnicians: 0, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "negative technicians",
			job:     Job{Latitude: 0, Longitude: 0, RequiredTechnicians: -1, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "latitude out of range",
			job:     Job{Latitude: 91, Longitude: 0, RequiredTechnicians: 1, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "longitude out of range",
			job:     Job{Latitude: 0, Longitude: -181, RequiredTechnicians: 1, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "nan latitude",
			job:     Job{Latitude: math.NaN(), Longitude: 0, RequiredTechnicians: 1, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "inf longitude",
			job:     Job{Latitude: 0, Longitude: math.Inf(1), RequiredTechnicians: 1, Status: StatusPending},
			wantErr: true,
		},
		{
			name:    "invalid status",
			job:     Job{Latitude: 0, Longitude: 0, RequiredTechnicians: 1, Status: "BROKEN"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.job.Validate()
			if tt.wantErr && !errors.Is(err, ErrInvalidJob) {
				t.Fatalf("Validate() error = %v, want invalid job", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
}

func TestValidateStatus(t *testing.T) {
	tests := []struct {
		status  string
		wantErr bool
	}{
		{StatusPending, false},
		{StatusAssigned, false},
		{StatusInProgress, false},
		{StatusReassignmentRequired, false},
		{StatusCompleted, false},
		{StatusCancelled, false},
		{"UNKNOWN", true},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			err := ValidateStatus(tt.status)
			if tt.wantErr && err == nil {
				t.Fatal("ValidateStatus() error = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateStatus() error = %v", err)
			}
		})
	}
}

func TestValidateCoordinates(t *testing.T) {
	tests := []struct {
		name      string
		latitude  float64
		longitude float64
		wantErr   bool
	}{
		{"valid center", 0, 0, false},
		{"north pole", 90, 0, false},
		{"south pole", -90, 0, false},
		{"prime meridian", 0, 0, false},
		{"anti-meridian", 0, -180, false},
		{"date line", 0, 180, false},
		{"latitude too high", 90.1, 0, true},
		{"latitude too low", -90.1, 0, true},
		{"longitude too high", 0, 180.1, true},
		{"longitude too low", 0, -180.1, true},
		{"nan latitude", math.NaN(), 0, true},
		{"nan longitude", 0, math.NaN(), true},
		{"inf latitude", math.Inf(1), 0, true},
		{"inf longitude", 0, math.Inf(-1), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCoordinates(tt.latitude, tt.longitude)
			if tt.wantErr && !errors.Is(err, ErrInvalidJob) {
				t.Fatalf("ValidateCoordinates() error = %v, want invalid job", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateCoordinates() error = %v", err)
			}
		})
	}
}

func TestStatusValues(t *testing.T) {
	values := StatusValues()
	if len(values) != 6 {
		t.Fatalf("StatusValues() length = %d, want 6", len(values))
	}
	for _, s := range values {
		if err := ValidateStatus(s); err != nil {
			t.Errorf("StatusValues() contains invalid status %q", s)
		}
	}
}
