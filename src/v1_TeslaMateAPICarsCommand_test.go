package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCarsCommandResponses(t *testing.T) {
	previousAllowList, previousToken, previousHeader := allowList, envToken, apiTokenHeaderName
	t.Cleanup(func() {
		allowList, envToken, apiTokenHeaderName = previousAllowList, previousToken, previousHeader
	})
	allowList = []string{"/command/flash_lights"}
	envToken, apiTokenHeaderName = "test-token", "Authorization"
	t.Setenv("API_TOKEN_DISABLE", "false")

	router := gin.New()
	router.GET("/cars/:CarID/command", TeslaMateAPICarsCommandV1)
	router.POST("/cars/:CarID/command/:Command", TeslaMateAPICarsCommandV1)
	router.POST("/cars/:CarID/wake_up", TeslaMateAPICarsCommandV1)

	tests := []struct {
		name       string
		method     string
		path       string
		enabled    string
		auth       string
		wantStatus int
		wantBody   map[string]interface{}
	}{
		{
			name: "commands disabled", method: http.MethodGet, path: "/cars/1/command",
			enabled: "false", wantStatus: http.StatusForbidden,
			wantBody: map[string]interface{}{"error": "You are not allowed to access commands"},
		},
		{
			name: "list enabled commands", method: http.MethodGet, path: "/cars/1/command",
			enabled: "true", wantStatus: http.StatusOK,
			wantBody: map[string]interface{}{"enabled_commands": []interface{}{"/command/flash_lights"}},
		},
		{
			name: "missing token", method: http.MethodPost, path: "/cars/1/command/flash_lights",
			enabled: "true", wantStatus: http.StatusUnauthorized,
			wantBody: map[string]interface{}{"error": "failed validation"},
		},
		{
			name: "invalid car id", method: http.MethodPost, path: "/cars/0/command/flash_lights",
			enabled: "true", auth: "Bearer test-token", wantStatus: http.StatusBadRequest,
			wantBody: map[string]interface{}{"error": "CarID invalid"},
		},
		{
			name: "disallowed command", method: http.MethodPost, path: "/cars/1/command/door_unlock",
			enabled: "true", auth: "Bearer test-token", wantStatus: http.StatusUnauthorized,
			wantBody: map[string]interface{}{"error": "unauthorized"},
		},
		{
			name: "disallowed wake up", method: http.MethodPost, path: "/cars/1/wake_up",
			enabled: "true", auth: "Bearer test-token", wantStatus: http.StatusUnauthorized,
			wantBody: map[string]interface{}{"error": "unauthorized"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENABLE_COMMANDS", tt.enabled)
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			var body map[string]interface{}
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON response: %v", err)
			}
			if !reflect.DeepEqual(body, tt.wantBody) {
				t.Errorf("body = %#v, want %#v", body, tt.wantBody)
			}
		})
	}
}
