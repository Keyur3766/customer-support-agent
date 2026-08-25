package main

import (
	"log"

	"github.com/Keyur3766/customer-support-agent/internal/api"
	"github.com/Keyur3766/customer-support-agent/internal/config"
	"github.com/Keyur3766/customer-support-agent/internal/db"
	"github.com/Keyur3766/customer-support-agent/internal/document"
	"github.com/Keyur3766/customer-support-agent/internal/embedding"
	"github.com/Keyur3766/customer-support-agent/internal/service"
	"github.com/Keyur3766/customer-support-agent/internal/store"
	"github.com/joho/godotenv"
)

// main is wiring only: load config, build every dependency once, hand them to
// the server.
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded, falling back to the process environment")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("invalid configuration: ", err)
	}

	database, err := db.New(cfg.DB)
	if err != nil {
		log.Fatal("error while connecting to DB: ", err)
	}
	defer db.Close(database)

	qdrantClient, err := db.NewQdrantClient(cfg.Qdrant)
	if err != nil {
		log.Fatal("error while connecting to Qdrant Client: ", err)
	}
	defer qdrantClient.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatal("error while running migrations: ", err)
	}

	log.Println("database connection established successfully")

	storage := store.NewPostgresStorage(database)
	vectorStorage := store.NewQdrantStorage(qdrantClient)

	spendBudget := embedding.NewSpendBudget(cfg.Budget.CreditCeilingUSD)
	pricing := embedding.Pricing{
		EmbeddingPerMTokUSD: cfg.Budget.Pricing.EmbeddingPerMTokUSD,
		LLMInputPerMTokUSD:  cfg.Budget.Pricing.LLMInputPerMTokUSD,
		LLMOutputPerMTokUSD: cfg.Budget.Pricing.LLMOutputPerMTokUSD,
	}
	var embedder embedding.Embedder
	switch cfg.LLMProvider {
	case "gemini":
		embedder = embedding.NewGeminiEmbedder(cfg.Gemini.APIKey, cfg.Gemini.EmbeddingModel, cfg.Gemini.LLMModel, cfg.Gemini.EmbeddingDimension, pricing, spendBudget, cfg.Budget.MaxOutputTokens)
	default:
		embedder = embedding.NewOpenAIEmbedder(cfg.OpenAI.APIKey, cfg.OpenAI.EmbeddingModel, pricing, spendBudget, cfg.Budget.MaxOutputTokens)
	}
	chunker := document.NewChunker(cfg.OpenAI.ChunkSize, cfg.OpenAI.ChunkOverlap)
	extractor := document.NewExtractorRegistry()

	authService := service.NewAuth(storage.Users, cfg.Auth)
	documentsService := service.NewDocuments(extractor, storage.Documents, cfg.OpenAI.MaxDocumentChars)
	embeddingsService := service.NewEmbeddings(chunker, embedder, storage.Documents)
	collectionsService := service.NewCollections(vectorStorage.Collections, cfg.Qdrant.VectorSize)
	questionService := service.NewQuestionContext(embedder, vectorStorage.Collections, storage.Documents, storage.Messages, cfg.OpenAI.MaxQuestionChars)
	messagesService := service.NewMessages(storage.Documents, storage.Messages)

	server := api.NewServer(cfg, authService, documentsService, embeddingsService, collectionsService, questionService, messagesService)

	log.Fatal(server.Run())
}
