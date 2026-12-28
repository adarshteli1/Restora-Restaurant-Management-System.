package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lib/pq"
)

type User struct {
	UserId       int64     `json:"user_id"`
	FirstName    string    `json:"first_name" validate:"required,min=2,max=50"`
	LastName     string    `json:"last_name" validate:"required,min=2,max=50"`
	Email        string    `json:"email" validate:"email,required"`
	PasswordHash string    `json:"-"`
	RoleID       int64     `json:"role_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserStorage struct {
	db *sql.DB
}

func (s *UserStorage) CreateUser(ctx context.Context, user *User) error {
	query := `
			INSERT INTO users (first_name, last_name, email, password_hash, role_id)
			VALUES ($1,$2,$3,$4,(SELECT id FROM roles WHERE name =$5)) 
			RETURNING user_id,role_id ,created_at;
		`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.FirstName,
		user.LastName,
		user.Email,
		user.PasswordHash,
		"user",
	).Scan(
		&user.UserId,
		&user.RoleID,
		&user.CreatedAt,
	)

	if err != nil {
		var pqErr *pq.Error

		if errors.As(err, &pqErr) {
			switch pqErr.Constraint {
			case "users_email_key":
				return ErrDuplicateEmail
			}
		}

		return err
	}

	return nil
}

func (s *UserStorage) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	query := `
		SELECT user_id,first_name,last_name,email,password_hash,created_at
		FROM users
		where email=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		email,
	).Scan(
		&user.UserId,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (s *UserStorage) GetUserById(ctx context.Context, userId int64) (*User, error) {

	var user User

	query := `
		SELECT 
		u.user_id,u.first_name,u.last_name,u.email,u.created_at,u.role_id FROM users u 
		JOIN roles r ON u.role_id = r.id 
		WHERE u.user_id = $1;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		userId,
	).Scan(
		&user.UserId,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.CreatedAt,
		&user.RoleID,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrNotFound
		default:
			return nil, err
		}
	}
	return &user, nil
}
