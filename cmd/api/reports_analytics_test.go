package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test Reports Endpoints
func TestReportsEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "Get officer training summary without auth",
			method:         http.MethodGet,
			url:            "/v1/reports/officers/1/summary",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get formation reports without auth",
			method:         http.MethodGet,
			url:            "/v1/reports/formations",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get course statistics without auth",
			method:         http.MethodGet,
			url:            "/v1/reports/courses",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get facilitator workload without auth",
			method:         http.MethodGet,
			url:            "/v1/reports/facilitators",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get regional statistics without auth",
			method:         http.MethodGet,
			url:            "/v1/reports/regions",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.url, nil)
			assert.NoError(t, err)

			rr := executeRequest(app, req)
			assert.Equal(t, tt.expectedStatus, rr.Code, tt.description)
		})
	}
}

// Test Analytics Endpoints
func TestAnalyticsEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "Get training trends without auth",
			method:         http.MethodGet,
			url:            "/v1/analytics/trends",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get popular courses without auth",
			method:         http.MethodGet,
			url:            "/v1/analytics/popular-courses",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get training gaps without auth",
			method:         http.MethodGet,
			url:            "/v1/analytics/training-gaps",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get top performers without auth",
			method:         http.MethodGet,
			url:            "/v1/analytics/top-performers",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get upcoming sessions without auth",
			method:         http.MethodGet,
			url:            "/v1/analytics/upcoming-sessions",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.url, nil)
			assert.NoError(t, err)

			rr := executeRequest(app, req)
			assert.Equal(t, tt.expectedStatus, rr.Code, tt.description)
		})
	}
}

// Test Reference Data Endpoints
func TestReferenceDataEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "Get regions without auth",
			method:         http.MethodGet,
			url:            "/v1/regions",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get formations without auth",
			method:         http.MethodGet,
			url:            "/v1/formations",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get postings without auth",
			method:         http.MethodGet,
			url:            "/v1/postings",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get ranks without auth",
			method:         http.MethodGet,
			url:            "/v1/ranks",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.url, nil)
			assert.NoError(t, err)

			rr := executeRequest(app, req)
			assert.Equal(t, tt.expectedStatus, rr.Code, tt.description)
		})
	}
}
