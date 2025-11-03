package data

import (
	"context"
	"database/sql"
	"time"
)

// Rank represents a police rank
type Rank struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Abbreviation *string `json:"abbreviation,omitempty"`
}

// RankModel wraps a sql.DB connection pool
type RankModel struct {
	DB *sql.DB
}

// GetAll returns all ranks
func (r RankModel) GetAll() ([]*Rank, error) {
	query := `
		SELECT id, rank_name, rank_abbreviation
		FROM ranks
		ORDER BY id
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ranks := []*Rank{}

	for rows.Next() {
		var rank Rank
		err := rows.Scan(
			&rank.ID,
			&rank.Name,
			&rank.Abbreviation,
		)
		if err != nil {
			return nil, err
		}
		ranks = append(ranks, &rank)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return ranks, nil
}

// Get returns a single rank by ID
func (r RankModel) Get(id int64) (*Rank, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, rank_name, rank_abbreviation
		FROM ranks
		WHERE id = $1
	`

	var rank Rank

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&rank.ID,
		&rank.Name,
		&rank.Abbreviation,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &rank, nil
}
