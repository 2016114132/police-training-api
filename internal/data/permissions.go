package data

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/lib/pq"
)

// Permission represents a single permission
type Permission struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// We will have the permissions in a slice which we will be able to search
type Permissions []string

// Is the permission code found for the Permissions slice
func (p Permissions) Include(code string) bool {
	return slices.Contains(p, code)
}

// Setup our model
type PermissionModel struct {
	DB *sql.DB
}

// GetAllForUser retrieves all permissions for a user through their role
func (p PermissionModel) GetAllForUser(userID int64) (Permissions, error) {
	query := `
		SELECT permissions.code
		FROM permissions 
		INNER JOIN role_permissions ON role_permissions.permission_id = permissions.id
		INNER JOIN roles ON role_permissions.role_id = roles.id
		INNER JOIN users ON users.role_id = roles.id
		WHERE users.id = $1
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := p.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	// Ensure to release resources after use
	defer rows.Close()
	// Store the permissions for the user in our slice
	var permissions Permissions
	for rows.Next() {
		var permission string

		err := rows.Scan(&permission)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	} // end of for loop

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

// GetAllForRole retrieves all permissions for a specific role
func (p PermissionModel) GetAllForRole(roleID int64) (Permissions, error) {
	query := `
		SELECT permissions.code
		FROM permissions 
		INNER JOIN role_permissions ON role_permissions.permission_id = permissions.id
		WHERE role_permissions.role_id = $1
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := p.DB.QueryContext(ctx, query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions Permissions
	for rows.Next() {
		var permission string
		err := rows.Scan(&permission)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return permissions, nil
}

// AddForRole adds permissions to a role
func (p PermissionModel) AddForRole(roleID int64, codes ...string) error {
	query := `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT $1, permissions.id FROM permissions 
		WHERE permissions.code = ANY($2)
		ON CONFLICT DO NOTHING
	`
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := p.DB.ExecContext(ctx, query, roleID, pq.Array(codes))
	return err
}
