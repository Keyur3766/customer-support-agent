package service

import (
	"context"
	"io"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/document"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/google/uuid"
)

// Documents handles upload and retrieval only. It has no embedder and no
// chunker — nothing here ever calls OpenAI.
type Documents struct {
	extractor document.Extractor
	docs      store.Documents
}

func NewDocuments(extractor document.Extractor, docs store.Documents) *Documents {
	return &Documents{extractor: extractor, docs: docs}
}

func (s *Documents) Upload(ctx context.Context, userID int64, filename string, r io.ReaderAt, size int64) (*model.Document, error) {
	content, err := s.extractor.Extract(r, size)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(content) == "" {
		return nil, ErrEmptyDocument
	}

	doc := &model.Document{
		ID:       uuid.NewString(),
		UserID:   userID,
		Filename: filename,
		Content:  content,
	}

	if err := s.docs.Create(ctx, doc); err != nil {
		return nil, err
	}

	return doc, nil
}

func (s *Documents) Get(ctx context.Context, userID int64, documentID string) (*model.Document, error) {
	doc, err := s.docs.GetByID(ctx, documentID, userID)
	if err != nil {
		return nil, mapDocumentError(err)
	}

	return doc, nil
}
