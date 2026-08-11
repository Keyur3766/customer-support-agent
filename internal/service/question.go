package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/qdrant/go-client/qdrant"
)

type QuestionContext struct {
	embedder    embedding.Embedder
	collections store.Collections
}

func NewQuestionContext(embedder embedding.Embedder, collection store.Collections) *QuestionContext {
	return &QuestionContext{embedder: embedder, collections: collection}
}

func (s *QuestionContext) AskQuestion(ctx context.Context, collectionName string, question string) ([]*qdrant.ScoredPoint, error) {
	// create embedding for a question
	question = strings.TrimSpace(question)

	if question == "" {
		return nil, fmt.Errorf("%w: a collection name is required", ErrValidation)
	}

	questionVector, err := s.embedder.Embed(ctx, question)

	if err != nil {
		return nil, err
	}

	// Search in Qdrant to retrieve sementic content
	topScorePoints, err := s.collections.PerformSemanticSearch(ctx, collectionName, questionVector)

	if err != nil {
		return nil, err
	}

	return topScorePoints, nil

	// Make OpenAI call

}
