package store

import (
	"context"
	"errors"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

type Users interface {
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id int64) (*model.User, error)
}

type Documents interface {
	Create(ctx context.Context, doc *model.Document) error
	GetByID(ctx context.Context, id string, userID int64) (*model.Document, error)
}

type Storage struct {
	Users     Users
	Documents Documents
}

func NewPostgresStorage(db *gorm.DB) Storage {
	return Storage{
		Users:     &UsersStore{db: db},
		Documents: &DocumentsStore{db: db},
	}
}
