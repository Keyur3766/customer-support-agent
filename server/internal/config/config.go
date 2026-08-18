// Package config holds every knob the application reads from the environment.
// Nothing outside this package should touch os.Getenv directly, so the full set
// of configuration is discoverable in one place.
package config

import (
	"errors"
	"time"

	"github.com/Keyur3766/customer-support-agent/internal/env"
)

type Config struct {
	Addr      string
	DB        DB
	Auth      Auth
	OpenAI    OpenAI
	Qdrant    Qdrant
	RateLimit RateLimit
	Budget    Budget
	CORS      CORS
}

// CORS controls which browser origins may call this API cross-origin.
type CORS struct {
	AllowedOrigins []string
}

type DB struct {
	Addr               string
	MaxOpenConnections int
	MaxIdleConnections int
	MaxIdleTime        time.Duration
}

type Auth struct {
	Secret string
	Exp    time.Duration
	Issuer string
}

type OpenAI struct {
	APIKey         string
	EmbeddingModel string
	ChunkSize      int
	ChunkOverlap   int
	// MaxQuestionChars and MaxDocumentChars bound the size of any single
	// OpenAI request — a runaway question or a huge upload would otherwise
	// burn a proportional amount of credit in one call, no matter how tight
	// the rate limits are.
	MaxQuestionChars int
	MaxDocumentChars int
}

// RateLimit holds every knob that caps how often — and how much — this
// server calls OpenAI. Nothing here is exact cost accounting, just cheap
// backstops so a single client (or a burst of guest accounts) can't run up
// the bill.
type RateLimit struct {
	// GlobalPerMinute caps total requests per client IP, across every route.
	GlobalPerMinute int
	// GuestSignupsPerHour caps POST /guest per IP — guests are free JWTs, so
	// without this a script can mint unlimited accounts to route around the
	// per-user limits below.
	GuestSignupsPerHour int
	// AskPerMinute and AskPerDay cap POST /ask per authenticated user — each
	// call makes one embedding request and one LLM request.
	AskPerMinute int
	AskPerDay    int
	// EmbeddingsPerHour caps POST /documents/{id}/embeddings per user — cost
	// scales with document size, so this is deliberately tighter than Ask.
	EmbeddingsPerHour int
}

// Budget bounds actual OpenAI dollar spend, on top of the request-count caps
// in RateLimit. Unlike RateLimit, it's not a per-window quota — it's a
// lifetime ceiling meant to sit under a fixed prepaid credit balance, tallied
// from the real token usage each OpenAI response reports. See
// internal/embedding.SpendBudget.
type Budget struct {
	// CreditCeilingUSD is the hard stop: once cumulative spend reaches this,
	// every further OpenAI call is refused (429) until the process restarts.
	// Set it comfortably under your actual account balance — it's an
	// in-process safety net, not a substitute for a spend limit on the
	// OpenAI account itself.
	CreditCeilingUSD float64
	// MaxOutputTokens bounds the worst-case cost of a single LLM call.
	// Without it, nothing stops a single answer (including any hidden
	// reasoning tokens) from generating an arbitrarily expensive response.
	MaxOutputTokens int64
	// Pricing lets the $/token rates be corrected without a code change if
	// OpenAI reprices — defaults reflect gpt-5.4-mini and
	// text-embedding-3-small as of 2026-08.
	Pricing PricingConfig
}

type PricingConfig struct {
	EmbeddingPerMTokUSD float64
	LLMInputPerMTokUSD  float64
	LLMOutputPerMTokUSD float64
}

type Qdrant struct {
	APIKey   string
	EndPoint string
	Port     int
	UseTLS   bool
	// VectorSize must match the dimension of OpenAI.EmbeddingModel, otherwise
	// Qdrant rejects every vector written to a collection created here.
	VectorSize uint64
}

