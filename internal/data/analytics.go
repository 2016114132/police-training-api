package data

import (
	"context"
	"database/sql"
	"time"
)

// TrainingTrend represents training activity trends over time
type TrainingTrend struct {
	Period           string  `json:"period"`
	TotalSessions    int     `json:"total_sessions"`
	TotalEnrollments int     `json:"total_enrollments"`
	CompletedCount   int     `json:"completed_count"`
	AttendedCount    int     `json:"attended_count"`
	CompletionRate   float64 `json:"completion_rate"`
	AttendanceRate   float64 `json:"attendance_rate"`
}

// CoursePopularity represents course enrollment and completion trends
type CoursePopularity struct {
	CourseID         int64   `json:"course_id"`
	CourseName       string  `json:"course_name"`
	Category         *string `json:"category,omitempty"`
	TotalEnrollments int     `json:"total_enrollments"`
	CompletedCount   int     `json:"completed_count"`
	AverageRating    float64 `json:"average_rating"`
	PopularityScore  float64 `json:"popularity_score"`
}

// TrainingGap represents officers who haven't completed required training
type TrainingGap struct {
	OfficerID          int64   `json:"officer_id"`
	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	FormationName      *string `json:"formation_name,omitempty"`
	RequiredHours      float64 `json:"required_hours"`
	CompletedHours     float64 `json:"completed_hours"`
	RemainingHours     float64 `json:"remaining_hours"`
	CompletionPercent  float64 `json:"completion_percent"`
}

// TopPerformer represents officers with highest training completion
type TopPerformer struct {
	OfficerID          int64   `json:"officer_id"`
	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	RankName           *string `json:"rank_name,omitempty"`
	FormationName      *string `json:"formation_name,omitempty"`
	TotalCourses       int     `json:"total_courses_completed"`
	TotalHours         float64 `json:"total_credit_hours"`
	CompletionRate     float64 `json:"completion_rate"`
}

// UpcomingSessions represents upcoming training sessions
type UpcomingSession struct {
	SessionID     int64      `json:"session_id"`
	CourseName    string     `json:"course_name"`
	SessionDate   *time.Time `json:"session_date,omitempty"`
	Location      *string    `json:"location,omitempty"`
	FormationName *string    `json:"formation_name,omitempty"`
	EnrolledCount int        `json:"enrolled_count"`
	Capacity      int        `json:"capacity"`
}

// AnalyticsModel wraps a sql.DB connection pool
type AnalyticsModel struct {
	DB *sql.DB
}

