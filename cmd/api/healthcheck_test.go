package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHealthcheckHandler(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		expectedStatus int
		checkBody      bool
	}{
		{
			name:           "Healthcheck returns 200 OK",
			expectedStatus: http.StatusOK,
			checkBody:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, "/v1/healthcheck", nil)
			assert.NoError(t, err)

			rr := executeRequest(app, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.checkBody {
				response := parseJSONResponse(t, rr.Body)

				assert.Contains(t, response, "status")
				assert.Equal(t, "available", response["status"])

				assert.Contains(t, response, "system_info")
				systemInfo := response["system_info"].(map[string]interface{})
				assert.Contains(t, systemInfo, "environment")
				assert.Contains(t, systemInfo, "version")
			}
		})
	}
}
