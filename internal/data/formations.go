package data

import (
	"context"
	"database/sql"
	"time"
)

// Formation represents a police formation/unit
type Formation struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	RegionID int64   `json:"region_id"`
	Region   *Region `json:"region,omitempty"`
}

// FormationModel wraps a sql.DB connection pool
type FormationModel struct {
	DB *sql.DB
}

// GetAll returns all formations, optionally filtered by region
func (f FormationModel) GetAll(regionID int64, includeRegion bool) ([]*Formation, error) {
	var query string
	var args []any

	if includeRegion {
		query = `
			SELECT f.id, f.formation_name, f.region_id,
			       r.id, r.region_name
			FROM formations f
			INNER JOIN regions r ON f.region_id = r.id
		`
	} else {
		query = `
			SELECT id, formation_name, region_id
			FROM formations
		`
	}

	// Add WHERE clause if filtering by region
	if regionID > 0 {
		query += ` WHERE region_id = $1`
		args = append(args, regionID)
	}

	query += ` ORDER BY formation_name`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := f.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	formations := []*Formation{}

	for rows.Next() {
		var formation Formation

		if includeRegion {
			formation.Region = &Region{}
			err := rows.Scan(
				&formation.ID,
				&formation.Name,
				&formation.RegionID,
				&formation.Region.ID,
				&formation.Region.Name,
			)
			if err != nil {
				return nil, err
			}
		} else {
			err := rows.Scan(
				&formation.ID,
				&formation.Name,
				&formation.RegionID,
			)
			if err != nil {
				return nil, err
			}
		}
		formations = append(formations, &formation)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return formations, nil
}

// Get returns a single formation by ID
func (f FormationModel) Get(id int64) (*Formation, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT f.id, f.formation_name, f.region_id,
		       r.id, r.region_name
		FROM formations f
		INNER JOIN regions r ON f.region_id = r.id
		WHERE f.id = $1
	`

	var formation Formation
	formation.Region = &Region{}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := f.DB.QueryRowContext(ctx, query, id).Scan(
		&formation.ID,
		&formation.Name,
		&formation.RegionID,
		&formation.Region.ID,
		&formation.Region.Name,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &formation, nil
}
