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

	return nil
}
