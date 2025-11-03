package main

import (
	"errors"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
)

// Get training summary for a specific officer
func (a *application) getOfficerTrainingSummaryHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	summary, err := a.reportsModel.GetOfficerTrainingSummary(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_summary": summary}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get training report by formation
func (a *application) getFormationTrainingReportHandler(w http.ResponseWriter, r *http.Request) {
	// Check if a specific formation ID is provided
	formationID := int64(0)

	// Try to read ID from URL parameter if present
	if r.URL.Path != "/v1/reports/formations" {
		id, err := a.readIDParam(r)
		if err == nil {
			formationID = id
		}
	}

	reports, err := a.reportsModel.GetFormationTrainingReport(formationID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"formation_reports": reports}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get course statistics
func (a *application) getCourseStatisticsHandler(w http.ResponseWriter, r *http.Request) {
	// Check if a specific course ID is provided
	courseID := int64(0)

	// Try to read ID from URL parameter if present
	if r.URL.Path != "/v1/reports/courses" {
		id, err := a.readIDParam(r)
		if err == nil {
			courseID = id
		}
	}

	stats, err := a.reportsModel.GetCourseStatistics(courseID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"course_statistics": stats}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get facilitator workload statistics
func (a *application) getFacilitatorWorkloadHandler(w http.ResponseWriter, r *http.Request) {
	// Check if a specific facilitator ID is provided
	facilitatorID := int64(0)

	// Try to read ID from URL parameter if present
	if r.URL.Path != "/v1/reports/facilitators" {
		id, err := a.readIDParam(r)
		if err == nil {
			facilitatorID = id
		}
	}

	workloads, err := a.reportsModel.GetFacilitatorWorkload(facilitatorID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"facilitator_workload": workloads}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get regional training statistics
func (a *application) getRegionalTrainingStatsHandler(w http.ResponseWriter, r *http.Request) {
	// Check if a specific region ID is provided
	regionID := int64(0)

	// Try to read ID from URL parameter if present
	if r.URL.Path != "/v1/reports/regions" {
		id, err := a.readIDParam(r)
		if err == nil {
			regionID = id
		}
	}

	stats, err := a.reportsModel.GetRegionalTrainingStats(regionID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"regional_statistics": stats}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}
