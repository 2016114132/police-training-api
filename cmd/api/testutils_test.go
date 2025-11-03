package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/2016114132/police-training-api/internal/data"
)

var (
	testAppInstance *testApp
	testAppOnce     sync.Once
)

// newTestLogger creates a test logger
func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

// testApp holds the test application with cached router
type testApp struct {
	*application
	router http.Handler
}

// newTestApplication creates a test application with mock models (singleton for tests)
func newTestApplication(t *testing.T) *testApp {
	testAppOnce.Do(func() {
		app := &application{
			logger: newTestLogger(),
		}
		testAppInstance = &testApp{
			application: app,
			router:      app.routes(),
		}
	})
	return testAppInstance
}

// executeRequest executes an HTTP request and returns the response
func executeRequest(app *testApp, req *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	app.router.ServeHTTP(rr, req)
	return rr
}

// checkResponseCode is a helper to check the response status code
func checkResponseCode(t *testing.T, expected, actual int) {
	if expected != actual {
		t.Errorf("Expected response code %d. Got %d", expected, actual)
	}
}

// parseJSONResponse parses JSON response into a map
func parseJSONResponse(t *testing.T, body io.Reader) map[string]interface{} {
	var response map[string]interface{}
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(&response); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}
	return response
}

// createJSONRequest creates a new HTTP request with JSON body
func createJSONRequest(method, url string, body interface{}) (*http.Request, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

// Mock models for testing
type mockOfficerModel struct {
	GetFunc    func(id int64) (*data.Officer, error)
	InsertFunc func(officer *data.Officer) error
	UpdateFunc func(officer *data.Officer) error
	DeleteFunc func(id int64) error
	GetAllFunc func(firstName, lastName string, regionID, formationID, postingID, rankID int64, filters data.Filters) ([]*data.Officer, data.Metadata, error)
}

func (m mockOfficerModel) Get(id int64) (*data.Officer, error) {
	return m.GetFunc(id)
}

func (m mockOfficerModel) Insert(officer *data.Officer) error {
	return m.InsertFunc(officer)
}

func (m mockOfficerModel) Update(officer *data.Officer) error {
	return m.UpdateFunc(officer)
}

func (m mockOfficerModel) Delete(id int64) error {
	return m.DeleteFunc(id)
}

func (m mockOfficerModel) GetAll(firstName, lastName string, regionID, formationID, postingID, rankID int64, filters data.Filters) ([]*data.Officer, data.Metadata, error) {
	return m.GetAllFunc(firstName, lastName, regionID, formationID, postingID, rankID, filters)
}

// Mock user for authentication testing
type mockUserModel struct {
	GetByEmailFunc  func(email string) (*data.User, error)
	InsertFunc      func(user *data.User) error
	UpdateFunc      func(user *data.User) error
	GetForTokenFunc func(tokenScope, tokenPlaintext string) (*data.User, error)
}

func (m mockUserModel) GetByEmail(email string) (*data.User, error) {
	return m.GetByEmailFunc(email)
}

func (m mockUserModel) Insert(user *data.User) error {
	return m.InsertFunc(user)
}

func (m mockUserModel) Update(user *data.User) error {
	return m.UpdateFunc(user)
}

func (m mockUserModel) GetForToken(tokenScope, tokenPlaintext string) (*data.User, error) {
	return m.GetForTokenFunc(tokenScope, tokenPlaintext)
}

// Mock permission model
type mockPermissionModel struct {
	GetAllForUserFunc func(userID int64) ([]string, error)
	AddForUserFunc    func(userID int64, codes ...string) error
}

func (m mockPermissionModel) GetAllForUser(userID int64) ([]string, error) {
	return m.GetAllForUserFunc(userID)
}

func (m mockPermissionModel) AddForUser(userID int64, codes ...string) error {
	return m.AddForUserFunc(userID, codes...)
}
