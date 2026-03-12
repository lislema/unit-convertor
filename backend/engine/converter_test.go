package engine

import (
	"testing"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		name      string
		from      string
		to        string
		value     float64
		want      float64
		wantErr   bool
		errString string
	}{
		{
			name:  "meter to kilometer",
			from:  "meter",
			to:    "kilometer",
			value: 1000,
			want:  1,
		},
		{
			name:  "kilometer to meter",
			from:  "kilometer",
			to:    "meter",
			value: 1,
			want:  1000,
		},
		{
			name:      "unknown source unit",
			from:      "unknown",
			to:        "meter",
			value:     1,
			wantErr:   true,
			errString: "unknown source unit",
		},
		{
			name:      "unknown target unit",
			from:      "meter",
			to:        "unknown",
			value:     1,
			wantErr:   true,
			errString: "unknown target unit",
		},
		{
			name:      "incompatible dimensions (meter to kilogram)",
			from:      "meter",
			to:        "kilogram",
			value:     1,
			wantErr:   true,
			errString: "incompatible dimensions",
		},
		// Temperature cases
		{
			name:  "celsius to kelvin",
			from:  "celsius",
			to:    "kelvin",
			value: 0,
			want:  273.15,
		},
		{
			name:  "kelvin to celsius",
			from:  "kelvin",
			to:    "celsius",
			value: 273.15,
			want:  0,
		},
		{
			name:  "fahrenheit to celsius",
			from:  "fahrenheit",
			to:    "celsius",
			value: 32,
			want:  0,
		},
		{
			name:  "celsius to fahrenheit",
			from:  "celsius",
			to:    "fahrenheit",
			value: 0,
			want:  32,
		},
		{
			name:  "rankine to kelvin",
			from:  "rankine",
			to:    "kelvin",
			value: 1.8,
			want:  1.0,
		},
		{
			name:  "kelvin to rankine",
			from:  "kelvin",
			to:    "rankine",
			value: 1.0,
			want:  1.8,
		},
		{
			name:      "temperature to non-temperature",
			from:      "celsius",
			to:        "meter",
			value:     0,
			wantErr:   true,
			errString: "incompatible dimensions",
		},
		{
			name:    "unsupported temperature unit (mocking required if we had more, but let's test force error)",
			from:    "celsius",
			to:      "kelvin",
			value:   0,
			want:    273.15,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.from, tt.to, tt.value)
			if (err != nil) != tt.wantErr {
				t.Errorf("Convert() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err.Error() != tt.errString {
					t.Errorf("Convert() error = %v, want %v", err.Error(), tt.errString)
				}
				return
			}
			if got != tt.want {
				t.Errorf("Convert() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTemperatureEdgeCases(t *testing.T) {
	// These tests target the default cases in switch statements for temperature
	// To reach "unsupported temperature unit", we'd need a unit with Theta=1 that isn't in the switch.
	// Let's add a temporary unit to the registry to test this.

	Units["fake_temp"] = Unit{Name: "fake_temp", Factor: 1, Dim: Dimension{Theta: 1}}
	defer delete(Units, "fake_temp")

	_, err := Convert("fake_temp", "kelvin", 10)
	if err == nil || err.Error() != "unsupported temperature unit" {
		t.Errorf("Expected unsupported temperature unit error from, got %v", err)
	}

	_, err = Convert("kelvin", "fake_temp", 10)
	if err == nil || err.Error() != "unsupported temperature unit" {
		t.Errorf("Expected unsupported temperature unit error to, got %v", err)
	}
}
