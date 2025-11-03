package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
	"github.com/2016114132/police-training-api/internal/validator"
)

// createOfficerHandler creates a new officer
func (a *application) createOfficerHandler(w http.ResponseWriter, r *http.Request) {
	var incomingData struct {
		FirstName          string  `json:"first_name"`
		MiddleName         *string `json:"middle_name"`
		LastName           string  `json:"last_name"`
		Sex                *string `json:"sex"`
		PhoneNumber        *string `json:"phone_number"`
		Email              *string `json:"email"`
		RegistrationNumber *string `json:"registration_number"`
		RegionID           *int64  `json:"region_id"`
		PostingID          *int64  `json:"posting_id"`
		RankID             *int64  `json:"rank_id"`
		FormationID        *int64  `json:"formation_id"`
	}

	err := a.readJSON(w, r, &incomingData)
	if err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	officer := &data.Officer{
		FirstName:          incomingData.FirstName,
		MiddleName:         incomingData.MiddleName,
		LastName:           incomingData.LastName,
		Sex:                incomingData.Sex,
		PhoneNumber:        incomingData.PhoneNumber,
		Email:              incomingData.Email,
		RegistrationNumber: incomingData.RegistrationNumber,
		RegionID:           incomingData.RegionID,
		PostingID:          incomingData.PostingID,
		RankID:             incomingData.RankID,
		FormationID:        incomingData.FormationID,
	}

	v := validator.New()
	data.ValidateOfficer(v, officer)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = a.officerModel.Insert(officer)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/officers/%d", officer.ID))

	responseData := envelope{
		"officer": officer,
	}

	err = a.writeJSON(w, http.StatusCreated, responseData, headers)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayOfficerHandler retrieves a single officer by ID
func (a *application) displayOfficerHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	officer, err := a.officerModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	responseData := envelope{
		"officer": officer,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// updateOfficerHandler updates an existing officer
func (a *application) updateOfficerHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	officer, err := a.officerModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	var incomingData struct {
		FirstName          *string `json:"first_name"`
		MiddleName         *string `json:"middle_name"`
		LastName           *string `json:"last_name"`
		Sex                *string `json:"sex"`
		PhoneNumber        *string `json:"phone_number"`
		Email              *string `json:"email"`
		RegistrationNumber *string `json:"registration_number"`
		RegionID           *int64  `json:"region_id"`
		PostingID          *int64  `json:"posting_id"`
		RankID             *int64  `json:"rank_id"`
		FormationID        *int64  `json:"formation_id"`
	}

	err = a.readJSON(w, r, &incomingData)
	if err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	// Update only provided fields
	if incomingData.FirstName != nil {
		officer.FirstName = *incomingData.FirstName
	}
	if incomingData.MiddleName != nil {
		officer.MiddleName = incomingData.MiddleName
	}
	if incomingData.LastName != nil {
		officer.LastName = *incomingData.LastName
	}
	if incomingData.Sex != nil {
		officer.Sex = incomingData.Sex
	}
	if incomingData.PhoneNumber != nil {
		officer.PhoneNumber = incomingData.PhoneNumber
	}
	if incomingData.Email != nil {
		officer.Email = incomingData.Email
	}
	if incomingData.RegistrationNumber != nil {
		officer.RegistrationNumber = incomingData.RegistrationNumber
	}
	if incomingData.RegionID != nil {
		officer.RegionID = incomingData.RegionID
	}
	if incomingData.PostingID != nil {
		officer.PostingID = incomingData.PostingID
	}
	if incomingData.RankID != nil {
		officer.RankID = incomingData.RankID
	}
	if incomingData.FormationID != nil {
		officer.FormationID = incomingData.FormationID
	}

	v := validator.New()
	data.ValidateOfficer(v, officer)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = a.officerModel.Update(officer)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			a.editConflictResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	responseData := envelope{
		"officer": officer,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// deleteOfficerHandler deletes an officer
func (a *application) deleteOfficerHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	err = a.officerModel.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	responseData := envelope{
		"message": "officer successfully deleted",
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// listOfficersHandler retrieves all officers with optional filters
func (a *application) listOfficersHandler(w http.ResponseWriter, r *http.Request) {
	var queryParametersData struct {
		FirstName   string
		LastName    string
		RegionID    int64
		FormationID int64
		PostingID   int64
		RankID      int64
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	queryParametersData.FirstName = a.getSingleQueryParameter(qs, "first_name", "")
	queryParametersData.LastName = a.getSingleQueryParameter(qs, "last_name", "")
	queryParametersData.RegionID = int64(a.getSingleIntegerParameter(qs, "region_id", 0, v))
	queryParametersData.FormationID = int64(a.getSingleIntegerParameter(qs, "formation_id", 0, v))
	queryParametersData.PostingID = int64(a.getSingleIntegerParameter(qs, "posting_id", 0, v))
	queryParametersData.RankID = int64(a.getSingleIntegerParameter(qs, "rank_id", 0, v))

	queryParametersData.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	queryParametersData.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	queryParametersData.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "last_name")
	queryParametersData.Filters.SortSafeList = []string{"last_name", "first_name", "-last_name", "-first_name"}

	data.ValidateFilters(v, queryParametersData.Filters)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	officers, metadata, err := a.officerModel.GetAll(
		queryParametersData.FirstName,
		queryParametersData.LastName,
		queryParametersData.RegionID,
		queryParametersData.FormationID,
		queryParametersData.PostingID,
		queryParametersData.RankID,
		queryParametersData.Filters,
	)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	responseData := envelope{
		"officers":  officers,
		"@metadata": metadata,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
