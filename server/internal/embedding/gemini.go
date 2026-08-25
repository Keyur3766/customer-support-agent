package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// geminiBaseURL is Google's Generative Language API, which is what backs the
// Gemini free tier (an API key from aistudio.google.com, no billing account
// required).
const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// GeminiEmbedder is a drop-in alternative to OpenAIEmbedder — same Embedder
// interface, backed by Gemini instead of OpenAI. It talks to the REST API
// directly rather than pulling in an SDK, since the API surface used here is
// small (embeddings + generateContent).
type GeminiEmbedder struct {
	apiKey          string
	embeddingModel  string
	llmModel        string
	pricing         Pricing
	budget          *SpendBudget
	maxOutputTokens int64
	// embeddingDimension, when non-zero, is passed to Gemini's
	// outputDimensionality parameter so its embeddings come back truncated
	// to a fixed size (Matryoshka representation learning) instead of the
	// model's native size. This is what lets a Gemini embedding model
	// (e.g. gemini-embedding-001's native 3072 dims) target an existing
	// Qdrant collection sized for a different provider (e.g. OpenAI's
	// 1536), without recreating it.
	embeddingDimension int64

	once       sync.Once
	httpClient *http.Client
}

func NewGeminiEmbedder(apiKey, embeddingModel, llmModel string, embeddingDimension int64, pricing Pricing, budget *SpendBudget, maxOutputTokens int64) *GeminiEmbedder {
	return &GeminiEmbedder{
		apiKey:             apiKey,
		embeddingModel:     embeddingModel,
		llmModel:           llmModel,
		embeddingDimension: embeddingDimension,
		pricing:            pricing,
		budget:             budget,
		maxOutputTokens:    maxOutputTokens,
	}
}

func (e *GeminiEmbedder) Embed(ctx context.Context, text string) ([]float64, error) {
	vectors, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	return vectors[0], nil
}

type geminiEmbedContentPart struct {
	Text string `json:"text"`
}

type geminiEmbedContent struct {
	Parts []geminiEmbedContentPart `json:"parts"`
}

type geminiBatchEmbedRequestItem struct {
	Model                string             `json:"model"`
	Content              geminiEmbedContent `json:"content"`
	OutputDimensionality int64              `json:"outputDimensionality,omitempty"`
}

type geminiBatchEmbedRequest struct {
	Requests []geminiBatchEmbedRequestItem `json:"requests"`
}

type geminiEmbedding struct {
	Values []float64 `json:"values"`
}

type geminiBatchEmbedResponse struct {
	Embeddings []geminiEmbedding `json:"embeddings"`
}

// EmbedBatch embeds every text in a single batchEmbedContents call. Vectors
// come back in input order.
func (e *GeminiEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, errors.New("no texts to embed")
	}

	if err := e.budget.Reserve(); err != nil {
		return nil, err
	}

	modelPath := "models/" + e.embeddingModel

	reqBody := geminiBatchEmbedRequest{Requests: make([]geminiBatchEmbedRequestItem, len(texts))}
	for i, text := range texts {
		reqBody.Requests[i] = geminiBatchEmbedRequestItem{
			Model:                modelPath,
			Content:              geminiEmbedContent{Parts: []geminiEmbedContentPart{{Text: text}}},
			OutputDimensionality: e.embeddingDimension,
		}
	}

	var res geminiBatchEmbedResponse
	if err := e.doPost(ctx, modelPath+":batchEmbedContents", reqBody, &res); err != nil {
		return nil, fmt.Errorf("create embeddings: %w", err)
	}

	// Gemini's embedding endpoints don't report token usage, and the free
	// tier has no per-token cost to tally anyway — nothing to record here.

	if len(res.Embeddings) != len(texts) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(texts), len(res.Embeddings))
	}

	vectors := make([][]float64, len(res.Embeddings))
	for i, item := range res.Embeddings {
		vectors[i] = item.Values
	}

	return vectors, nil
}

type geminiContentPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Parts []geminiContentPart `json:"parts"`
}

type geminiGenerationConfig struct {
	MaxOutputTokens int64 `json:"maxOutputTokens,omitempty"`
}

type geminiGenerateRequest struct {
	SystemInstruction *geminiContent         `json:"systemInstruction,omitempty"`
	Contents          []geminiContent        `json:"contents"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}

type geminiUsageMetadata struct {
	PromptTokenCount     int64 `json:"promptTokenCount"`
	CandidatesTokenCount int64 `json:"candidatesTokenCount"`
}

type geminiGenerateResponse struct {
	Candidates    []geminiCandidate   `json:"candidates"`
	UsageMetadata geminiUsageMetadata `json:"usageMetadata"`
}

func (e *GeminiEmbedder) LLMAnswerQuestion(ctx context.Context, question string, relevantChunks string) (string, error) {
	const instructions = `You are a knowledgeable assistant answering questions about documents a user has uploaded.

Ground every answer in the provided context, but reason over it like someone who actually understood the material — don't just parrot it back:
- Combine information scattered across multiple context chunks.
- Draw straightforward conclusions, comparisons, summaries, or calculations that logically follow from the context, even if they aren't spelled out word-for-word.
- If the context only partially answers the question, answer what you can and say what's missing.
- Only respond with "I don't have enough information in the provided documents to answer this question." when the context has nothing relevant to the question at all.
- Never invent facts, numbers, or names that aren't supported by the context.
- Be direct and concise. Skip preambles like "Based on the context provided".`

	if err := e.budget.Reserve(); err != nil {
		return "", err
	}

	input := fmt.Sprintf("Context:\n%s\n\nQuestion:\n%s", relevantChunks, question)

	reqBody := geminiGenerateRequest{
		SystemInstruction: &geminiContent{Parts: []geminiContentPart{{Text: instructions}}},
		Contents:          []geminiContent{{Parts: []geminiContentPart{{Text: input}}}},
		// Bounds the worst case cost/latency of a single call — without
		// this, nothing stops the model (including any hidden reasoning
		// tokens) from generating an arbitrarily long response.
		GenerationConfig: geminiGenerationConfig{MaxOutputTokens: e.maxOutputTokens},
	}

	var res geminiGenerateResponse
	modelPath := "models/" + e.llmModel
	if err := e.doPost(ctx, modelPath+":generateContent", reqBody, &res); err != nil {
		return "", err
	}

	cost := float64(res.UsageMetadata.PromptTokenCount)/1_000_000*e.pricing.LLMInputPerMTokUSD +
		float64(res.UsageMetadata.CandidatesTokenCount)/1_000_000*e.pricing.LLMOutputPerMTokUSD
	e.budget.Record(cost)

	if len(res.Candidates) == 0 || len(res.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini returned no candidates")
	}

	var answer strings.Builder
	for _, part := range res.Candidates[0].Content.Parts {
		answer.WriteString(part.Text)
	}

	return answer.String(), nil
}

func (e *GeminiEmbedder) client() *http.Client {
	e.once.Do(func() {
		e.httpClient = &http.Client{}
	})

	return e.httpClient
}

func (e *GeminiEmbedder) doPost(ctx context.Context, path string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal gemini request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, geminiBaseURL+"/"+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	// Sent as a header rather than a query param so the key doesn't end up
	// in request logs or URLs.
	req.Header.Set("x-goog-api-key", e.apiKey)

	res, err := e.client().Do(req)
	if err != nil {
		return fmt.Errorf("call gemini: %w", err)
	}
	defer res.Body.Close()

	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("read gemini response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("gemini request failed with status %d: %s", res.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode gemini response: %w", err)
	}

	return nil
}
