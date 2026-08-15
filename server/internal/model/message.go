package model

import "time"

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is one turn in a document's conversation history — either the
// question a user asked or the answer the LLM gave back for it.
type Message struct {
	ID         string    `gorm:"type:uuid;primaryKey" json:"id"`
	DocumentID string    `gorm:"type:uuid;index;not null" json:"document_id"`
	UserID     int64     `gorm:"index;not null" json:"user_id"`
	Role       Role      `gorm:"size:20;not null" json:"role"`
	Content    string    `gorm:"type:text;not null" json:"content"`
	Source     string    `gorm:"type:text" json:"source,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
