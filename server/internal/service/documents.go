package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/document"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/google/uuid"
)

// extractorRegistry is the subset of document.ExtractorRegistry that
// Documents depends on, so tests can fake it without a real registry.
type extractorRegistry interface {
	Extract(ext string, r io.ReaderAt, size int64) (string, error)
}

// Documents handles upload and retrieval only. It has no embedder and no
// chunker — nothing here ever calls OpenAI.
type Documents struct {
	extractor      extractorRegistry
	docs           store.Documents
	maxContentSize int
}

// NewDocuments bounds accepted documents by extracted-text length, not file
// size — a small file can still decompress or extract into a huge amount of
// text, and content length is what ultimately drives embedding cost.
func NewDocuments(extractor extractorRegistry, docs store.Documents, maxContentSize int) *Documents {
	return &Documents{extractor: extractor, docs: docs, maxContentSize: maxContentSize}
}

func (s *Documents) Upload(ctx context.Context, userID int64, filename string, r io.ReaderAt, size int64) (*model.Document, error) {
	ext := filepath.Ext(filename)

	content, err := s.extractor.Extract(ext, r, size)
	if err != nil {
		if errors.Is(err, document.ErrUnsupportedFileType) {
			return nil, fmt.Errorf("%w: %s files are not supported", ErrValidation, ext)
		}
		return nil, err
	}

	if strings.TrimSpace(content) == "" {
		return nil, ErrEmptyDocument
	}
	if len(content) > s.maxContentSize {
		return nil, fmt.Errorf("%w: extracted text is too long (max %d characters, got %d) — try a shorter document", ErrValidation, s.maxContentSize, len(content))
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

func (s *Documents) ListByUser(ctx context.Context, userID int64) ([]model.Document, error) {
	docs, err := s.docs.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return docs, nil
}
