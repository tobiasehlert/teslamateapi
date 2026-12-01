package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidateAuthToken(t *testing.T) {
	previousToken, previousHeader := envToken, apiTokenHeaderName
	t.Cleanup(func() {
		envToken, apiTokenHeaderName = previousToken, previousHeader
	})
	envToken = "test-token"

	tests := []struct {
		name        string
		headerName  string
		headerValue string
		query       string
		disabled    string
		wantValid   bool
		wantError   string
	}{
		{name: "valid bearer", headerName: "Authorization", headerValue: "Bearer test-token", wantValid: true},
		{name: "invalid bearer", headerName: "Authorization", headerValue: "Bearer wrong", wantError: "header authorization bearer token invalid"},
		{name: "malformed bearer", headerName: "Authorization", headerValue: "test-token", wantError: "header authorization bearer token is not proper formatted"},
		{name: "empty bearer", headerName: "Authorization", headerValue: "Bearer ", wantError: "header authorization bearer token is empty"},
		{name: "custom header", headerName: "X-API-Token", headerValue: " test-token ", wantValid: true},
		{name: "invalid custom header", headerName: "X-API-Token", headerValue: "wrong", wantError: "header token invalid"},
		{name: "query token", headerName: "Authorization", query: "?token=test-token", wantValid: true},
		{name: "invalid query token", headerName: "Authorization", query: "?token=wrong", wantError: "param token invalid"},
		{name: "header takes precedence", headerName: "Authorization", headerValue: "Bearer wrong", query: "?token=test-token", wantError: "header authorization bearer token invalid"},
		{name: "missing token", headerName: "Authorization", wantError: "failed validation"},
		{name: "disabled authentication", headerName: "Authorization", disabled: "true", wantValid: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("API_TOKEN_DISABLE", tt.disabled)
			apiTokenHeaderName = tt.headerName
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodGet, "/"+tt.query, nil)
			if tt.headerValue != "" {
				c.Request.Header.Set(tt.headerName, tt.headerValue)
			}
			valid, errMsg := validateAuthToken(c)
			if valid != tt.wantValid || errMsg != tt.wantError {
				t.Errorf("validateAuthToken() = (%t, %q), want (%t, %q)", valid, errMsg, tt.wantValid, tt.wantError)
			}
		})
	}
}

func TestCheckAuthTokenRejectsEmptyConfiguredToken(t *testing.T) {
	previousToken := envToken
	t.Cleanup(func() { envToken = previousToken })
	envToken = ""
	if checkAuthToken("") {
		t.Fatal("an empty configured token must not authenticate")
	}
}
