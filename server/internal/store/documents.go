package store

import (
	"context"
	"errors"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"gorm.io/gorm"
)

type DocumentsStore struct {
	db *gorm.DB
}

func (s *DocumentsStore) Create(ctx context.Context, doc *model.Document) error {
	return s.db.WithContext(ctx).Create(doc).Error
}

// GetByID scopes the lookup to the owner, so an unknown ID and someone else's
// ID are indistinguishable to the caller.
func (s *DocumentsStore) GetByID(ctx context.Context, id string, userID int64) (*model.Document, error) {
	var doc model.Document

	err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).First(&doc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &doc, nil
}

// ListByUserID returns every document owned by the user, most recently
// created first. An empty slice (not an error) means the user has none.
func (s *DocumentsStore) ListByUserID(ctx context.Context, userID int64) ([]model.Document, error) {
	docs := []model.Document{}

	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&docs).Error
	if err != nil {
		return nil, err
	}

	return docs, nil
}
