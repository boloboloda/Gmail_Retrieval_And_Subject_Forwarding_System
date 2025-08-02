package repository

import (
	"context"
	"errors"
	"gmail-system/internal/db"
	"gmail-system/internal/models"

	"gorm.io/gorm"
)

// logRepository implements LogRepository interface
type logRepository struct {
	db *gorm.DB
}

// NewLogRepository creates a new log repository
func NewLogRepository(ctx context.Context) LogRepository {
	return &logRepository{
		db: db.DB(ctx),
	}
}

// Create creates a new forward log entry
func (r *logRepository) Create(ctx context.Context, log *models.ForwardLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetByID retrieves a log entry by ID
func (r *logRepository) GetByID(ctx context.Context, id int) (*models.ForwardLog, error) {
	var log models.ForwardLog
	err := r.db.WithContext(ctx).First(&log, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &log, nil
}

// GetAll retrieves all log entries with pagination
func (r *logRepository) GetAll(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error) {
	var logs []*models.ForwardLog
	query := r.db.WithContext(ctx).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	err := query.Find(&logs).Error

	if err != nil {
		return nil, err
	}

	return logs, nil
}

// GetByKeyword retrieves log entries by keyword with pagination
func (r *logRepository) GetByKeyword(ctx context.Context, keyword string, limit, offset int) ([]*models.ForwardLog, error) {
	var logs []*models.ForwardLog
	query := r.db.WithContext(ctx).Where("keyword = ?", keyword).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	err := query.Find(&logs).Error

	if err != nil {
		return nil, err
	}

	return logs, nil
}

// GetByStatus retrieves log entries by status with pagination
func (r *logRepository) GetByStatus(ctx context.Context, status int, limit, offset int) ([]*models.ForwardLog, error) {
	var logs []*models.ForwardLog
	query := r.db.WithContext(ctx).Where("forward_status = ?", status).Order("created_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	err := query.Find(&logs).Error

	if err != nil {
		return nil, err
	}

	return logs, nil
}

// GetSuccessful retrieves successful log entries with pagination
func (r *logRepository) GetSuccessful(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error) {
	return r.GetByStatus(ctx, 1, limit, offset)
}

// GetFailed retrieves failed log entries with pagination
func (r *logRepository) GetFailed(ctx context.Context, limit, offset int) ([]*models.ForwardLog, error) {
	return r.GetByStatus(ctx, 0, limit, offset)
}

// Count returns the total number of log entries
func (r *logRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ForwardLog{}).Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}

// CountByStatus returns the count of log entries by status
func (r *logRepository) CountByStatus(ctx context.Context, status int) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ForwardLog{}).Where("forward_status = ?", status).Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}
