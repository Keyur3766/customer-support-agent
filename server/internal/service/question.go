package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
)

type QuestionContext struct {
	embedder    embedding.Embedder
	collections store.Collections
	// openai      embedding.OpenAIEmbedder
}

func NewQuestionContext(embedder embedding.Embedder, collection store.Collections) *QuestionContext {
	return &QuestionContext{embedder: embedder, collections: collection}
}

func (s *QuestionContext) AskQuestion(ctx context.Context, collectionName string, question string) (*model.LLMAnswer, error) {
	// create embedding for a question
	relevantChunks := ""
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

	// merge top score context
	for _, score := range topScorePoints {
		text := score.Payload["content"].GetStringValue()
		relevantChunks += text + "\n\n"
	}

	// Make OpenAI call
	answer, err := s.embedder.LLMAnswerQuestion(ctx, question, relevantChunks)

	if err != nil {
		return nil, err
	}

	response := &model.LLMAnswer{
		Answer: answer,
		Source: relevantChunks,
	}

	return response, nil
}
