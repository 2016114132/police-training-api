package data

import (
	"context"
	"database/sql"
	"time"
)

// Posting represents a police posting/assignment
type Posting struct {
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	Abbreviation *string `json:"abbreviation,omitempty"`
}

// PostingModel wraps a sql.DB connection pool
type PostingModel struct {
	DB *sql.DB
}

// GetAll returns all postings
func (p PostingModel) GetAll() ([]*Posting, error) {
	query := `
		SELECT id, posting_name, posting_abbreviation
		FROM postings
		ORDER BY posting_name
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := p.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	postings := []*Posting{}

	for rows.Next() {
		var posting Posting
		err := rows.Scan(
			&posting.ID,
			&posting.Name,
			&posting.Abbreviation,
		)
		if err != nil {
			return nil, err
		}
		postings = append(postings, &posting)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return postings, nil
}

// Get returns a single posting by ID
func (p PostingModel) Get(id int64) (*Posting, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, posting_name, posting_abbreviation
		FROM postings
		WHERE id = $1
	`

	var posting Posting

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := p.DB.QueryRowContext(ctx, query, id).Scan(
		&posting.ID,
		&posting.Name,
		&posting.Abbreviation,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &posting, nil
}
