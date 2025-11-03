package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/2016114132/police-training-api/internal/data"
	"github.com/2016114132/police-training-api/internal/validator"
)

func (a *application) createTrainingSessionHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CourseID       int64   `json:"course_id"`
		SessionDate    *string `json:"session_date"`
		StartTime      *string `json:"start_time"`
		EndTime        *string `json:"end_time"`
		Location       *string `json:"location"`
		FormationID    *int64  `json:"formation_id"`
		UnitBranch     *string `json:"unit_branch"`
		FacilitatorIDs []int64 `json:"facilitator_ids"`
	}

	if err := a.readJSON(w, r, &input); err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	// Parse session date if provided
	var sessionDate *time.Time
	if input.SessionDate != nil {
		parsedDate, err := time.Parse("2006-01-02", *input.SessionDate)
		if err != nil {
			v := validator.New()
			v.AddError("session_date", "must be in YYYY-MM-DD format")
			a.failedValidationResponse(w, r, v.Errors)
			return
		}
		sessionDate = &parsedDate
	}

	session := &data.TrainingSession{
		CourseID:    input.CourseID,
		SessionDate: sessionDate,
		StartTime:   input.StartTime,
		EndTime:     input.EndTime,
		Location:    input.Location,
		FormationID: input.FormationID,
		UnitBranch:  input.UnitBranch,
	}

	v := validator.New()
	if data.ValidateTrainingSession(v, session); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	if err := a.trainingSessionModel.Insert(session); err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	// Assign facilitators if provided
	if len(input.FacilitatorIDs) > 0 {
		if err := a.trainingSessionModel.AssignFacilitators(session.ID, input.FacilitatorIDs); err != nil {
			a.serverErrorResponse(w, r, err)
			return
		}
	}

	// Fetch the complete session with related data
	session, err := a.trainingSessionModel.Get(session.ID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/sessions/%d", session.ID))

	err = a.writeJSON(w, http.StatusCreated, envelope{"session": session}, headers)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

func (a *application) displayTrainingSessionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	session, err := a.trainingSessionModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"session": session}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

func (a *application) updateTrainingSessionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	session, err := a.trainingSessionModel.Get(id)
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
		CourseID       *int64  `json:"course_id"`
		SessionDate    *string `json:"session_date"`
		StartTime      *string `json:"start_time"`
		EndTime        *string `json:"end_time"`
		Location       *string `json:"location"`
		FormationID    *int64  `json:"formation_id"`
		UnitBranch     *string `json:"unit_branch"`
		FacilitatorIDs []int64 `json:"facilitator_ids"`
	}

	if err := a.readJSON(w, r, &input); err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	if input.CourseID != nil {
		session.CourseID = *input.CourseID
	}
	if input.SessionDate != nil {
		parsedDate, err := time.Parse("2006-01-02", *input.SessionDate)
		if err != nil {
			v := validator.New()
			v.AddError("session_date", "must be in YYYY-MM-DD format")
			a.failedValidationResponse(w, r, v.Errors)
			return
		}
		session.SessionDate = &parsedDate
	}
	if input.StartTime != nil {
		session.StartTime = input.StartTime
	}
	if input.EndTime != nil {
		session.EndTime = input.EndTime
	}
	if input.Location != nil {
		session.Location = input.Location
	}
	if input.FormationID != nil {
		session.FormationID = input.FormationID
	}
	if input.UnitBranch != nil {
		session.UnitBranch = input.UnitBranch
	}

	v := validator.New()
	if data.ValidateTrainingSession(v, session); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	if err := a.trainingSessionModel.Update(session); err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			a.editConflictResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	// Update facilitators if provided
	if input.FacilitatorIDs != nil {
		if err := a.trainingSessionModel.AssignFacilitators(session.ID, input.FacilitatorIDs); err != nil {
			a.serverErrorResponse(w, r, err)
			return
		}
	}

	// Fetch the complete session with updated data
	session, err = a.trainingSessionModel.Get(session.ID)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"session": session}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

func (a *application) deleteTrainingSessionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	if err := a.trainingSessionModel.Delete(id); err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"message": "training session successfully deleted"}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}

func (a *application) listTrainingSessionsHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CourseID    int64
		FormationID int64
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	input.CourseID = int64(a.getSingleIntegerParameter(qs, "course_id", 0, v))
	input.FormationID = int64(a.getSingleIntegerParameter(qs, "formation_id", 0, v))
	input.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	input.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	input.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "-session_date")
	input.Filters.SortSafeList = []string{"session_date", "-session_date"}

	if data.ValidateFilters(v, input.Filters); !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	sessions, metadata, err := a.trainingSessionModel.GetAll(input.CourseID, input.FormationID, input.Filters)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	err = a.writeJSON(w, http.StatusOK, envelope{"sessions": sessions, "@metadata": metadata}, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
	}
}
