package store

import (
	"context"
	"fmt"
	"log"

	"github.com/Keyur3766/customer-support-agent/internal/model"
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
		VectorsConfig: qdrant.NewVectorsConfigMap(map[string]*qdrant.VectorParams{
			"dense": {
				Size:     vectorSize,
				Distance: qdrant.Distance_Cosine,
			},
		}),
		SparseVectorsConfig: qdrant.NewSparseVectorsConfig(map[string]*qdrant.SparseVectorParams{
			"bm25": {
				Modifier: qdrant.Modifier_Idf.Enum(),
			},
		}),
	})
	if err != nil {
		return fmt.Errorf("create collection %q: %w", collectionName, err)
	}

	// Filtering search results by document_id (see PerformSemanticSearch)
	// requires a payload index on that field.
	_, err = s.client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
		CollectionName: collectionName,
		FieldName:      "document_id",
		FieldType:      qdrant.FieldType_FieldTypeKeyword.Enum(),
	})
	if err != nil {
		return fmt.Errorf("index document_id on collection %q: %w", collectionName, err)
	}

	return nil
}

func (s *CollectionsStore) InsertVector(ctx context.Context, collectionName string, chunks []model.Chunk) error {
	points := make([]*qdrant.PointStruct, len(chunks))

	for i, chunk := range chunks {

		embedding := make([]float32, len(chunk.Embedding))
		for j, value := range chunk.Embedding {
			embedding[j] = float32(value)
		}
		points[i] = &qdrant.PointStruct{
			Id: qdrant.NewIDUUID(chunk.ID),

			Vectors: qdrant.NewVectorsMap(
				map[string]*qdrant.Vector{
					"dense": qdrant.NewVectorDense(embedding),
					"bm25": qdrant.NewVectorDocument(&qdrant.Document{
						Model: "qdrant/bm25",
						Text:  chunk.Content,
					}),
				},
			),

			Payload: qdrant.NewValueMap(map[string]any{
				"document_id": chunk.DocumentID,
				"chunk_index": chunk.Index,
				"content":     chunk.Content,
			}),
		}
	}

	_, err := s.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collectionName,
		Points:         points,
	})

	if err != nil {
		return fmt.Errorf("Error while upserting the data to %q: %w", collectionName, err)
	}

	return nil

}

// PerformSemanticSearch returns the chunks most relevant to question, scoped
// to documentID via a payload filter so chunks from other documents in the
// same collection are never returned.
func (s *CollectionsStore) PerformSemanticSearch(ctx context.Context, collectionName string, question []float64, documentID string) ([]*qdrant.ScoredPoint, error) {
	embedding := make([]float32, len(question))
	for j, value := range question {
		embedding[j] = float32(value)
	}

	scorePoints, err := s.client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: collectionName,
		Query:          qdrant.NewQueryDense(embedding),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewMatch("document_id", documentID)},
		},
		Limit:       qdrant.PtrOf(uint64(3)),
		WithPayload: qdrant.NewWithPayload(true),
		Using:       qdrant.PtrOf("dense"),
	})

	if err != nil {
		return nil, err
	}

	return scorePoints, nil
}

func (s *CollectionsStore) PerformBM25Search(ctx context.Context, collectionName string, question string, documentID string) ([]*qdrant.ScoredPoint, error) {
	result, err := s.client.Query(context.Background(), &qdrant.QueryPoints{
		CollectionName: collectionName,
		Query: qdrant.NewQueryNearest(
			qdrant.NewVectorInputDocument(&qdrant.Document{
				Model: "qdrant/bm25",
				Text:  question,
			}),
		),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewMatch("document_id", documentID)},
		},
		Using:       qdrant.PtrOf("bm25"),
		Limit:       qdrant.PtrOf(uint64(3)),
		WithPayload: qdrant.NewWithPayload(true),
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}