// GetTrainingTrends retrieves training activity trends for the last N months
func (a AnalyticsModel) GetTrainingTrends(months int) ([]*TrainingTrend, error) {
	if months <= 0 || months > 24 {
		months = 6 // Default to 6 months
	}

	query := `
		SELECT 
			TO_CHAR(ts.session_date, 'YYYY-MM') as period,
			COUNT(DISTINCT ts.id) as total_sessions,
			COUNT(ot.id) as total_enrollments,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_count,
			COUNT(CASE WHEN ot.attendance_status = 'present' THEN 1 END) as attended_count,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as completion_rate,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.attendance_status = 'present' THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as attendance_rate
		FROM training_sessions ts
		LEFT JOIN officer_training ot ON ts.id = ot.session_id
		WHERE ts.session_date >= CURRENT_DATE - INTERVAL '1 month' * $1
		GROUP BY TO_CHAR(ts.session_date, 'YYYY-MM')
		ORDER BY period DESC
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.QueryContext(ctx, query, months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []*TrainingTrend

	for rows.Next() {
		var trend TrainingTrend
		err := rows.Scan(
			&trend.Period,
			&trend.TotalSessions,
			&trend.TotalEnrollments,
			&trend.CompletedCount,
			&trend.AttendedCount,
			&trend.CompletionRate,
			&trend.AttendanceRate,
		)
		if err != nil {
			return nil, err
		}
		trends = append(trends, &trend)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return trends, nil
}

// GetCoursePopularity retrieves most popular courses based on enrollment and completion
func (a AnalyticsModel) GetCoursePopularity(limit int) ([]*CoursePopularity, error) {
	if limit <= 0 || limit > 50 {
		limit = 10 // Default to top 10
	}

	query := `
		SELECT 
			tc.id,
			tc.course_name,
			tc.category,
			COUNT(ot.id) as total_enrollments,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_count,
			0 as average_rating,
			(COUNT(ot.id)::float * 0.6 + 
			 COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float * 0.4) as popularity_score
		FROM training_courses tc
		LEFT JOIN training_sessions ts ON tc.id = ts.course_id
		LEFT JOIN officer_training ot ON ts.id = ot.session_id
		GROUP BY tc.id, tc.course_name, tc.category
		HAVING COUNT(ot.id) > 0
		ORDER BY popularity_score DESC
		LIMIT $1
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []*CoursePopularity

	for rows.Next() {
		var course CoursePopularity
		err := rows.Scan(
			&course.CourseID,
			&course.CourseName,
			&course.Category,
			&course.TotalEnrollments,
			&course.CompletedCount,
			&course.AverageRating,
			&course.PopularityScore,
		)
		if err != nil {
			return nil, err
		}
		courses = append(courses, &course)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return courses, nil
}

// GetTrainingGaps identifies officers with incomplete mandatory training
func (a AnalyticsModel) GetTrainingGaps(formationID int64, limit int) ([]*TrainingGap, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	query := `
		SELECT 
			o.id,
			o.first_name,
			o.last_name,
			o.registration_number,
			f.formation_name,
			28.0 as required_hours,
			COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) as completed_hours,
			28.0 - COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) as remaining_hours,
			CASE 
				WHEN 28.0 > 0 THEN 
					(COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) / 28.0) * 100
				ELSE 0
			END as completion_percent
		FROM officers o
		LEFT JOIN formations f ON o.formation_id = f.id
		LEFT JOIN officer_training ot ON o.id = ot.officer_id
		LEFT JOIN training_sessions ts ON ot.session_id = ts.id
		LEFT JOIN training_courses tc ON ts.course_id = tc.id AND tc.category = 'Mandatory'
		WHERE (o.formation_id = $1 OR $1 = 0)
		GROUP BY o.id, o.first_name, o.last_name, o.registration_number, f.formation_name
		HAVING COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) < 28.0
		ORDER BY remaining_hours DESC
		LIMIT $2
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.QueryContext(ctx, query, formationID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var gaps []*TrainingGap

	for rows.Next() {
		var gap TrainingGap
		err := rows.Scan(
			&gap.OfficerID,
			&gap.FirstName,
			&gap.LastName,
			&gap.RegistrationNumber,
			&gap.FormationName,
			&gap.RequiredHours,
			&gap.CompletedHours,
			&gap.RemainingHours,
			&gap.CompletionPercent,
		)
		if err != nil {
			return nil, err
		}
		gaps = append(gaps, &gap)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return gaps, nil
}

// GetTopPerformers retrieves officers with highest training completion rates
func (a AnalyticsModel) GetTopPerformers(limit int) ([]*TopPerformer, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	query := `
		SELECT 
			o.id,
			o.first_name,
			o.last_name,
			o.registration_number,
			rk.rank_name,
			f.formation_name,
			COUNT(DISTINCT CASE WHEN ot.date_completed IS NOT NULL THEN tc.id END) as total_courses,
			COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) as total_hours,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as completion_rate
		FROM officers o
		LEFT JOIN ranks rk ON o.rank_id = rk.id
		LEFT JOIN formations f ON o.formation_id = f.id
		INNER JOIN officer_training ot ON o.id = ot.officer_id
		INNER JOIN training_sessions ts ON ot.session_id = ts.id
		INNER JOIN training_courses tc ON ts.course_id = tc.id
		GROUP BY o.id, o.first_name, o.last_name, o.registration_number, rk.rank_name, f.formation_name
		HAVING COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) > 0
		ORDER BY total_hours DESC, completion_rate DESC
		LIMIT $1
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var performers []*TopPerformer

	for rows.Next() {
		var performer TopPerformer
		err := rows.Scan(
			&performer.OfficerID,
			&performer.FirstName,
			&performer.LastName,
			&performer.RegistrationNumber,
			&performer.RankName,
			&performer.FormationName,
			&performer.TotalCourses,
			&performer.TotalHours,
			&performer.CompletionRate,
		)
		if err != nil {
			return nil, err
		}
		performers = append(performers, &performer)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return performers, nil
}

// GetUpcomingSessions retrieves upcoming training sessions
func (a AnalyticsModel) GetUpcomingSessions(days int) ([]*UpcomingSession, error) {
	if days <= 0 || days > 365 {
		days = 30 // Default to next 30 days
	}

	query := `
		SELECT 
			ts.id,
			tc.course_name,
			ts.session_date,
			ts.location,
			f.formation_name,
			COUNT(ot.id) as enrolled_count,
			0 as capacity
		FROM training_sessions ts
		INNER JOIN training_courses tc ON ts.course_id = tc.id
		LEFT JOIN formations f ON ts.formation_id = f.id
		LEFT JOIN officer_training ot ON ts.id = ot.session_id
		WHERE ts.session_date >= CURRENT_DATE 
		  AND ts.session_date <= CURRENT_DATE + INTERVAL '1 day' * $1
		GROUP BY ts.id, tc.course_name, ts.session_date, ts.location, f.formation_name
		ORDER BY ts.session_date ASC, ts.start_time ASC
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := a.DB.QueryContext(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*UpcomingSession

	for rows.Next() {
		var session UpcomingSession
		err := rows.Scan(
			&session.SessionID,
			&session.CourseName,
			&session.SessionDate,
			&session.Location,
			&session.FormationName,
			&session.EnrolledCount,
			&session.Capacity,
		)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, &session)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}
