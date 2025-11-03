package data

import (
	"context"
	"database/sql"
	"time"
)

// OfficerTrainingSummary represents training summary for an officer
type OfficerTrainingSummary struct {
	OfficerID          int64   `json:"officer_id"`
	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	RegistrationNumber *string `json:"registration_number,omitempty"`
	RankName           *string `json:"rank_name,omitempty"`
	FormationName      *string `json:"formation_name,omitempty"`
	TotalSessions      int     `json:"total_sessions"`
	CompletedSessions  int     `json:"completed_sessions"`
	AttendedSessions   int     `json:"attended_sessions"`
	TotalCreditHours   float64 `json:"total_credit_hours"`
	CompletionRate     float64 `json:"completion_rate"`
}

// FormationTrainingReport represents training statistics by formation
type FormationTrainingReport struct {
	FormationID       int64   `json:"formation_id"`
	FormationName     string  `json:"formation_name"`
	RegionName        string  `json:"region_name"`
	TotalOfficers     int     `json:"total_officers"`
	EnrolledOfficers  int     `json:"enrolled_officers"`
	TotalEnrollments  int     `json:"total_enrollments"`
	CompletedCount    int     `json:"completed_count"`
	TotalSessions     int     `json:"total_sessions"`
	AverageCompletion float64 `json:"average_completion_rate"`
}

// CourseStatistics represents statistics for a training course
type CourseStatistics struct {
	CourseID           int64   `json:"course_id"`
	CourseName         string  `json:"course_name"`
	Category           *string `json:"category,omitempty"`
	CreditHours        float64 `json:"credit_hours"`
	TotalSessions      int     `json:"total_sessions"`
	TotalEnrollments   int     `json:"total_enrollments"`
	CompletedCount     int     `json:"completed_count"`
	AttendanceRate     float64 `json:"attendance_rate"`
	CompletionRate     float64 `json:"completion_rate"`
	UniqueFacilitators int     `json:"unique_facilitators"`
}

// FacilitatorWorkload represents workload statistics for a facilitator
type FacilitatorWorkload struct {
	FacilitatorID int64   `json:"facilitator_id"`
	FirstName     string  `json:"first_name"`
	LastName      string  `json:"last_name"`
	RankName      *string `json:"rank_name,omitempty"`
	TotalSessions int     `json:"total_sessions"`
	TotalOfficers int     `json:"total_officers_trained"`
	UniqueCourses int     `json:"unique_courses"`
	TotalHours    float64 `json:"total_credit_hours"`
}

// RegionalTrainingStats represents training statistics by region
type RegionalTrainingStats struct {
	RegionID          int64   `json:"region_id"`
	RegionName        string  `json:"region_name"`
	TotalFormations   int     `json:"total_formations"`
	TotalOfficers     int     `json:"total_officers"`
	EnrolledOfficers  int     `json:"enrolled_officers"`
	TotalSessions     int     `json:"total_sessions"`
	TotalEnrollments  int     `json:"total_enrollments"`
	CompletedCount    int     `json:"completed_count"`
	AverageCompletion float64 `json:"average_completion_rate"`
}

// ReportsModel wraps a sql.DB connection pool
type ReportsModel struct {
	DB *sql.DB
}

