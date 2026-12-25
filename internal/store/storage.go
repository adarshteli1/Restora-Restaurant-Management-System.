package store

import (
	"context"
	"database/sql"
)

type Storage struct {
	Users interface {
		CreateUser(context.Context) (*User, error)
	}
}

func NewPostgresStorage(db *sql.DB) Storage {
	return Storage{
		Users: &UserStorage{db},
	}
}
