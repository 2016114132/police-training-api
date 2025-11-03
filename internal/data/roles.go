package data

import (
	"context"
	"database/sql"
	"time"
)

// Role represents a user role in the system
type Role struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// RoleModel wraps a database connection pool
type RoleModel struct {
	DB *sql.DB
}

// Get retrieves a role by ID
func (r RoleModel) Get(id int64) (*Role, error) {
	if id < 1 {
		return nil, ErrRecordNotFound
	}

	query := `
		SELECT id, name
		FROM roles
		WHERE id = $1
	`

	var role Role
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.DB.QueryRowContext(ctx, query, id).Scan(&role.ID, &role.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &role, nil
}

// GetByName retrieves a role by name
func (r RoleModel) GetByName(name string) (*Role, error) {
	query := `
		SELECT id, name
		FROM roles
		WHERE name = $1
	`

	var role Role
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := r.DB.QueryRowContext(ctx, query, name).Scan(&role.ID, &role.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	return &role, nil
}

// GetAll retrieves all roles
func (r RoleModel) GetAll() ([]*Role, error) {
	query := `
		SELECT id, name
		FROM roles
		ORDER BY id
	`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []*Role{}
	for rows.Next() {
		var role Role
		err := rows.Scan(&role.ID, &role.Name)
		if err != nil {
			return nil, err
		}
		roles = append(roles, &role)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}
