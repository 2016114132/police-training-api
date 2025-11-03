package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/2016114132/police-training-api/internal/validator"
)

// TrainingCourse represents a training course
type TrainingCourse struct {
	ID          int64    `json:"id"`
	CourseName  string   `json:"course_name"`
	Category    *string  `json:"category,omitempty"`
	CreditHours *float64 `json:"credit_hours,omitempty"`
	TopicLesson *string  `json:"topic_lesson,omitempty"`
	Description *string  `json:"description,omitempty"`
}

// TrainingCourseModel wraps a sql.DB connection pool
type TrainingCourseModel struct {
	DB *sql.DB
}

// ValidateTrainingCourse validates a training course record
func ValidateTrainingCourse(v *validator.Validator, course *TrainingCourse) {
	// Course name is required
	v.Check(course.CourseName != "", "course_name", "must be provided")
	v.Check(len(course.CourseName) <= 200, "course_name", "must not be more than 200 bytes long")

	// Category validation (optional, must be Mandatory or Electives if provided)
	if course.Category != nil && *course.Category != "" {
		v.Check(*course.Category == "Mandatory" || *course.Category == "Electives",
			"category", "must be either 'Mandatory' or 'Electives'")
	}

	// Credit hours validation (optional, must be positive if provided)
	if course.CreditHours != nil {
		v.Check(*course.CreditHours > 0, "credit_hours", "must be a positive number")
		v.Check(*course.CreditHours <= 999.99, "credit_hours", "must not exceed 999.99")

		// Validate based on category
		if course.Category != nil {
			if *course.Category == "Mandatory" {
				v.Check(*course.CreditHours >= 28, "credit_hours", "mandatory training must be at least 28 hours")
			} else if *course.Category == "Electives" {
				v.Check(*course.CreditHours >= 12, "credit_hours", "elective training must be at least 12 hours")
			}
		}
	}

	// Description validation (optional)
	if course.Description != nil {
		v.Check(len(*course.Description) <= 1000, "description", "must not be more than 1000 bytes long")
	}
}

// Insert creates a new training course
func (t TrainingCourseModel) Insert(course *TrainingCourse) error {
	query := `
		INSERT INTO training_courses (course_name, category, credit_hours, topic_lesson, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	args := []any{
		course.CourseName,
		course.Category,
		course.CreditHours,
		course.TopicLesson,
		course.Description,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return t.DB.QueryRowContext(ctx, query, args...).Scan(
		&course.ID,
	)
}

// Get retrieves a single training course by ID
func (t TrainingCourseModel) Get(id int64) (*TrainingCourse, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, course_name, category, credit_hours, topic_lesson, description
		FROM training_courses
		WHERE id = $1
	`

	var course TrainingCourse

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := t.DB.QueryRowContext(ctx, query, id).Scan(
		&course.ID,
		&course.CourseName,
		&course.Category,
		&course.CreditHours,
		&course.TopicLesson,
		&course.Description,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &course, nil
}

// Update modifies an existing training course
func (t TrainingCourseModel) Update(course *TrainingCourse) error {
	query := `
		UPDATE training_courses
		SET course_name = $1, category = $2, credit_hours = $3, topic_lesson = $4, 
		    description = $5
		WHERE id = $6
	`

	args := []any{
		course.CourseName,
		course.Category,
		course.CreditHours,
		course.TopicLesson,
		course.Description,
		course.ID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := t.DB.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

// Delete removes a training course
func (t TrainingCourseModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `
		DELETE FROM training_courses
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := t.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrRecordNotFound
	}

	return nil
}

// GetAll retrieves all training courses with optional filters and pagination
func (t TrainingCourseModel) GetAll(courseName, category string, filters Filters) ([]*TrainingCourse, Metadata, error) {
	query := `
		SELECT count(*) OVER(), id, course_name, category, credit_hours, 
		       topic_lesson, description
		FROM training_courses
		WHERE (LOWER(course_name) LIKE LOWER($1) OR $1 = '')
		AND (category = $2 OR $2 = '')
		ORDER BY course_name
		LIMIT $3 OFFSET $4
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	courseNamePattern := "%" + courseName + "%"

	args := []any{
		courseNamePattern,
		category,
		filters.limit(),
		filters.offset(),
	}

	rows, err := t.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	courses := []*TrainingCourse{}

	for rows.Next() {
		var course TrainingCourse

		err := rows.Scan(
			&totalRecords,
			&course.ID,
			&course.CourseName,
			&course.Category,
			&course.CreditHours,
			&course.TopicLesson,
			&course.Description,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		courses = append(courses, &course)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return courses, metadata, nil
}
