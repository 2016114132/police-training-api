package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/2016114132/police-training-api/internal/validator"
)

// Facilitator represents a training facilitator
type Facilitator struct {
	ID        int64    `json:"id"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	RankID    *int64   `json:"rank_id,omitempty"`
	PostingID *int64   `json:"posting_id,omitempty"`
	Rank      *Rank    `json:"rank,omitempty"`
	Posting   *Posting `json:"posting,omitempty"`
}

// FacilitatorModel wraps a sql.DB connection pool
type FacilitatorModel struct {
	DB *sql.DB
}

// ValidateFacilitator validates a facilitator record
func ValidateFacilitator(v *validator.Validator, facilitator *Facilitator) {
	v.Check(facilitator.FirstName != "", "first_name", "must be provided")
	v.Check(len(facilitator.FirstName) <= 100, "first_name", "must not be more than 100 bytes long")
	v.Check(facilitator.LastName != "", "last_name", "must be provided")
	v.Check(len(facilitator.LastName) <= 100, "last_name", "must not be more than 100 bytes long")
}

// Insert creates a new facilitator
func (f FacilitatorModel) Insert(facilitator *Facilitator) error {
	query := `
		INSERT INTO facilitators (first_name, last_name, rank_id, posting_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	args := []any{facilitator.FirstName, facilitator.LastName, facilitator.RankID, facilitator.PostingID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return f.DB.QueryRowContext(ctx, query, args...).Scan(&facilitator.ID)
}

// Get retrieves a single facilitator by ID
func (f FacilitatorModel) Get(id int64) (*Facilitator, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT f.id, f.first_name, f.last_name, f.rank_id, f.posting_id,
		       r.id, r.rank_name, r.rank_abbreviation,
		       p.id, p.posting_name, p.posting_abbreviation
		FROM facilitators f
		LEFT JOIN ranks r ON f.rank_id = r.id
		LEFT JOIN postings p ON f.posting_id = p.id
		WHERE f.id = $1
	`

	var facilitator Facilitator
	var rankID, postingID sql.NullInt64
	var rankName, rankAbbr, postingName, postingAbbr sql.NullString

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := f.DB.QueryRowContext(ctx, query, id).Scan(
		&facilitator.ID, &facilitator.FirstName, &facilitator.LastName,
		&facilitator.RankID, &facilitator.PostingID,
		&rankID, &rankName, &rankAbbr,
		&postingID, &postingName, &postingAbbr,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	if rankID.Valid {
		facilitator.Rank = &Rank{ID: rankID.Int64, Name: rankName.String}
		if rankAbbr.Valid {
			facilitator.Rank.Abbreviation = &rankAbbr.String
		}
	}

	if postingID.Valid {
		facilitator.Posting = &Posting{ID: postingID.Int64, Name: postingName.String}
		if postingAbbr.Valid {
			facilitator.Posting.Abbreviation = &postingAbbr.String
		}
	}

	return &facilitator, nil
}

// Update modifies an existing facilitator
func (f FacilitatorModel) Update(facilitator *Facilitator) error {
	query := `
		UPDATE facilitators
		SET first_name = $1, last_name = $2, rank_id = $3, posting_id = $4
		WHERE id = $5
	`

	args := []any{facilitator.FirstName, facilitator.LastName, facilitator.RankID, facilitator.PostingID, facilitator.ID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := f.DB.ExecContext(ctx, query, args...)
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

// Delete removes a facilitator
func (f FacilitatorModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `DELETE FROM facilitators WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := f.DB.ExecContext(ctx, query, id)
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

// GetAll retrieves all facilitators with optional filters and pagination
func (f FacilitatorModel) GetAll(name string, filters Filters) ([]*Facilitator, Metadata, error) {
	query := `
		SELECT count(*) OVER(), id, first_name, last_name, rank_id, posting_id
		FROM facilitators
		WHERE (LOWER(first_name || ' ' || last_name) LIKE LOWER($1) OR $1 = '')
		ORDER BY last_name, first_name
		LIMIT $2 OFFSET $3
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	namePattern := "%" + name + "%"
	args := []any{namePattern, filters.limit(), filters.offset()}

	rows, err := f.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	facilitators := []*Facilitator{}

	for rows.Next() {
		var facilitator Facilitator
		err := rows.Scan(&totalRecords, &facilitator.ID, &facilitator.FirstName, &facilitator.LastName,
			&facilitator.RankID, &facilitator.PostingID)
		if err != nil {
			return nil, Metadata{}, err
		}
		facilitators = append(facilitators, &facilitator)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)
	return facilitators, metadata, nil
}
