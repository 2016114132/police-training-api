package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/2016114132/police-training-api/internal/validator"
)

// Officer represents a police officer in the system
type Officer struct {
	ID                 int64      `json:"id"`
	FirstName          string     `json:"first_name"`
	MiddleName         *string    `json:"middle_name,omitempty"`
	LastName           string     `json:"last_name"`
	Sex                *string    `json:"sex,omitempty"`
	PhoneNumber        *string    `json:"phone_number,omitempty"`
	Email              *string    `json:"email,omitempty"`
	RegistrationNumber *string    `json:"registration_number,omitempty"`
	RegionID           *int64     `json:"region_id,omitempty"`
	PostingID          *int64     `json:"posting_id,omitempty"`
	RankID             *int64     `json:"rank_id,omitempty"`
	FormationID        *int64     `json:"formation_id,omitempty"`
	Region             *Region    `json:"region,omitempty"`
	Posting            *Posting   `json:"posting,omitempty"`
	Rank               *Rank      `json:"rank,omitempty"`
	Formation          *Formation `json:"formation,omitempty"`
}

// OfficerModel wraps a sql.DB connection pool
type OfficerModel struct {
	DB *sql.DB
}

// ValidateOfficer validates an officer record
func ValidateOfficer(v *validator.Validator, officer *Officer) {
	// First name is required
	v.Check(officer.FirstName != "", "first_name", "must be provided")
	v.Check(len(officer.FirstName) <= 100, "first_name", "must not be more than 100 bytes long")

	// Last name is required
	v.Check(officer.LastName != "", "last_name", "must be provided")
	v.Check(len(officer.LastName) <= 100, "last_name", "must not be more than 100 bytes long")

	// Middle name validation (optional)
	if officer.MiddleName != nil {
		v.Check(len(*officer.MiddleName) <= 100, "middle_name", "must not be more than 100 bytes long")
	}

	// Sex validation (optional, must be M or F if provided)
	if officer.Sex != nil {
		v.Check(*officer.Sex == "M" || *officer.Sex == "F", "sex", "must be either 'M' or 'F'")
	}

	// Email validation (optional)
	if officer.Email != nil && *officer.Email != "" {
		v.Check(validator.Matches(*officer.Email, validator.EmailRX), "email", "must be a valid email address")
	}
}

