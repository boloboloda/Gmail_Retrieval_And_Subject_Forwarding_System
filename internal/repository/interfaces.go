package repository

import (
	"context"
	"gmail-system/internal/models"
)

// KeywordRepository defines the interface for keyword data operations
type KeywordRepository interface {
	Create(ctx context.Context, keyword *models.Keywords) error
	GetByID(ctx context.Context, id int) (*models.Keywords, error)
	GetByKeyword(ctx context.Context, keyword string) (*models.Keywords, error)
	GetAll(ctx context.Context) ([]*models.Keywords, error)
	GetEnabled(ctx context.Context, limit, offset int) ([]*models.Keywords, error)
	Update(ctx context.Context, id int, keyword *models.Keywords) error
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, keyword string) (bool, error)
}

// TargetRepository defines the interface for target data operations
type TargetRepository interface {
	Create(ctx context.Context, target *models.ForwardTarget) error
	GetByID(ctx context.Context, id int) (*models.ForwardTarget, error)
	GetByName(ctx context.Context, name string) (*models.ForwardTarget, error)
	GetAll(ctx context.Context) ([]*models.ForwardTarget, error)
	GetEnabled(ctx context.Context, limit, offset int) ([]*models.ForwardTarget, error)
	Update(ctx context.Context, id int, target *models.ForwardTarget) error
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, name string) (bool, error)
}

// LogRepository defines the interface for log data operations
type LogRepository interface {
	Create(ctx context.Context, log *models.ForwardLog) error
	GetByID(ctx context.Context, id int) (*models.ForwardLog, error)
	GetAll(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error)
	GetByKeyword(ctx context.Context, keyword string, limit, offset int) ([]*models.ForwardLog, error)
	GetByStatus(ctx context.Context, status int, limit, offset int) ([]*models.ForwardLog, error)
	GetSuccessful(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error)
	GetFailed(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error)
	Count(ctx context.Context) (int64, error)
	CountByStatus(ctx context.Context, status int) (int64, error)
}
