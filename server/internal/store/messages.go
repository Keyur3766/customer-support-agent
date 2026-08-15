package store

import (
	"context"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"gorm.io/gorm"
)

type MessagesStore struct {
	db *gorm.DB
}

func (s *MessagesStore) Create(ctx context.Context, msg *model.Message) error {
	return s.db.WithContext(ctx).Create(msg).Error
}

// ListByDocument returns every message exchanged over a document, oldest
// first so the UI can render the conversation in order.
func (s *MessagesStore) ListByDocument(ctx context.Context, documentID string) ([]model.Message, error) {
	msgs := []model.Message{}

	err := s.db.WithContext(ctx).Where("document_id = ?", documentID).Order("created_at ASC").Find(&msgs).Error
	if err != nil {
		return nil, err
	}

	return msgs, nil
}
