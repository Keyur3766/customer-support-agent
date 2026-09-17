package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/model"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
)

// rrfK is the rank constant from the original RRF paper; it dampens the
// influence of high ranks so a single list can't dominate the fused order.
const rrfK = 60

// rrf fuses two ranked result sets (e.g. semantic and BM25 search) into a
// single list ordered by reciprocal rank fusion score. Points present in
// both lists accumulate a score from each; a point's original payload and
// id are preserved on the fused entry.
func rrf(topScorePoints, bm25TopScorePoints []*qdrant.ScoredPoint) []*qdrant.ScoredPoint {
	scores := make(map[string]float64)
	points := make(map[string]*qdrant.ScoredPoint)

	addRanks := func(results []*qdrant.ScoredPoint) {
		for rank, point := range results {
			key := point.GetId().String()
			scores[key] += 1.0 / float64(rrfK+rank+1)
			if _, ok := points[key]; !ok {
				points[key] = point
			}
		}
	}
	addRanks(topScorePoints)
	addRanks(bm25TopScorePoints)

	fused := make([]*qdrant.ScoredPoint, 0, len(points))
	for key, point := range points {
		fused = append(fused, &qdrant.ScoredPoint{
			Id:      point.Id,
			Payload: point.Payload,
			Score:   float32(scores[key]),
		})
	}

	sort.Slice(fused, func(i, j int) bool {
		return fused[i].Score > fused[j].Score
	})

	return fused
}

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

	// fmt.Println("Top Score points: ", topScorePoints)
	// merge top score context
	relevantChunks := ""
	for _, score := range topScorePoints {
		relevantChunks += score.Payload["content"].GetStringValue() + "\n\n"
	}

	bm25TopScorePoints, err := s.collections.PerformBM25Search(ctx, collectionName, question, doc.ID)
	// jsonData, _ := json.MarshalIndent(bm25TopScorePoints, "", "  ")
	// fmt.Println(string(jsonData))
	// if err != nil {
	// 	return nil, err
	// }

	if err != nil {
		return nil, err
	}

	bm25Chunks := ""
	for _, score := range bm25TopScorePoints {
		bm25Chunks += score.Payload["content"].GetStringValue() + "\n\n"
	}

	fusedResult := rrf(bm25TopScorePoints, topScorePoints)

	fusedChunks := ""
	for _, score := range fusedResult {
		fusedChunks += score.Payload["content"].GetStringValue() + "\n\n"
	}

	// Make OpenAI call
	answer, err := s.embedder.LLMAnswerQuestion(ctx, question, fusedChunks)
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

	return &model.LLMAnswer{Answer: answer, Source: fusedChunks}, nil
}
