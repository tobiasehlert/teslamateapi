package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCarsChargesCostResponses(t *testing.T) {
	previousDB, previousToken, previousHeader := db, envToken, apiTokenHeaderName
	t.Cleanup(func() {
		db, envToken, apiTokenHeaderName = previousDB, previousToken, previousHeader
	})
	envToken, apiTokenHeaderName = "test-token", "Authorization"
	t.Setenv("API_TOKEN_DISABLE", "false")

	// closed database, so requests that pass validation fail with a database error
	closedDB, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := closedDB.Close(); err != nil {
		t.Fatal(err)
	}
	db = closedDB

	router := gin.New()
	router.PUT("/cars/:CarID/charges/:ChargeID/cost", TeslaMateAPICarsChargesCostV1)

	const (
		validPath    = "/cars/1/charges/1/cost"
		validAuth    = "Bearer test-token"
		validBody    = `{"cost": 12.34}`
		errBody      = "request body invalid"
		errMissing   = "cost is required"
		errNotNumber = "cost must be a number or null"
		errRange     = "cost must be between 0 and 999999999999.99"
		errDatabase  = "Unable to update charge cost."
	)
	tests := []struct {
		name       string
		enabled    string
		auth       string
		path       string
		body       string
		wantStatus int
		wantError  string
	}{
		{"disabled by default", "", validAuth, validPath, validBody, http.StatusForbidden, "You are not allowed to edit charge cost"},
		{"disabled", "false", validAuth, validPath, validBody, http.StatusForbidden, "You are not allowed to edit charge cost"},
		{"missing token", "true", "", validPath, validBody, http.StatusUnauthorized, "failed validation"},
		{"wrong token", "true", "Bearer wrong", validPath, validBody, http.StatusUnauthorized, "header authorization bearer token invalid"},
		{"zero car id", "true", validAuth, "/cars/0/charges/1/cost", validBody, http.StatusBadRequest, "CarID invalid"},
		{"negative car id", "true", validAuth, "/cars/-1/charges/1/cost", validBody, http.StatusBadRequest, "CarID invalid"},
		{"non-numeric car id", "true", validAuth, "/cars/abc/charges/1/cost", validBody, http.StatusBadRequest, "CarID invalid"},
		{"out of range car id", "true", validAuth, "/cars/32768/charges/1/cost", validBody, http.StatusBadRequest, "CarID invalid"},
		{"zero charge id", "true", validAuth, "/cars/1/charges/0/cost", validBody, http.StatusBadRequest, "ChargeID invalid"},
		{"negative charge id", "true", validAuth, "/cars/1/charges/-1/cost", validBody, http.StatusBadRequest, "ChargeID invalid"},
		{"non-numeric charge id", "true", validAuth, "/cars/1/charges/current/cost", validBody, http.StatusBadRequest, "ChargeID invalid"},
		{"out of range charge id", "true", validAuth, "/cars/1/charges/2147483648/cost", validBody, http.StatusBadRequest, "ChargeID invalid"},
		{"empty body", "true", validAuth, validPath, "", http.StatusBadRequest, errBody},
		{"malformed body", "true", validAuth, validPath, `{"cost": `, http.StatusBadRequest, errBody},
		{"trailing data", "true", validAuth, validPath, `{"cost": 1} 2`, http.StatusBadRequest, errBody},
		{"array body", "true", validAuth, validPath, `[12.34]`, http.StatusBadRequest, errBody},
		{"null body", "true", validAuth, validPath, `null`, http.StatusBadRequest, errMissing},
		{"missing cost", "true", validAuth, validPath, `{"price": 1}`, http.StatusBadRequest, errMissing},
		{"string cost", "true", validAuth, validPath, `{"cost": "12.34"}`, http.StatusBadRequest, errNotNumber},
		{"boolean cost", "true", validAuth, validPath, `{"cost": true}`, http.StatusBadRequest, errNotNumber},
		{"object cost", "true", validAuth, validPath, `{"cost": {}}`, http.StatusBadRequest, errNotNumber},
		{"overflowing cost", "true", validAuth, validPath, `{"cost": 1e999}`, http.StatusBadRequest, errNotNumber},
		{"negative cost", "true", validAuth, validPath, `{"cost": -0.01}`, http.StatusBadRequest, errRange},
		{"cost above maximum", "true", validAuth, validPath, `{"cost": 1000000000000}`, http.StatusBadRequest, errRange},
		{"cost above maximum after rounding", "true", validAuth, validPath, `{"cost": 999999999999.995}`, http.StatusBadRequest, errRange},
		{"database error", "true", validAuth, validPath, validBody, http.StatusInternalServerError, errDatabase},
		{"database error with null cost", "true", validAuth, validPath, `{"cost": null}`, http.StatusInternalServerError, errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENABLE_CHARGE_COST_EDIT", tt.enabled)
			req := httptest.NewRequest(http.MethodPut, tt.path, strings.NewReader(tt.body))
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			var response struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}
			if recorder.Code != tt.wantStatus || response.Error != tt.wantError {
				t.Errorf("response = %d %q, want %d %q", recorder.Code, response.Error, tt.wantStatus, tt.wantError)
			}
		})
	}
}
