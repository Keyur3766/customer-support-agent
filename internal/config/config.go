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
	Addr   string
	DB     DB
	Auth   Auth
	OpenAI OpenAI
	Qdrant Qdrant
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
			APIKey:         env.GetString("OPEN_AI_KEY", ""),
			EmbeddingModel: env.GetString("OPEN_AI_EMBEDDING_MODEL", "text-embedding-3-small"),
			ChunkSize:      env.GetInt("CHUNK_SIZE", 200),
			ChunkOverlap:   env.GetInt("CHUNK_OVERLAP", 50),
		},
		Qdrant: Qdrant{
			APIKey:     env.GetString("QDRANT_API_KEY", ""),
			EndPoint:   env.GetString("QDRANT_ENDPOINT", "localhost"),
			Port:       env.GetInt("QDRANT_PORT", 6334),
			UseTLS:     env.GetBool("QDRANT_USE_TLS", true),
			VectorSize: uint64(env.GetInt("QDRANT_VECTOR_SIZE", 1536)),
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
	if c.Qdrant.EndPoint == "" {
		return errors.New("QDRANT_ENDPOINT is not set")
	}
	if c.Qdrant.VectorSize == 0 {
		return errors.New("QDRANT_VECTOR_SIZE must be greater than 0")
	}

	return nil
}
