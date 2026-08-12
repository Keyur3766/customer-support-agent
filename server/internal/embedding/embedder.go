// Package embedding wraps the vector-embedding provider. Callers depend on the
// Embedder interface, so swapping OpenAI for another provider is a wiring
// change in main.go and nothing else.
package embedding

import "context"

type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
	EmbedBatch(ctx context.Context, texts []string) ([][]float64, error)
	LLMAnswerQuestion(ctx context.Context, question string, relevantChunks string) (string, error)
}
