package main

import (
	"errors"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
)

// listRanksHandler returns all ranks
func (a *application) listRanksHandler(w http.ResponseWriter, r *http.Request) {
	ranks, err := a.rankModel.GetAll()
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"ranks": ranks,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayRankHandler returns a single rank by ID
func (a *application) displayRankHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	rank, err := a.rankModel.Get(id)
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
		"rank": rank,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
