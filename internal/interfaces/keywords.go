package interfaces

import (
	"context"
	"time"
)

// Keyword represents a configured keyword for email matching
type Keyword struct {
	ID          int       `json:"id"`
	Keyword     string    `json:"keyword"`
	Description string    `json:"description"`
	Status      int       `json:"status"` // 1:enabled, 0:disabled
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// KeywordService interface defines methods for configuration management
type KeywordService interface {
	GetKeywords(ctx context.Context) ([]*Keyword, error)
	CreateKeyword(ctx context.Context, keyword *Keyword) error
	UpdateKeyword(ctx context.Context, id int, keyword *Keyword) error
	DeleteKeyword(ctx context.Context, id int) error
}