func Load() (Config, error) {
	cfg := Config{
		Addr: env.GetString("ADDR", ":8080"),
		DB: DB{
			Addr:               env.GetString("DB_ADDR", "postgres://keyurnagar:3766@localhost/customer_support_agent?sslmode=disable"),
			MaxOpenConnections: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			MaxIdleConnections: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			MaxIdleTime:        env.GetDuration("DB_MAX_IDLE_TIME", 15*time.Minute),
		},
		Auth: Auth{
			Secret: env.GetString("JWT_SECRET", ""),
			Exp:    env.GetDuration("JWT_EXP", time.Hour*24*3),
			Issuer: env.GetString("JWT_ISS", "customer-support-agent"),
		},
		OpenAI: OpenAI{
			APIKey:           env.GetString("OPEN_AI_KEY", ""),
			EmbeddingModel:   env.GetString("OPEN_AI_EMBEDDING_MODEL", "text-embedding-3-small"),
			ChunkSize:        env.GetInt("CHUNK_SIZE", 200),
			ChunkOverlap:     env.GetInt("CHUNK_OVERLAP", 50),
			MaxQuestionChars: env.GetInt("OPEN_AI_MAX_QUESTION_CHARS", 2000),
			MaxDocumentChars: env.GetInt("OPEN_AI_MAX_DOCUMENT_CHARS", 200_000),
		},
		Qdrant: Qdrant{
			APIKey:     env.GetString("QDRANT_API_KEY", ""),
			EndPoint:   env.GetString("QDRANT_ENDPOINT", "localhost"),
			Port:       env.GetInt("QDRANT_PORT", 6334),
			UseTLS:     env.GetBool("QDRANT_USE_TLS", true),
			VectorSize: uint64(env.GetInt("QDRANT_VECTOR_SIZE", 1536)),
		},
		RateLimit: RateLimit{
			GlobalPerMinute:     env.GetInt("RATE_LIMIT_GLOBAL_PER_MINUTE", 60),
			GuestSignupsPerHour: env.GetInt("RATE_LIMIT_GUEST_PER_HOUR", 5),
			AskPerMinute:        env.GetInt("RATE_LIMIT_ASK_PER_MINUTE", 6),
			AskPerDay:           env.GetInt("RATE_LIMIT_ASK_PER_DAY", 20),
			EmbeddingsPerHour:   env.GetInt("RATE_LIMIT_EMBEDDINGS_PER_HOUR", 10),
		},
		Budget: Budget{
			CreditCeilingUSD: env.GetFloat("OPENAI_CREDIT_CEILING_USD", 4.50),
			MaxOutputTokens:  int64(env.GetInt("OPEN_AI_MAX_OUTPUT_TOKENS", 600)),
			Pricing: PricingConfig{
				EmbeddingPerMTokUSD: env.GetFloat("PRICING_EMBEDDING_PER_MTOK_USD", 0.02),
				LLMInputPerMTokUSD:  env.GetFloat("PRICING_LLM_INPUT_PER_MTOK_USD", 0.75),
				LLMOutputPerMTokUSD: env.GetFloat("PRICING_LLM_OUTPUT_PER_MTOK_USD", 4.50),
			},
		},
		CORS: CORS{
			AllowedOrigins: env.GetStringSlice("CORS_ALLOWED_ORIGINS", []string{
				"https://customer-support-agent-six-omega.vercel.app",
				"https://doc-lens.keyurnagar.dev",
				"http://localhost:5173",
			}),
		},
	}

	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.Auth.Secret == "" {
		return errors.New("JWT_SECRET is not set")
	}
	if c.OpenAI.APIKey == "" {
		return errors.New("OPEN_AI_KEY is not set")
	}
	if c.OpenAI.ChunkSize <= 0 {
		return errors.New("CHUNK_SIZE must be greater than 0")
	}
	if c.OpenAI.ChunkOverlap < 0 || c.OpenAI.ChunkOverlap >= c.OpenAI.ChunkSize {
		return errors.New("CHUNK_OVERLAP must be between 0 and CHUNK_SIZE")
	}
	if c.OpenAI.MaxQuestionChars <= 0 {
		return errors.New("OPEN_AI_MAX_QUESTION_CHARS must be greater than 0")
	}
	if c.OpenAI.MaxDocumentChars <= 0 {
		return errors.New("OPEN_AI_MAX_DOCUMENT_CHARS must be greater than 0")
	}
	if c.Qdrant.EndPoint == "" {
		return errors.New("QDRANT_ENDPOINT is not set")
	}
	if c.Qdrant.VectorSize == 0 {
		return errors.New("QDRANT_VECTOR_SIZE must be greater than 0")
	}
	if c.RateLimit.GlobalPerMinute <= 0 {
		return errors.New("RATE_LIMIT_GLOBAL_PER_MINUTE must be greater than 0")
	}
	if c.RateLimit.GuestSignupsPerHour <= 0 {
		return errors.New("RATE_LIMIT_GUEST_PER_HOUR must be greater than 0")
	}
	if c.RateLimit.AskPerMinute <= 0 {
		return errors.New("RATE_LIMIT_ASK_PER_MINUTE must be greater than 0")
	}
	if c.RateLimit.AskPerDay <= 0 {
		return errors.New("RATE_LIMIT_ASK_PER_DAY must be greater than 0")
	}
	if c.RateLimit.EmbeddingsPerHour <= 0 {
		return errors.New("RATE_LIMIT_EMBEDDINGS_PER_HOUR must be greater than 0")
	}
	if c.Budget.CreditCeilingUSD <= 0 {
		return errors.New("OPENAI_CREDIT_CEILING_USD must be greater than 0")
	}
	if c.Budget.MaxOutputTokens <= 0 {
		return errors.New("OPEN_AI_MAX_OUTPUT_TOKENS must be greater than 0")
	}
	if c.Budget.Pricing.EmbeddingPerMTokUSD < 0 || c.Budget.Pricing.LLMInputPerMTokUSD < 0 || c.Budget.Pricing.LLMOutputPerMTokUSD < 0 {
		return errors.New("PRICING_* values must not be negative")
	}
	if len(c.CORS.AllowedOrigins) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must not be empty")
	}

	return nil
}
