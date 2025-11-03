package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/2016114132/police-training-api/internal/validator"
)

// OfficerTraining represents an officer's enrollment in a training session
type OfficerTraining struct {
	ID               int64            `json:"id"`
	OfficerID        int64            `json:"officer_id"`
	Officer          *Officer         `json:"officer,omitempty"`
	SessionID        int64            `json:"session_id"`
	Session          *TrainingSession `json:"session,omitempty"`
	AttendanceStatus *string          `json:"attendance_status,omitempty"`
	CompletionStatus *string          `json:"completion_status,omitempty"`
	DateCompleted    *time.Time       `json:"date_completed,omitempty"`
}

// OfficerTrainingModel wraps a sql.DB connection pool
type OfficerTrainingModel struct {
	DB *sql.DB
}

// ValidateOfficerTraining validates an officer training record
func ValidateOfficerTraining(v *validator.Validator, ot *OfficerTraining) {
	v.Check(ot.OfficerID > 0, "officer_id", "must be provided")
	v.Check(ot.SessionID > 0, "session_id", "must be provided")

	if ot.AttendanceStatus != nil {
		v.Check(validator.PermittedValue(*ot.AttendanceStatus, "present", "absent"),
			"attendance_status", "must be either 'present' or 'absent'")
	}
}

// Insert enrolls an officer in a training session
func (o OfficerTrainingModel) Insert(ot *OfficerTraining) error {
	query := `
		INSERT INTO officer_training (officer_id, session_id, attendance_status, completion_status, date_completed)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	args := []any{
		ot.OfficerID,
		ot.SessionID,
		ot.AttendanceStatus,
		ot.CompletionStatus,
		ot.DateCompleted,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return o.DB.QueryRowContext(ctx, query, args...).Scan(&ot.ID)
}

// BulkInsert enrolls multiple officers in a training session
func (o OfficerTrainingModel) BulkInsert(sessionID int64, officerIDs []int64) error {
	if len(officerIDs) == 0 {
		return nil
	}

	query := `
		INSERT INTO officer_training (officer_id, session_id)
		VALUES ($1, $2)
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	for _, officerID := range officerIDs {
		_, err := o.DB.ExecContext(ctx, query, officerID, sessionID)
		if err != nil {
			return err
		}
	}

	return nil
}

