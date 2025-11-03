package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/2016114132/police-training-api/internal/data"
	"github.com/2016114132/police-training-api/internal/validator"
)

// Enroll a single officer in a training session
func (a *application) enrollOfficerInTrainingHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		OfficerID        int64   `json:"officer_id"`
		SessionID        int64   `json:"session_id"`
		AttendanceStatus *string `json:"attendance_status"`
		CompletionStatus *string `json:"completion_status"`
		DateCompleted    *string `json:"date_completed"`
	}

	if err := a.readJSON(w, r, &input); err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	// Parse completion date if provided
	var dateCompleted *time.Time
	if input.DateCompleted != nil {
		parsedDate, err := time.Parse("2006-01-02", *input.DateCompleted)
		if err != nil {
			v := validator.New()
			v.AddError("date_completed", "must be in YYYY-MM-DD format")
			a.failedValidationResponse(w, r, v.Errors)
			return
		}
		dateCompleted = &parsedDate
	}

	ot := &data.OfficerTraining{
		OfficerID:        input.OfficerID,
		SessionID:        input.SessionID,
		AttendanceStatus: input.AttendanceStatus,
		CompletionStatus: input.CompletionStatus,
		DateCompleted:    dateCompleted,
	}

	v := validator.New()
	if data.ValidateOfficerTraining(v, ot); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	if err := a.officerTrainingModel.Insert(ot); err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	// Fetch the complete record with related data
	ot, err := a.officerTrainingModel.Get(ot.ID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/training/%d", ot.ID))

	err = a.writeJSON(w, http.StatusCreated, envelope{"training_record": ot}, headers)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Bulk enroll multiple officers in a training session
func (a *application) bulkEnrollOfficersHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SessionID  int64   `json:"session_id"`
		OfficerIDs []int64 `json:"officer_ids"`
	}

	if err := a.readJSON(w, r, &input); err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	v.Check(input.SessionID > 0, "session_id", "must be provided")
	v.Check(len(input.OfficerIDs) > 0, "officer_ids", "must contain at least one officer ID")

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	if err := a.officerTrainingModel.BulkInsert(input.SessionID, input.OfficerIDs); err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	message := fmt.Sprintf("%d officers successfully enrolled in training session %d",
		len(input.OfficerIDs), input.SessionID)

	err := a.writeJSON(w, http.StatusCreated, envelope{"message": message}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get a specific officer training record
func (a *application) displayOfficerTrainingHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	ot, err := a.officerTrainingModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_record": ot}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Update an officer training record (attendance and completion)
func (a *application) updateOfficerTrainingHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	ot, err := a.officerTrainingModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	var input struct {
		AttendanceStatus *string `json:"attendance_status"`
		CompletionStatus *string `json:"completion_status"`
		DateCompleted    *string `json:"date_completed"`
	}

	if err := a.readJSON(w, r, &input); err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	if input.AttendanceStatus != nil {
		ot.AttendanceStatus = input.AttendanceStatus
	}

	if input.CompletionStatus != nil {
		ot.CompletionStatus = input.CompletionStatus
	}

	if input.DateCompleted != nil {
		parsedDate, err := time.Parse("2006-01-02", *input.DateCompleted)
		if err != nil {
			v := validator.New()
			v.AddError("date_completed", "must be in YYYY-MM-DD format")
			a.failedValidationResponse(w, r, v.Errors)
			return
		}
		ot.DateCompleted = &parsedDate
	}

	v := validator.New()
	if data.ValidateOfficerTraining(v, ot); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	if err := a.officerTrainingModel.Update(ot); err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	// Fetch the updated record
	ot, err = a.officerTrainingModel.Get(ot.ID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_record": ot}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Delete an officer training enrollment
func (a *application) deleteOfficerTrainingHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	if err := a.officerTrainingModel.Delete(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"message": "training enrollment successfully deleted"}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get all officer enrollments for a specific training session
func (a *application) listSessionEnrollmentsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	var input struct {
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	input.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	input.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	input.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "id")
	input.Filters.SortSafeList = []string{"id", "-id"}

	if data.ValidateFilters(v, input.Filters); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	records, metadata, err := a.officerTrainingModel.GetAllForSession(id, input.Filters)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"enrollments": records, "@metadata": metadata}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// Get training history for a specific officer
func (a *application) getOfficerTrainingHistoryHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	var input struct {
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	input.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	input.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	input.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "-created_at")
	input.Filters.SortSafeList = []string{"created_at", "-created_at"}

	if data.ValidateFilters(v, input.Filters); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	records, metadata, err := a.officerTrainingModel.GetAllForOfficer(id, input.Filters)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_history": records, "@metadata": metadata}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

// List all officer training records
func (a *application) listAllOfficerTrainingHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	input.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	input.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	input.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "-created_at")
	input.Filters.SortSafeList = []string{"created_at", "-created_at", "id", "-id"}

	if data.ValidateFilters(v, input.Filters); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	records, metadata, err := a.officerTrainingModel.GetAll(input.Filters)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"training_records": records, "@metadata": metadata}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}
