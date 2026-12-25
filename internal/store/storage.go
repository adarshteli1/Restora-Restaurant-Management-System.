package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resouce not found")
	ErrConflictFollow    = errors.New("resource already exits")
	ErrUserNotActive     = errors.New("user account is not activated")
	ErrEditConflict      = errors.New("edit conflict")
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrDuplicateUsername = errors.New("username already exists")
	QueryTimeOutDuration = time.Second * 5
)

type Storage struct {
	Users interface {
		CreateUser(context.Context, *User) error
		GetUserByEmail(context.Context, string) (*User, error)
		GetUserById(context.Context, int64) (*User, error)
	}
	Roles interface {
		GetRoleByName(context.Context, string) (*Roles, error)
	}
}

func NewPostgresStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UserStorage{db},
		Roles: &RolesStorage{db},
	}
}