// Get retrieves a specific officer training record with related data
func (o OfficerTrainingModel) Get(id int64) (*OfficerTraining, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT ot.id, ot.officer_id, ot.session_id, ot.attendance_status, 
		       ot.completion_status, ot.date_completed,
		       off.registration_number, off.first_name, off.last_name, off.sex,
		       ts.id, ts.course_id, ts.session_date, ts.start_time, ts.end_time, 
		       ts.location, ts.formation_id,
		       tc.id, tc.course_name, tc.category, tc.credit_hours
		FROM officer_training ot
		INNER JOIN officers off ON ot.officer_id = off.id
		INNER JOIN training_sessions ts ON ot.session_id = ts.id
		INNER JOIN training_courses tc ON ts.course_id = tc.id
		WHERE ot.id = $1
	`

	var ot OfficerTraining
	var regNumber, firstName, lastName, sex sql.NullString
	var courseID, sessionID, tsFormationID sql.NullInt64
	var courseName, category sql.NullString
	var creditHours sql.NullFloat64
	var sessionDate *time.Time
	var startTime, endTime, location *string

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := o.DB.QueryRowContext(ctx, query, id).Scan(
		&ot.ID,
		&ot.OfficerID,
		&ot.SessionID,
		&ot.AttendanceStatus,
		&ot.CompletionStatus,
		&ot.DateCompleted,
		&regNumber,
		&firstName,
		&lastName,
		&sex,
		&sessionID,
		&courseID,
		&sessionDate,
		&startTime,
		&endTime,
		&location,
		&tsFormationID,
		&courseID,
		&courseName,
		&category,
		&creditHours,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	// Populate officer
	if firstName.Valid {
		ot.Officer = &Officer{
			ID:        ot.OfficerID,
			FirstName: firstName.String,
			LastName:  lastName.String,
		}
		if regNumber.Valid {
			ot.Officer.RegistrationNumber = &regNumber.String
		}
		if sex.Valid {
			ot.Officer.Sex = &sex.String
		}
	}

	// Populate session with course
	if sessionID.Valid {
		ot.Session = &TrainingSession{
			ID:          sessionID.Int64,
			CourseID:    courseID.Int64,
			SessionDate: sessionDate,
			StartTime:   startTime,
			EndTime:     endTime,
			Location:    location,
			FormationID: &tsFormationID.Int64,
		}

		if courseID.Valid {
			ot.Session.Course = &TrainingCourse{
				ID:         courseID.Int64,
				CourseName: courseName.String,
			}
			if category.Valid {
				ot.Session.Course.Category = &category.String
			}
			if creditHours.Valid {
				ot.Session.Course.CreditHours = &creditHours.Float64
			}
		}
	}

	return &ot, nil
}

// Update modifies an existing officer training record
func (o OfficerTrainingModel) Update(ot *OfficerTraining) error {
	query := `
		UPDATE officer_training
		SET attendance_status = $1, completion_status = $2, date_completed = $3
		WHERE id = $4
	`

	args := []any{
		ot.AttendanceStatus,
		ot.CompletionStatus,
		ot.DateCompleted,
		ot.ID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := o.DB.ExecContext(ctx, query, args...)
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

// Delete removes an officer training record
func (o OfficerTrainingModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM officer_training WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := o.DB.ExecContext(ctx, query, id)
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

// GetAllForOfficer retrieves all training records for a specific officer
func (o OfficerTrainingModel) GetAllForOfficer(officerID int64, filters Filters) ([]*OfficerTraining, Metadata, error) {
	query := `
		SELECT count(*) OVER(), ot.id, ot.officer_id, ot.session_id, 
		       ot.attendance_status, ot.completion_status, ot.date_completed,
		       ts.session_date, ts.start_time, ts.end_time, ts.location,
		       tc.id, tc.course_name, tc.category, tc.credit_hours
		FROM officer_training ot
		INNER JOIN training_sessions ts ON ot.session_id = ts.id
		INNER JOIN training_courses tc ON ts.course_id = tc.id
		WHERE ot.officer_id = $1
		ORDER BY ts.session_date DESC
		LIMIT $2 OFFSET $3
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{officerID, filters.limit(), filters.offset()}

	rows, err := o.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	records := []*OfficerTraining{}

	for rows.Next() {
		var ot OfficerTraining
		var courseID sql.NullInt64
		var courseName, category sql.NullString
		var creditHours sql.NullFloat64
		var sessionDate *time.Time
		var startTime, endTime, location *string

		err := rows.Scan(
			&totalRecords,
			&ot.ID,
			&ot.OfficerID,
			&ot.SessionID,
			&ot.AttendanceStatus,
			&ot.CompletionStatus,
			&ot.DateCompleted,
			&sessionDate,
			&startTime,
			&endTime,
			&location,
			&courseID,
			&courseName,
			&category,
			&creditHours,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		// Populate session with course
		ot.Session = &TrainingSession{
			ID:          ot.SessionID,
			SessionDate: sessionDate,
			StartTime:   startTime,
			EndTime:     endTime,
			Location:    location,
		}

		if courseID.Valid {
			ot.Session.Course = &TrainingCourse{
				ID:         courseID.Int64,
				CourseName: courseName.String,
			}
			if category.Valid {
				ot.Session.Course.Category = &category.String
			}
			if creditHours.Valid {
				ot.Session.Course.CreditHours = &creditHours.Float64
			}
		}

		records = append(records, &ot)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return records, metadata, nil
}

// GetAllForSession retrieves all officer enrollments for a specific training session
func (o OfficerTrainingModel) GetAllForSession(sessionID int64, filters Filters) ([]*OfficerTraining, Metadata, error) {
	query := `
		SELECT count(*) OVER(), ot.id, ot.officer_id, ot.session_id, 
		       ot.attendance_status, ot.completion_status, ot.date_completed,
		       off.registration_number, off.first_name, off.last_name, off.sex,
		       off.region_id, off.formation_id, off.posting_id, off.rank_id
		FROM officer_training ot
		INNER JOIN officers off ON ot.officer_id = off.id
		WHERE ot.session_id = $1
		ORDER BY off.last_name, off.first_name
		LIMIT $2 OFFSET $3
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{sessionID, filters.limit(), filters.offset()}

	rows, err := o.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	records := []*OfficerTraining{}

	for rows.Next() {
		var ot OfficerTraining
		var regNumber, firstName, lastName, sex sql.NullString
		var regionID, formationID, postingID, rankID sql.NullInt64

		err := rows.Scan(
			&totalRecords,
			&ot.ID,
			&ot.OfficerID,
			&ot.SessionID,
			&ot.AttendanceStatus,
			&ot.CompletionStatus,
			&ot.DateCompleted,
			&regNumber,
			&firstName,
			&lastName,
			&sex,
			&regionID,
			&formationID,
			&postingID,
			&rankID,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		// Populate officer
		ot.Officer = &Officer{
			ID:        ot.OfficerID,
			FirstName: firstName.String,
			LastName:  lastName.String,
		}
		if regNumber.Valid {
			ot.Officer.RegistrationNumber = &regNumber.String
		}
		if sex.Valid {
			ot.Officer.Sex = &sex.String
		}
		if regionID.Valid {
			ot.Officer.RegionID = &regionID.Int64
		}
		if formationID.Valid {
			ot.Officer.FormationID = &formationID.Int64
		}
		if postingID.Valid {
			ot.Officer.PostingID = &postingID.Int64
		}
		if rankID.Valid {
			ot.Officer.RankID = &rankID.Int64
		}

		records = append(records, &ot)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return records, metadata, nil
}

// GetAll retrieves all officer training records with optional filters
func (o OfficerTrainingModel) GetAll(filters Filters) ([]*OfficerTraining, Metadata, error) {
	query := `
		SELECT count(*) OVER(), ot.id, ot.officer_id, ot.session_id, 
		       ot.attendance_status, ot.completion_status, ot.date_completed
		FROM officer_training ot
		ORDER BY ot.id DESC
		LIMIT $1 OFFSET $2
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	args := []any{filters.limit(), filters.offset()}

	rows, err := o.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	records := []*OfficerTraining{}

	for rows.Next() {
		var ot OfficerTraining
		err := rows.Scan(
			&totalRecords,
			&ot.ID,
			&ot.OfficerID,
			&ot.SessionID,
			&ot.AttendanceStatus,
			&ot.CompletionStatus,
			&ot.DateCompleted,
		)
		if err != nil {
			return nil, Metadata{}, err
		}
		records = append(records, &ot)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return records, metadata, nil
}
