package technician

import (
	"errors"
	"math"
	"testing"
)

func TestTechnicianValidate(t *testing.T) {
	tests := []struct {
		name    string
		tech    Technician
		wantErr bool
	}{
		{name: "valid boundary coordinates", tech: Technician{Name: "Ada", Latitude: 90, Longitude: -180}},
		{name: "blank name", tech: Technician{Name: " \t", Latitude: 0, Longitude: 0}, wantErr: true},
		{name: "name too long", tech: Technician{Name: string(make([]byte, 151)), Latitude: 0, Longitude: 0}, wantErr: true},
		{name: "latitude out of range", tech: Technician{Name: "Ada", Latitude: 90.1, Longitude: 0}, wantErr: true},
		{name: "longitude out of range", tech: Technician{Name: "Ada", Latitude: 0, Longitude: -180.1}, wantErr: true},
		{name: "non-finite coordinate", tech: Technician{Name: "Ada", Latitude: math.NaN(), Longitude: 0}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tech.Validate()
			if tt.wantErr && !errors.Is(err, ErrInvalidTechnician) {
				t.Fatalf("Validate() error = %v, want invalid technician", err)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
}
