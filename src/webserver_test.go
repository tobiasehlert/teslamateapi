package main

import (
	"testing"
	"time"
)

func TestParseDateParam(t *testing.T) {
	previousTimezone := appUsersTimezone
	t.Cleanup(func() { appUsersTimezone = previousTimezone })
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	appUsersTimezone = location

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr string
	}{
		{name: "empty", input: "", want: ""},
		{name: "UTC", input: "2025-01-02T03:04:05Z", want: "2025-01-02T03:04:05Z"},
		{name: "offset", input: "2025-01-02T03:04:05+02:00", want: "2025-01-02T01:04:05Z"},
		{name: "local winter", input: "2025-01-02 03:04:05", want: "2025-01-02T02:04:05Z"},
		{name: "local summer", input: "2025-07-02T03:04:05", want: "2025-07-02T01:04:05Z"},
		{name: "invalid date", input: "2025-02-30", wantErr: "invalid date format: 2025-02-30, please use RFC3339 format"},
		{name: "sanitized error", input: "bad\nvalue\t", wantErr: `invalid date format: bad\nvalue\t, please use RFC3339 format`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDateParam(tt.input)
			if got != tt.want {
				t.Errorf("parseDateParam(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("parseDateParam(%q) returned unexpected error: %v", tt.input, err)
				}
			} else if err == nil || err.Error() != tt.wantErr {
				t.Errorf("parseDateParam(%q) error = %v, want %q", tt.input, err, tt.wantErr)
			}
		})
	}
}
