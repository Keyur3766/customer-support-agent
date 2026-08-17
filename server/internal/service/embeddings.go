package service

import (
	"context"
	"errors"

	"github.com/Keyur3766/customer-support-agent/internal/document"
	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/google/uuid"
)

// Embeddings chunks a stored document and embeds the chunks. It runs only when
// its endpoint is called.
type Embeddings struct {
	chunker  document.Chunker
	embedder embedding.Embedder
	docs     store.Documents
}

func NewEmbeddings(chunker document.Chunker, embedder embedding.Embedder, docs store.Documents) *Embeddings {
	return &Embeddings{chunker: chunker, embedder: embedder, docs: docs}
}

func (s *Embeddings) CreateForDocument(ctx context.Context, userID int64, documentID string) ([]model.Chunk, error) {
	doc, err := s.docs.GetByID(ctx, documentID, userID)
	if err != nil {
		return nil, mapDocumentError(err)
	}

	chunks := s.chunker.Chunk(doc.Content)
	if len(chunks) == 0 {
		return nil, ErrEmptyDocument
	}

	vectors, err := s.embedder.EmbedBatch(ctx, chunks)
	if err != nil {
		return nil, mapEmbeddingError(err)
	}

	out := make([]model.Chunk, len(chunks))
	for i, chunk := range chunks {
		out[i] = model.Chunk{
			ID:         uuid.NewString(),
			DocumentID: doc.ID,
			Index:      i,
			Content:    chunk,
			Embedding:  vectors[i],
		}
	}

	return out, nil
}

func mapDocumentError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return ErrDocumentNotFound
	}

	return err
}

// mapEmbeddingError translates the embedding package's error vocabulary into
// this package's, same as mapDocumentError does for the store.
func mapEmbeddingError(err error) error {
	if errors.Is(err, embedding.ErrBudgetExceeded) {
		return ErrBudgetExceeded
	}

	return err
}
