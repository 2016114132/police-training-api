package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test Officers Endpoint Routing and Status Codes
func TestOfficersEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		body           map[string]interface{}
		expectedStatus int
		description    string
	}{
		{
			name:           "List officers without auth",
			method:         http.MethodGet,
			url:            "/v1/officers",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get officer without auth",
			method:         http.MethodGet,
			url:            "/v1/officers/1",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:   "Create officer without auth",
			method: http.MethodPost,
			url:    "/v1/officers",
			body: map[string]interface{}{
				"first_name": "John",
				"last_name":  "Doe",
			},
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:   "Update officer without auth",
			method: http.MethodPatch,
			url:    "/v1/officers/1",
			body: map[string]interface{}{
				"first_name": "Jane",
			},
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Delete officer without auth",
			method:         http.MethodDelete,
			url:            "/v1/officers/1",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			var err error

			if tt.body != nil {
				req, err = createJSONRequest(tt.method, tt.url, tt.body)
			} else {
				req, err = http.NewRequest(tt.method, tt.url, nil)
			}
			assert.NoError(t, err)

			rr := executeRequest(app, req)

			assert.Equal(t, tt.expectedStatus, rr.Code, tt.description)
		})
	}
}
