package store

import (
	"context"

	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/qdrant/go-client/qdrant"
)

type Collections interface {
	CreateCollection(ctx context.Context, collectionName string, vectorSize uint64) error

	InsertVector(ctx context.Context, collectionName string, chunks []model.Chunk) error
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
