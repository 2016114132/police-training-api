package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test Training Courses Endpoints
func TestTrainingCoursesEndpoints(t *testing.T) {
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
			name:           "List courses without auth",
			method:         http.MethodGet,
			url:            "/v1/courses",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get course without auth",
			method:         http.MethodGet,
			url:            "/v1/courses/1",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:   "Create course without auth",
			method: http.MethodPost,
			url:    "/v1/courses",
			body: map[string]interface{}{
				"course_name":  "Firearms Training",
				"category":     "Mandatory",
				"credit_hours": 28.0,
			},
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

// Test Training Sessions Endpoints
func TestTrainingSessionsEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "List sessions without auth",
			method:         http.MethodGet,
			url:            "/v1/sessions",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get session without auth",
			method:         http.MethodGet,
			url:            "/v1/sessions/1",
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

// Test Facilitators Endpoints
func TestFacilitatorsEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "List facilitators without auth",
			method:         http.MethodGet,
			url:            "/v1/facilitators",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get facilitator without auth",
			method:         http.MethodGet,
			url:            "/v1/facilitators/1",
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

// Test Officer Training Endpoints
func TestOfficerTrainingEndpoints(t *testing.T) {
	app := newTestApplication(t)

	tests := []struct {
		name           string
		method         string
		url            string
		expectedStatus int
		description    string
	}{
		{
			name:           "List training records without auth",
			method:         http.MethodGet,
			url:            "/v1/training",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get officer training history without auth",
			method:         http.MethodGet,
			url:            "/v1/officers/1/training-records",
			expectedStatus: http.StatusUnauthorized,
			description:    "Should return 401 when no authentication provided",
		},
		{
			name:           "Get session enrollments without auth",
			method:         http.MethodGet,
			url:            "/v1/sessions/1/enrollments",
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