// GetOfficerTrainingSummary retrieves training summary for a specific officer
func (r ReportsModel) GetOfficerTrainingSummary(officerID int64) (*OfficerTrainingSummary, error) {
	query := `
		SELECT 
			o.id,
			o.first_name,
			o.last_name,
			o.registration_number,
			rk.rank_name,
			f.formation_name,
			COUNT(ot.id) as total_sessions,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_sessions,
			COUNT(CASE WHEN ot.attendance_status = 'present' THEN 1 END) as attended_sessions,
			COALESCE(SUM(CASE WHEN ot.date_completed IS NOT NULL THEN tc.credit_hours ELSE 0 END), 0) as total_credit_hours,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as completion_rate
		FROM officers o
		LEFT JOIN officer_training ot ON o.id = ot.officer_id
		LEFT JOIN training_sessions ts ON ot.session_id = ts.id
		LEFT JOIN training_courses tc ON ts.course_id = tc.id
		LEFT JOIN ranks rk ON o.rank_id = rk.id
		LEFT JOIN formations f ON o.formation_id = f.id
		WHERE o.id = $1
		GROUP BY o.id, o.first_name, o.last_name, o.registration_number, rk.rank_name, f.formation_name
	`

	var summary OfficerTrainingSummary

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.DB.QueryRowContext(ctx, query, officerID).Scan(
		&summary.OfficerID,
		&summary.FirstName,
		&summary.LastName,
		&summary.RegistrationNumber,
		&summary.RankName,
		&summary.FormationName,
		&summary.TotalSessions,
		&summary.CompletedSessions,
		&summary.AttendedSessions,
		&summary.TotalCreditHours,
		&summary.CompletionRate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &summary, nil
}

// GetFormationTrainingReport retrieves training report for all formations or a specific one
func (r ReportsModel) GetFormationTrainingReport(formationID int64) ([]*FormationTrainingReport, error) {
	query := `
		SELECT 
			f.id,
			f.formation_name,
			reg.region_name,
			COUNT(DISTINCT o.id) as total_officers,
			COUNT(DISTINCT ot.officer_id) as enrolled_officers,
			COUNT(ot.id) as total_enrollments,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_count,
			COUNT(DISTINCT ts.id) as total_sessions,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as average_completion
		FROM formations f
		INNER JOIN regions reg ON f.region_id = reg.id
		LEFT JOIN officers o ON f.id = o.formation_id
		LEFT JOIN officer_training ot ON o.id = ot.officer_id
		LEFT JOIN training_sessions ts ON ot.session_id = ts.id AND ts.formation_id = f.id
		WHERE (f.id = $1 OR $1 = 0)
		GROUP BY f.id, f.formation_name, reg.region_name
		ORDER BY f.formation_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query, formationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []*FormationTrainingReport

	for rows.Next() {
		var report FormationTrainingReport
		err := rows.Scan(
			&report.FormationID,
			&report.FormationName,
			&report.RegionName,
			&report.TotalOfficers,
			&report.EnrolledOfficers,
			&report.TotalEnrollments,
			&report.CompletedCount,
			&report.TotalSessions,
			&report.AverageCompletion,
		)
		if err != nil {
			return nil, err
		}
		reports = append(reports, &report)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return reports, nil
}

// GetCourseStatistics retrieves statistics for all courses or a specific one
func (r ReportsModel) GetCourseStatistics(courseID int64) ([]*CourseStatistics, error) {
	query := `
		SELECT 
			tc.id,
			tc.course_name,
			tc.category,
			COALESCE(tc.credit_hours, 0) as credit_hours,
			COUNT(DISTINCT ts.id) as total_sessions,
			COUNT(ot.id) as total_enrollments,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_count,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.attendance_status = 'present' THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as attendance_rate,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as completion_rate,
			COUNT(DISTINCT sf.facilitator_id) as unique_facilitators
		FROM training_courses tc
		LEFT JOIN training_sessions ts ON tc.id = ts.course_id
		LEFT JOIN officer_training ot ON ts.id = ot.session_id
		LEFT JOIN session_facilitators sf ON ts.id = sf.session_id
		WHERE (tc.id = $1 OR $1 = 0)
		GROUP BY tc.id, tc.course_name, tc.category, tc.credit_hours
		ORDER BY tc.course_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*CourseStatistics

	for rows.Next() {
		var stat CourseStatistics
		err := rows.Scan(
			&stat.CourseID,
			&stat.CourseName,
			&stat.Category,
			&stat.CreditHours,
			&stat.TotalSessions,
			&stat.TotalEnrollments,
			&stat.CompletedCount,
			&stat.AttendanceRate,
			&stat.CompletionRate,
			&stat.UniqueFacilitators,
		)
		if err != nil {
			return nil, err
		}
		stats = append(stats, &stat)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}

// GetFacilitatorWorkload retrieves workload statistics for all facilitators or a specific one
func (r ReportsModel) GetFacilitatorWorkload(facilitatorID int64) ([]*FacilitatorWorkload, error) {
	query := `
		SELECT 
			f.id,
			f.first_name,
			f.last_name,
			rk.rank_name,
			COUNT(DISTINCT sf.session_id) as total_sessions,
			COUNT(DISTINCT ot.officer_id) as total_officers,
			COUNT(DISTINCT tc.id) as unique_courses,
			COALESCE(SUM(DISTINCT tc.credit_hours), 0) as total_hours
		FROM facilitators f
		LEFT JOIN session_facilitators sf ON f.id = sf.facilitator_id
		LEFT JOIN training_sessions ts ON sf.session_id = ts.id
		LEFT JOIN training_courses tc ON ts.course_id = tc.id
		LEFT JOIN officer_training ot ON ts.id = ot.session_id
		LEFT JOIN ranks rk ON f.rank_id = rk.id
		WHERE (f.id = $1 OR $1 = 0)
		GROUP BY f.id, f.first_name, f.last_name, rk.rank_name
		ORDER BY total_sessions DESC, f.last_name, f.first_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query, facilitatorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workloads []*FacilitatorWorkload

	for rows.Next() {
		var workload FacilitatorWorkload
		err := rows.Scan(
			&workload.FacilitatorID,
			&workload.FirstName,
			&workload.LastName,
			&workload.RankName,
			&workload.TotalSessions,
			&workload.TotalOfficers,
			&workload.UniqueCourses,
			&workload.TotalHours,
		)
		if err != nil {
			return nil, err
		}
		workloads = append(workloads, &workload)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return workloads, nil
}

// GetRegionalTrainingStats retrieves training statistics by region
func (r ReportsModel) GetRegionalTrainingStats(regionID int64) ([]*RegionalTrainingStats, error) {
	query := `
		SELECT 
			reg.id,
			reg.region_name,
			COUNT(DISTINCT f.id) as total_formations,
			COUNT(DISTINCT o.id) as total_officers,
			COUNT(DISTINCT ot.officer_id) as enrolled_officers,
			COUNT(DISTINCT ts.id) as total_sessions,
			COUNT(ot.id) as total_enrollments,
			COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END) as completed_count,
			CASE 
				WHEN COUNT(ot.id) > 0 THEN 
					(COUNT(CASE WHEN ot.date_completed IS NOT NULL THEN 1 END)::float / COUNT(ot.id)::float) * 100
				ELSE 0
			END as average_completion
		FROM regions reg
		LEFT JOIN formations f ON reg.id = f.region_id
		LEFT JOIN officers o ON reg.id = o.region_id
		LEFT JOIN officer_training ot ON o.id = ot.officer_id
		LEFT JOIN training_sessions ts ON ot.session_id = ts.id
		WHERE (reg.id = $1 OR $1 = 0)
		GROUP BY reg.id, reg.region_name
		ORDER BY reg.region_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query, regionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*RegionalTrainingStats

	for rows.Next() {
		var stat RegionalTrainingStats
		err := rows.Scan(
			&stat.RegionID,
			&stat.RegionName,
			&stat.TotalFormations,
			&stat.TotalOfficers,
			&stat.EnrolledOfficers,
			&stat.TotalSessions,
			&stat.TotalEnrollments,
			&stat.CompletedCount,
			&stat.AverageCompletion,
		)
		if err != nil {
			return nil, err
		}
		stats = append(stats, &stat)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return stats, nil
}
