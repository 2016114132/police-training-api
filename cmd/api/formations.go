package main

import (
	"errors"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
	"github.com/2016114132/police-training-api/internal/validator"
)

// listFormationsHandler returns all formations, optionally filtered by region
func (a *application) listFormationsHandler(w http.ResponseWriter, r *http.Request) {
	// Get query parameters
	qs := r.URL.Query()

	// Check for region_id filter and include_region flag
	var queryParametersData struct {
		RegionID      int64
		IncludeRegion bool
	}

	v := validator.New()

	// Get region_id as integer (0 means no filter)
	queryParametersData.RegionID = int64(a.getSingleIntegerParameter(qs, "region_id", 0, v))

	// Get include_region as string and convert to bool
	includeRegionStr := a.getSingleQueryParameter(qs, "include_region", "false")
	queryParametersData.IncludeRegion = includeRegionStr == "true"

	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	formations, err := a.formationModel.GetAll(queryParametersData.RegionID, queryParametersData.IncludeRegion)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"formations": formations,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayFormationHandler returns a single formation by ID
func (a *application) displayFormationHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	formation, err := a.formationModel.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			a.notFoundResponse(w, r)
		default:
			a.serverErrorResponse(w, r, err)
		}
		return
	}

	data := envelope{
		"formation": formation,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
