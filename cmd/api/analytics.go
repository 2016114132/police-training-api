package main

import (
	"net/http"

	"github.com/2016114132/police-training-api/internal/validator"
)

// Get training trends over time
func (a *application) getTrainingTrendsHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	months := a.getSingleIntegerParameter(qs, "months", 6, v)

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	trends, err := a.analyticsModel.GetTrainingTrends(months)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_trends": trends}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get most popular courses
func (a *application) getCoursePopularityHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	limit := a.getSingleIntegerParameter(qs, "limit", 10, v)

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	courses, err := a.analyticsModel.GetCoursePopularity(limit)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"popular_courses": courses}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get training gaps (officers with incomplete training)
func (a *application) getTrainingGapsHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	formationID := int64(a.getSingleIntegerParameter(qs, "formation_id", 0, v))
	limit := a.getSingleIntegerParameter(qs, "limit", 20, v)

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	gaps, err := a.analyticsModel.GetTrainingGaps(formationID, limit)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_gaps": gaps}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get top performing officers
func (a *application) getTopPerformersHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	limit := a.getSingleIntegerParameter(qs, "limit", 10, v)

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	performers, err := a.analyticsModel.GetTopPerformers(limit)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"top_performers": performers}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get upcoming training sessions
func (a *application) getUpcomingSessionsHandler(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	v := validator.New()

	days := a.getSingleIntegerParameter(qs, "days", 30, v)

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	sessions, err := a.analyticsModel.GetUpcomingSessions(days)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"upcoming_sessions": sessions}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}
