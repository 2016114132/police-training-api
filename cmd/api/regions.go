package main

import (
	"errors"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
)

// listRegionsHandler returns all regions
func (a *application) listRegionsHandler(w http.ResponseWriter, r *http.Request) {
	regions, err := a.regionModel.GetAll()
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"regions": regions,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayRegionHandler returns a single region by ID
func (a *application) displayRegionHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	region, err := a.regionModel.Get(id)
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
		"region": region,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
