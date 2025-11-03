package data

import (
	"context"
	"database/sql"
	"time"
)

// Region represents a police region
type Region struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// RegionModel wraps a sql.DB connection pool
type RegionModel struct {
	DB *sql.DB
}

// GetAll returns all regions
func (r RegionModel) GetAll() ([]*Region, error) {
	query := `
		SELECT id, region_name
		FROM regions
		ORDER BY region_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	regions := []*Region{}

	for rows.Next() {
		var region Region
		err := rows.Scan(
			&region.ID,
			&region.Name,
		)
		if err != nil {
			return nil, err
		}
		regions = append(regions, &region)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}

// Get returns a single region by ID
func (r RegionModel) Get(id int64) (*Region, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, region_name
		FROM regions
		WHERE id = $1
	`

	var region Region

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&region.ID,
		&region.Name,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &region, nil
}
