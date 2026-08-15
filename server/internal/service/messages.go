package service

import (
	"context"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
)

// Messages is a document's conversation history — every question asked and
// answer given for it, in order.
type Messages struct {
	documents store.Documents
	messages  store.Messages
}

func NewMessages(documents store.Documents, messages store.Messages) *Messages {
	return &Messages{documents: documents, messages: messages}
}

// ListByDocument returns a document's conversation history, oldest first.
// Looking the document up by owner first means a user can't read another
// user's conversation by guessing a document ID.
func (s *Messages) ListByDocument(ctx context.Context, userID int64, documentID string) ([]model.Message, error) {
	doc, err := s.documents.GetByID(ctx, documentID, userID)
	if err != nil {
		return nil, mapDocumentError(err)
	}

	return s.messages.ListByDocument(ctx, doc.ID)
}
