package main

import (
	"database/sql"
	"encoding/json"
	"testing"
)

func TestNullableJSON(t *testing.T) {
	tests := []struct {
		name  string
		value interface{}
		want  string
	}{
		{"null integer", &NullInt64{}, "null"},
		{"zero integer", &NullInt64{sql.NullInt64{Int64: 0, Valid: true}}, "0"},
		{"integer", &NullInt64{sql.NullInt64{Int64: 42, Valid: true}}, "42"},
		{"null integer value", NullInt64{}, "null"},
		{"integer value", NullInt64{sql.NullInt64{Int64: 42, Valid: true}}, "42"},
		{"null boolean", &NullBool{}, "null"},
		{"false boolean", &NullBool{sql.NullBool{Bool: false, Valid: true}}, "false"},
		{"true boolean", &NullBool{sql.NullBool{Bool: true, Valid: true}}, "true"},
		{"null float", &NullFloat64{}, "null"},
		{"zero float", &NullFloat64{sql.NullFloat64{Float64: 0, Valid: true}}, "0"},
		{"float", &NullFloat64{sql.NullFloat64{Float64: 12.5, Valid: true}}, "12.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("JSON = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestNullStringDatabaseConversion(t *testing.T) {
	tests := []struct {
		name      string
		input     interface{}
		want      NullString
		wantValue interface{}
		wantError bool
	}{
		{name: "null", input: nil, wantValue: nil},
		{name: "empty", input: "", wantValue: nil},
		{name: "text", input: "Roadster", want: "Roadster", wantValue: "Roadster"},
		{name: "invalid type", input: 42, want: "previous", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := NullString("previous")
			err := value.Scan(tt.input)
			if (err != nil) != tt.wantError {
				t.Fatalf("Scan(%v) error = %v, wantError %t", tt.input, err, tt.wantError)
			}
			if value != tt.want {
				t.Errorf("Scan(%v) = %q, want %q", tt.input, value, tt.want)
			}
			if tt.wantError {
				return
			}
			got, err := value.Value()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.wantValue {
				t.Errorf("Value() = %v, want %v", got, tt.wantValue)
			}
		})
	}
}
