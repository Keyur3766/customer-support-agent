package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
)

// collectionNamePattern mirrors what Qdrant accepts as a collection name, so a
// bad name comes back as a 400 instead of a gRPC failure.
var collectionNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,254}$`)

// Collections owns the vector store's collections. The vector size comes from
// configuration rather than the caller so every collection stays compatible
// with the embedding model in use.
type Collections struct {
	collections store.Collections
	vectorSize  uint64
}

func NewCollections(collections store.Collections, vectorSize uint64) *Collections {
	return &Collections{collections: collections, vectorSize: vectorSize}
}

func (s *Collections) CreateCollection(ctx context.Context, name string) (*model.Collection, error) {
	name = strings.TrimSpace(name)

	if name == "" {
		return nil, fmt.Errorf("%w: a collection name is required", ErrValidation)
	}

	if !collectionNamePattern.MatchString(name) {
		return nil, fmt.Errorf("%w: a collection name may only contain letters, digits, '-' and '_'", ErrValidation)
	}

	if err := s.collections.CreateCollection(ctx, name, s.vectorSize); err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, ErrCollectionExists
		}
		return nil, err
	}

	return &model.Collection{Name: name, VectorSize: s.vectorSize}, nil
}

func (s *Collections) InsertVector(ctx context.Context, collectionName string, chunks []model.Chunk) error {
	return s.collections.InsertVector(ctx, collectionName, chunks)
}
