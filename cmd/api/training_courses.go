package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/2016114132/police-training-api/internal/data"
	"github.com/2016114132/police-training-api/internal/validator"
)

// createTrainingCourseHandler creates a new training course
func (a *application) createTrainingCourseHandler(w http.ResponseWriter, r *http.Request) {
	var incomingData struct {
		CourseName  string   `json:"course_name"`
		Category    *string  `json:"category"`
		CreditHours *float64 `json:"credit_hours"`
		TopicLesson *string  `json:"topic_lesson"`
		Description *string  `json:"description"`
	}

	err := a.readJSON(w, r, &incomingData)
	if err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	course := &data.TrainingCourse{
		CourseName:  incomingData.CourseName,
		Category:    incomingData.Category,
		CreditHours: incomingData.CreditHours,
		TopicLesson: incomingData.TopicLesson,
		Description: incomingData.Description,
	}

	v := validator.New()
	data.ValidateTrainingCourse(v, course)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = a.trainingCourseModel.Insert(course)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/courses/%d", course.ID))

	responseData := envelope{
		"course": course,
	}

	err = a.writeJSON(w, http.StatusCreated, responseData, headers)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// displayTrainingCourseHandler retrieves a single training course by ID
func (a *application) displayTrainingCourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	course, err := a.trainingCourseModel.Get(id)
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
		"course": course,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// updateTrainingCourseHandler updates an existing training course
func (a *application) updateTrainingCourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	course, err := a.trainingCourseModel.Get(id)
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
		CourseName  *string  `json:"course_name"`
		Category    *string  `json:"category"`
		CreditHours *float64 `json:"credit_hours"`
		TopicLesson *string  `json:"topic_lesson"`
		Description *string  `json:"description"`
	}

	err = a.readJSON(w, r, &incomingData)
	if err != nil {
		a.badRequestResponse(w, r, err)
		return
	}

	// Update only provided fields
	if incomingData.CourseName != nil {
		course.CourseName = *incomingData.CourseName
	}
	if incomingData.Category != nil {
		course.Category = incomingData.Category
	}
	if incomingData.CreditHours != nil {
		course.CreditHours = incomingData.CreditHours
	}
	if incomingData.TopicLesson != nil {
		course.TopicLesson = incomingData.TopicLesson
	}
	if incomingData.Description != nil {
		course.Description = incomingData.Description
	}

	v := validator.New()
	data.ValidateTrainingCourse(v, course)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = a.trainingCourseModel.Update(course)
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
		"course": course,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// deleteTrainingCourseHandler deletes a training course
func (a *application) deleteTrainingCourseHandler(w http.ResponseWriter, r *http.Request) {
	id, err := a.readIDParam(r)
	if err != nil {
		a.notFoundResponse(w, r)
		return
	}

	err = a.trainingCourseModel.Delete(id)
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
		"message": "training course successfully deleted",
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}

// listTrainingCoursesHandler retrieves all training courses with optional filters
func (a *application) listTrainingCoursesHandler(w http.ResponseWriter, r *http.Request) {
	var queryParametersData struct {
		CourseName string
		Category   string
		data.Filters
	}

	qs := r.URL.Query()
	v := validator.New()

	queryParametersData.CourseName = a.getSingleQueryParameter(qs, "course_name", "")
	queryParametersData.Category = a.getSingleQueryParameter(qs, "category", "")

	queryParametersData.Filters.Page = a.getSingleIntegerParameter(qs, "page", 1, v)
	queryParametersData.Filters.PageSize = a.getSingleIntegerParameter(qs, "page_size", 20, v)
	queryParametersData.Filters.Sort = a.getSingleQueryParameter(qs, "sort", "course_name")
	queryParametersData.Filters.SortSafeList = []string{"course_name", "-course_name"}

	data.ValidateFilters(v, queryParametersData.Filters)
	if !v.IsEmpty() {
		a.failedValidationResponse(w, r, v.Errors)
		return
	}

	courses, metadata, err := a.trainingCourseModel.GetAll(
		queryParametersData.CourseName,
		queryParametersData.Category,
		queryParametersData.Filters,
	)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}

	responseData := envelope{
		"courses":   courses,
		"@metadata": metadata,
	}

	err = a.writeJSON(w, http.StatusOK, responseData, nil)
	if err != nil {
		a.serverErrorResponse(w, r, err)
		return
	}
}
