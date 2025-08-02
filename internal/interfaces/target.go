package interfaces

import (
	"context"
	"time"
)

// ForwardTarget represents a forwarding destination
type ForwardTarget struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Status    int       `json:"status"` // 1:enabled, 0:disabled
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TargetService interface defines methods for configuration management
type TargetService interface {
	GetTargets(ctx context.Context) ([]*ForwardTarget, error)
	CreateTarget(ctx context.Context, target *ForwardTarget) error
	UpdateTarget(ctx context.Context, id int, target *ForwardTarget) error
	DeleteTarget(ctx context.Context, id int) error
}