// Insert creates a new officer record
func (o OfficerModel) Insert(officer *Officer) error {
	query := `
		INSERT INTO officers (first_name, middle_name, last_name, sex, phone_number, 
		                      email, registration_number, region_id, posting_id, 
		                      rank_id, formation_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	args := []any{
		officer.FirstName,
		officer.MiddleName,
		officer.LastName,
		officer.Sex,
		officer.PhoneNumber,
		officer.Email,
		officer.RegistrationNumber,
		officer.RegionID,
		officer.PostingID,
		officer.RankID,
		officer.FormationID,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return o.DB.QueryRowContext(ctx, query, args...).Scan(
		&officer.ID,
	)
}

// Get retrieves a single officer by ID with related data
func (o OfficerModel) Get(id int64) (*Officer, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT o.id, o.first_name, o.middle_name, o.last_name, o.sex, 
		       o.phone_number, o.email, o.registration_number,
		       o.region_id, o.posting_id, o.rank_id, o.formation_id,
		       r.id, r.region_name,
		       p.id, p.posting_name, p.posting_abbreviation,
		       rk.id, rk.rank_name, rk.rank_abbreviation,
		       f.id, f.formation_name, f.region_id
		FROM officers o
		LEFT JOIN regions r ON o.region_id = r.id
		LEFT JOIN postings p ON o.posting_id = p.id
		LEFT JOIN ranks rk ON o.rank_id = rk.id
		LEFT JOIN formations f ON o.formation_id = f.id
		WHERE o.id = $1
	`

	var officer Officer

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var regionID, postingID, rankID, formationID sql.NullInt64
	var regionName, postingName, rankName, formationName sql.NullString
	var postingAbbr, rankAbbr sql.NullString
	var formationRegionID sql.NullInt64

	err := o.DB.QueryRowContext(ctx, query, id).Scan(
		&officer.ID,
		&officer.FirstName,
		&officer.MiddleName,
		&officer.LastName,
		&officer.Sex,
		&officer.PhoneNumber,
		&officer.Email,
		&officer.RegistrationNumber,
		&officer.RegionID,
		&officer.PostingID,
		&officer.RankID,
		&officer.FormationID,
		&regionID,
		&regionName,
		&postingID,
		&postingName,
		&postingAbbr,
		&rankID,
		&rankName,
		&rankAbbr,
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

	// Populate related objects if they exist
	if regionID.Valid {
		officer.Region = &Region{
			ID:   regionID.Int64,
			Name: regionName.String,
		}
	}

	if postingID.Valid {
		officer.Posting = &Posting{
			ID:   postingID.Int64,
			Name: postingName.String,
		}
		if postingAbbr.Valid {
			officer.Posting.Abbreviation = &postingAbbr.String
		}
	}

	if rankID.Valid {
		officer.Rank = &Rank{
			ID:   rankID.Int64,
			Name: rankName.String,
		}
		if rankAbbr.Valid {
			officer.Rank.Abbreviation = &rankAbbr.String
		}
	}

	if formationID.Valid {
		officer.Formation = &Formation{
			ID:       formationID.Int64,
			Name:     formationName.String,
			RegionID: formationRegionID.Int64,
		}
	}

	return &officer, nil
}

// Update modifies an existing officer record
func (o OfficerModel) Update(officer *Officer) error {
	query := `
		UPDATE officers
		SET first_name = $1, middle_name = $2, last_name = $3, sex = $4,
		    phone_number = $5, email = $6, registration_number = $7,
		    region_id = $8, posting_id = $9, rank_id = $10, formation_id = $11
		WHERE id = $12
	`

	args := []any{
		officer.FirstName,
		officer.MiddleName,
		officer.LastName,
		officer.Sex,
		officer.PhoneNumber,
		officer.Email,
		officer.RegistrationNumber,
		officer.RegionID,
		officer.PostingID,
		officer.RankID,
		officer.FormationID,
		officer.ID,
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

// Delete removes an officer record
func (o OfficerModel) Delete(id int64) error {
	if id < 1 {
		return ErrRecordNotFound
	}

	query := `
		DELETE FROM officers
		WHERE id = $1
	`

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

// GetAll retrieves all officers with optional filters and pagination
func (o OfficerModel) GetAll(firstName, lastName string, regionID, formationID, postingID, rankID int64, filters Filters) ([]*Officer, Metadata, error) {
	query := `
		SELECT count(*) OVER(), o.id, o.first_name, o.middle_name, o.last_name, 
		       o.sex, o.phone_number, o.email, o.registration_number,
		       o.region_id, o.posting_id, o.rank_id, o.formation_id
		FROM officers o
		WHERE (LOWER(o.first_name) LIKE LOWER($1) OR $1 = '')
		AND (LOWER(o.last_name) LIKE LOWER($2) OR $2 = '')
		AND (o.region_id = $3 OR $3 = 0)
		AND (o.formation_id = $4 OR $4 = 0)
		AND (o.posting_id = $5 OR $5 = 0)
		AND (o.rank_id = $6 OR $6 = 0)
		ORDER BY o.last_name, o.first_name
		LIMIT $7 OFFSET $8
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Add wildcards for LIKE search
	firstNamePattern := "%" + firstName + "%"
	lastNamePattern := "%" + lastName + "%"

	args := []any{
		firstNamePattern,
		lastNamePattern,
		regionID,
		formationID,
		postingID,
		rankID,
		filters.limit(),
		filters.offset(),
	}

	rows, err := o.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()

	totalRecords := 0
	officers := []*Officer{}

	for rows.Next() {
		var officer Officer

		err := rows.Scan(
			&totalRecords,
			&officer.ID,
			&officer.FirstName,
			&officer.MiddleName,
			&officer.LastName,
			&officer.Sex,
			&officer.PhoneNumber,
			&officer.Email,
			&officer.RegistrationNumber,
			&officer.RegionID,
			&officer.PostingID,
			&officer.RankID,
			&officer.FormationID,
		)
		if err != nil {
			return nil, Metadata{}, err
		}

		officers = append(officers, &officer)
	}

	if err = rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	metadata := calculateMetaData(totalRecords, filters.Page, filters.PageSize)

	return officers, metadata, nil
}
