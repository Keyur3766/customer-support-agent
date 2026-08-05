package store

import (
	"context"
	"fmt"
	"log"

	"github.com/qdrant/go-client/qdrant"
)

type CollectionsStore struct {
	client *qdrant.Client
}

// CreateCollection creates a cosine-distance collection of the given vector
// size. An existing collection is reported as ErrConflict rather than the raw
// Qdrant error so the service layer can map it without knowing about gRPC.
func (s *CollectionsStore) CreateCollection(ctx context.Context, collectionName string, vectorSize uint64) error {
	log.Println("reaching: ", collectionName)
	exists, err := s.client.CollectionExists(ctx, collectionName)
	if err != nil {
		return fmt.Errorf("check collection %q: %w", collectionName, err)
	}

	if exists {
		return ErrConflict
	}

	err = s.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     vectorSize,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		return fmt.Errorf("create collection %q: %w", collectionName, err)
	}

	return nil
}
