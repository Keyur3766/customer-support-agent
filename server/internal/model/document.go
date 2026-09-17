package model

import (
	"time"
)

// Document is an uploaded file with its extracted text. Uploading persists it;
// embedding it is a separate, later call.
type Document struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    int64     `gorm:"index;not null" json:"user_id"`
	Filename  string    `gorm:"size:255;not null" json:"filename"`
	Content   string    `gorm:"type:text;not null" json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// Collection is a vector-store collection that document chunks are written to.
// It lives in Qdrant, not in Postgres, so it carries no GORM tags.
type Collection struct {
	Name       string `json:"name"`
	VectorSize uint64 `json:"vector_size"`
}

// Chunk is one window of a document's text plus its embedding vector. Not
// persisted yet — vectors belong in Qdrant, which is not wired up.
type Chunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Index      int       `json:"index"`
	Content    string    `json:"content"`
	Embedding  []float64 `json:"embedding"`
}

type LLMAnswer struct {
	Answer string `json:"answer"`
	Source string `json:"source"`

	// Bm25Result     []*qdrant.ScoredPoint
	// SemanticResult []*qdrant.ScoredPoint
	// FusedResult    []*qdrant.ScoredPoint
}
