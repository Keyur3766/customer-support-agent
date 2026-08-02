package main

import (
	"bytes"
	"context"
	"net/http"
	"strings"

	"github.com/Keyur3766/customer-support-agent/internal/env"
	"github.com/google/uuid"
	"github.com/ledongthuc/pdf"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

var chunkSize int = 200
var overLap int = 50

type Document struct {
	Id        string
	Content   string
	Embedding []float64
}

func (app *application) fileUploadHandler(w http.ResponseWriter, r *http.Request) {
	content := extractPdfText()

	chunks := ChunkText(content)

	var output []Document

	for _, chunk := range chunks {
		embedding, err := getEmbedding(chunk)

		if err != nil {
			panic(err)
		}

		doc := Document{
			Id:        uuid.NewString(),
			Content:   chunk,
			Embedding: embedding,
		}

		output = append(output, doc)
	}

	if err := jsonResponse(w, http.StatusOK, output); err != nil {
		app.internalServerError(w, r, err)
	}
}

func extractPdfText() string {
	f, r, err := pdf.Open("./test_doc_1.pdf")

	if err != nil {
		panic(err)
	}

	defer f.Close()

	var buf bytes.Buffer
	b, err := r.GetPlainText()

	if err != nil {
		panic(err)
	}

	buf.ReadFrom(b)

	content := buf.String()
	return content
}

func ChunkText(text string) []string {
	words := strings.Fields(text)

	var chunks []string
	for start := 0; start < len(words); {
		end := start + chunkSize

		if end > len(words) {
			end = len(words)
		}

		chunks = append(chunks, strings.Join(words[start:end], " "))

		if end == len(words) {
			break
		}

		start = end - overLap
	}

	return chunks
}

func getEmbedding(text string) ([]float64, error) {

	apiKey := env.GetString("OPEN_AI_KEY", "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")
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	res, err := client.Embeddings.New(
		context.Background(),
		openai.EmbeddingNewParams{
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: openai.String(text),
			},
			Model: openai.EmbeddingModelTextEmbedding3Small,
		},
	)

	if err != nil {
		return nil, err
	}

	return res.Data[0].Embedding, nil
}
