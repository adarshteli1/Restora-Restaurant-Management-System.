package store

import (
	"context"
	"database/sql"
	"time"
)

type Roles struct {
	Id          int64     `json:"id"`
	Name        string    `json:"name"`
	Level       int64     `json:"level"`
	Description string    `json:"descriptsion"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RolesStorage struct {
	db *sql.DB
}

func (r *RolesStorage) GetRoleByName(ctx context.Context, RequiredRole string) (*Roles, error) {
	role := &Roles{}
	query := `
		SELECT id,name,level,description from roles where name=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := r.db.QueryRowContext(
		ctx,
		query,
		RequiredRole,
	).Scan(
		&role.Id,
		&role.Name,
		&role.Level,
		&role.Description,
	)
	if err != nil {
		return nil, err
	}
	return role, nil
}
func (r *RolesStorage) GetRoleByID(ctx context.Context, id int64) (*Roles, error) {
	query := `
        SELECT id, name, level, description, created_at, updated_at
        FROM roles
        WHERE id = $1;
    `

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	role := &Roles{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&role.Id,
		&role.Name,
		&role.Level,
		&role.Description,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return role, nil
}
