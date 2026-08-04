package store

import (
	"context"

	"github.com/qdrant/go-client/qdrant"
)

type Collections interface {
	CreateCollection(ctx context.Context, collectionName string, vectorSize uint64) error
}

// VectorStorage is the Qdrant counterpart to Storage. Vector search lives here;
// Postgres-backed records live in Storage.
type VectorStorage struct {
	Collections Collections
}

func NewQdrantStorage(client *qdrant.Client) VectorStorage {
	return VectorStorage{
		Collections: &CollectionsStore{client: client},
	}
}
