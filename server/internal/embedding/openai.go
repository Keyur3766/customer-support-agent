package embedding

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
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

func (e *OpenAIEmbedder) LLMAnswerQuestion(ctx context.Context, question string, relevantChunks string) (string, error) {
	const instructions = `You are a knowledgeable assistant answering questions about documents a user has uploaded.

Ground every answer in the provided context, but reason over it like someone who actually understood the material — don't just parrot it back:
- Combine information scattered across multiple context chunks.
- Draw straightforward conclusions, comparisons, summaries, or calculations that logically follow from the context, even if they aren't spelled out word-for-word.
- If the context only partially answers the question, answer what you can and say what's missing.
- Only respond with "I don't have enough information in the provided documents to answer this question." when the context has nothing relevant to the question at all.
- Never invent facts, numbers, or names that aren't supported by the context.
- Be direct and concise. Skip preambles like "Based on the context provided".`

	input := fmt.Sprintf("Context:\n%s\n\nQuestion:\n%s", relevantChunks, question)

	response, err := e.client.Responses.New(
		ctx,
		responses.ResponseNewParams{
			Model:        "gpt-5.4-mini",
			Instructions: openai.String(instructions),
			Input: responses.ResponseNewParamsInputUnion{
				OfString: openai.String(input),
			},
		},
	)

	if err != nil {
		return "", err
	}

	return response.OutputText(), nil
}

func (e *OpenAIEmbedder) newClient() *openai.Client {
	e.once.Do(func() {
		e.client = openai.NewClient(option.WithAPIKey(e.apiKey))
	})

	return &e.client
}
