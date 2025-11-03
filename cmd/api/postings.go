package main

import (
	"errors"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
)

// listPostingsHandler returns all postings
func (a *application) listPostingsHandler(w http.ResponseWriter, r *http.Request) {
	postings, err := a.postingModel.GetAll()
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	data := envelope{
		"postings": postings,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayPostingHandler returns a single posting by ID
func (a *application) displayPostingHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	posting, err := a.postingModel.Get(id)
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
		"posting": posting,
	}

	err = a.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
