package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/google/uuid"
)

type QuestionContext struct {
	embedder         embedding.Embedder
	collections      store.Collections
	documents        store.Documents
	messages         store.Messages
	maxQuestionChars int
}

func NewQuestionContext(embedder embedding.Embedder, collections store.Collections, documents store.Documents, messages store.Messages, maxQuestionChars int) *QuestionContext {
	return &QuestionContext{embedder: embedder, collections: collections, documents: documents, messages: messages, maxQuestionChars: maxQuestionChars}
}

// AskQuestion answers a question against a single document's chunks and
// records both the question and the answer as messages in that document's
// conversation history.
func (s *QuestionContext) AskQuestion(ctx context.Context, collectionName string, userID int64, documentID string, question string) (*model.LLMAnswer, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return nil, fmt.Errorf("%w: a question is required", ErrValidation)
	}
	if len(question) > s.maxQuestionChars {
		return nil, fmt.Errorf("%w: question must be %d characters or fewer", ErrValidation, s.maxQuestionChars)
	}

	doc, err := s.documents.GetByID(ctx, documentID, userID)
	if err != nil {
		return nil, mapDocumentError(err)
	}

	questionVector, err := s.embedder.Embed(ctx, question)
	if err != nil {
		return nil, mapEmbeddingError(err)
	}

	// Search in Qdrant, scoped to this document's chunks only.
	topScorePoints, err := s.collections.PerformSemanticSearch(ctx, collectionName, questionVector, doc.ID)
	if err != nil {
		return nil, err
	}

	// merge top score context
	relevantChunks := ""
	for _, score := range topScorePoints {
		relevantChunks += score.Payload["content"].GetStringValue() + "\n\n"
	}

	// Make OpenAI call
	answer, err := s.embedder.LLMAnswerQuestion(ctx, question, relevantChunks)
	if err != nil {
		return nil, mapEmbeddingError(err)
	}

	if err := s.messages.Create(ctx, &model.Message{
		ID:         uuid.NewString(),
		DocumentID: doc.ID,
		UserID:     userID,
		Role:       model.RoleUser,
		Content:    question,
	}); err != nil {
		return nil, err
	}

	if err := s.messages.Create(ctx, &model.Message{
		ID:         uuid.NewString(),
		DocumentID: doc.ID,
		UserID:     userID,
		Role:       model.RoleAssistant,
		Content:    answer,
		Source:     relevantChunks,
	}); err != nil {
		return nil, err
	}

	return &model.LLMAnswer{Answer: answer, Source: relevantChunks}, nil
}
