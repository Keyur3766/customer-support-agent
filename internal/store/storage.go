package store

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

type Storage struct {
	Users interface {
		Create(context.Context, *User) error
		GetByEmail(context.Context, string) (*User, error)
	}
}

func NewPostgresStorage(db *gorm.DB) Storage {
	return Storage{
		Users: &UsersStore{db: db},
	}
}
