package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/2016114132/police-training-api/internal/validator"
)

// TrainingSession represents a scheduled training session
type TrainingSession struct {
	ID           int64           `json:"id"`
	CourseID     int64           `json:"course_id"`
	Course       *TrainingCourse `json:"course,omitempty"`
	SessionDate  *time.Time      `json:"session_date,omitempty"`
	StartTime    *string         `json:"start_time,omitempty"`
	EndTime      *string         `json:"end_time,omitempty"`
	Location     *string         `json:"location,omitempty"`
	FormationID  *int64          `json:"formation_id,omitempty"`
	Formation    *Formation      `json:"formation,omitempty"`
	UnitBranch   *string         `json:"unit_branch,omitempty"`
	Facilitators []*Facilitator  `json:"facilitators,omitempty"`
}

// TrainingSessionModel wraps a sql.DB connection pool
type TrainingSessionModel struct {
	DB *sql.DB
}

// ValidateTrainingSession validates a training session
func ValidateTrainingSession(v *validator.Validator, session *TrainingSession) {
	v.Check(session.CourseID > 0, "course_id", "must be provided")

	if session.Location != nil {
		v.Check(len(*session.Location) <= 200, "location", "must not be more than 200 bytes long")
	}
}

// Insert creates a new training session
func (t TrainingSessionModel) Insert(session *TrainingSession) error {
	query := `
		INSERT INTO training_sessions (course_id, session_date, start_time, end_time, 
		                                location, formation_id, unit_branch)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	args := []any{
		session.CourseID,
		session.SessionDate,
		session.StartTime,
		session.EndTime,
		session.Location,
		session.FormationID,
		session.UnitBranch,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return t.DB.QueryRowContext(ctx, query, args...).Scan(
		&session.ID,
	)
}

// Get retrieves a single training session with related data
func (t TrainingSessionModel) Get(id int64) (*TrainingSession, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT ts.id, ts.course_id, ts.session_date, ts.start_time, ts.end_time,
		       ts.location, ts.formation_id, ts.unit_branch,
		       tc.id, tc.course_name, tc.category, tc.credit_hours, tc.topic_lesson, tc.description,
		       f.id, f.formation_name, f.region_id
		FROM training_sessions ts
		INNER JOIN training_courses tc ON ts.course_id = tc.id
		LEFT JOIN formations f ON ts.formation_id = f.id
		WHERE ts.id = $1
	`

	var session TrainingSession
	var courseID, formationID sql.NullInt64
	var courseName, category, topicLesson, description, formationName sql.NullString
	var creditHours sql.NullFloat64
	var formationRegionID sql.NullInt64

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := t.DB.QueryRowContext(ctx, query, id).Scan(
		&session.ID,
		&session.CourseID,
		&session.SessionDate,
		&session.StartTime,
		&session.EndTime,
		&session.Location,
		&session.FormationID,
		&session.UnitBranch,
		&courseID,
		&courseName,
		&category,
		&creditHours,
		&topicLesson,
		&description,
		&formationID,
		&formationName,
		&formationRegionID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	// Populate course
	if courseID.Valid {
		session.Course = &TrainingCourse{
			ID:         courseID.Int64,
			CourseName: courseName.String,
		}
		if category.Valid {
			session.Course.Category = &category.String
		}
		if creditHours.Valid {
			session.Course.CreditHours = &creditHours.Float64
		}
		if topicLesson.Valid {
			session.Course.TopicLesson = &topicLesson.String
		}
		if description.Valid {
			session.Course.Description = &description.String
		}
	}

	// Populate formation
	if formationID.Valid {
		session.Formation = &Formation{
			ID:       formationID.Int64,
			Name:     formationName.String,
			RegionID: formationRegionID.Int64,
		}
	}

	// Get facilitators for this session
	facilitators, err := t.getFacilitatorsForSession(session.ID)
	if err != nil {
		return nil, err
	}
	session.Facilitators = facilitators

	return &session, nil
}

// getFacilitatorsForSession retrieves all facilitators assigned to a session
func (t TrainingSessionModel) getFacilitatorsForSession(sessionID int64) ([]*Facilitator, error) {
	query := `
		SELECT f.id, f.first_name, f.last_name, f.rank_id, f.posting_id
		FROM facilitators f
		INNER JOIN session_facilitators sf ON f.id = sf.facilitator_id
		WHERE sf.session_id = $1
		ORDER BY f.last_name, f.first_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := t.DB.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	facilitators := []*Facilitator{}

	for rows.Next() {
		var facilitator Facilitator
		err := rows.Scan(
			&facilitator.ID,
			&facilitator.FirstName,
			&facilitator.LastName,
			&facilitator.RankID,
			&facilitator.PostingID,
		)
		if err != nil {
			return nil, err
		}
		facilitators = append(facilitators, &facilitator)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return facilitators, nil
}

// AssignFacilitators assigns facilitators to a training session
func (t TrainingSessionModel) AssignFacilitators(sessionID int64, facilitatorIDs []int64) error {
	// First, remove existing facilitators
	deleteQuery := `DELETE FROM session_facilitators WHERE session_id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := t.DB.ExecContext(ctx, deleteQuery, sessionID)
	if err != nil {
		return err
	}

	// Insert new facilitators
	if len(facilitatorIDs) > 0 {
		insertQuery := `
			INSERT INTO session_facilitators (session_id, facilitator_id)
			VALUES ($1, $2)
		`

		for _, facilitatorID := range facilitatorIDs {
			_, err := t.DB.ExecContext(ctx, insertQuery, sessionID, facilitatorID)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// Update modifies an existing training session
func (t TrainingSessionModel) Update(session *TrainingSession) error {
	query := `
		UPDATE training_sessions
		SET course_id = $1, session_date = $2, start_time = $3, end_time = $4,
		    location = $5, formation_id = $6, unit_branch = $7
		WHERE id = $8
	`

	args := []any{
		session.CourseID,
		session.SessionDate,
		session.StartTime,
		session.EndTime,
		session.Location,
		session.FormationID,
		session.UnitBranch,
		session.ID,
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

// Delete removes a training session
func (t TrainingSessionModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM training_sessions WHERE id = $1`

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

// GetAll retrieves all training sessions with optional filters
func (t TrainingSessionModel) GetAll(courseID, formationID int64, filters Filters) ([]*TrainingSession, Metadata, error) {
	query := `
		SELECT count(*) OVER(), ts.id, ts.course_id, ts.session_date, ts.start_time,
		       ts.end_time, ts.location, ts.formation_id, ts.unit_branch
		FROM training_sessions ts
		WHERE (ts.course_id = $1 OR $1 = 0)
		AND (ts.formation_id = $2 OR $2 = 0)
		ORDER BY ts.session_date DESC, ts.start_time DESC
		LIMIT $3 OFFSET $4
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{courseID, formationID, filters.limit(), filters.offset()}

	rows, err := t.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	sessions := []*TrainingSession{}

	for rows.Next() {
		var session TrainingSession
		err := rows.Scan(
			&totalRecords,
			&session.ID,
			&session.CourseID,
			&session.SessionDate,
			&session.StartTime,
			&session.EndTime,
			&session.Location,
			&session.FormationID,
			&session.UnitBranch,
		)
		if err != nil {
			return nil, Metadata{}, err
		}
		sessions = append(sessions, &session)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return sessions, metadata, nil
}
