package embedding

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// OpenAIEmbedder builds its client on the first embed call, not at startup, so
// booting the application touches nothing OpenAI-related. The client is then
// reused for every later call.
type OpenAIEmbedder struct {
	apiKey string
	model  openai.EmbeddingModel

	once   sync.Once
	client openai.Client
}

func NewOpenAIEmbedder(apiKey, model string) *OpenAIEmbedder {
	return &OpenAIEmbedder{
		apiKey: apiKey,
		model:  openai.EmbeddingModel(model),
	}
}

func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float64, error) {
	vectors, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	return vectors[0], nil
}

// EmbedBatch embeds every text in a single API call, which is both faster and
// cheaper than one request per chunk. Vectors come back in input order.
func (e *OpenAIEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, errors.New("no texts to embed")
	}

	res, err := e.newClient().Embeddings.New(ctx, openai.EmbeddingNewParams{
		Input: openai.EmbeddingNewParamsInputUnion{
			OfArrayOfStrings: texts,
		},
		Model: e.model,
	})
	if err != nil {
		return nil, fmt.Errorf("create embeddings: %w", err)
	}

	if len(res.Data) != len(texts) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(texts), len(res.Data))
	}

	vectors := make([][]float64, len(res.Data))
	for i, item := range res.Data {
		vectors[i] = item.Embedding
	}

	return vectors, nil
}

func (e *OpenAIEmbedder) newClient() *openai.Client {
	e.once.Do(func() {
		e.client = openai.NewClient(option.WithAPIKey(e.apiKey))
	})

	return &e.client
}
