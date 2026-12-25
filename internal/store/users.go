package store

import (
	"context"
	"database/sql"
)

type User struct {
}

type UserStorage struct {
	db *sql.DB
}

func (s *UserStorage) CreateUser(ctx context.Context) (*User, error) {
	return &User{}, nil
}
