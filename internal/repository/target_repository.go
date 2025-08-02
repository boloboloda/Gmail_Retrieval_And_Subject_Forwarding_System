package repository

import (
	"context"
	"errors"
	"gmail-system/internal/db"
	"gmail-system/internal/models"

	"gorm.io/gorm"
)

// targetRepository implements TargetRepository interface
type targetRepository struct {
	db *gorm.DB
}

// NewTargetRepository creates a new target repository
func NewTargetRepository(ctx context.Context) TargetRepository {
	return &targetRepository{
		db: db.DB(ctx),
	}
}

// Create creates a new forward target
func (r *targetRepository) Create(ctx context.Context, target *models.ForwardTarget) error {
	// Validate email before creating
	if err := target.ValidateEmail(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(target).Error
}

// GetByID retrieves a target by ID
func (r *targetRepository) GetByID(ctx context.Context, id int) (*models.ForwardTarget, error) {
	var target models.ForwardTarget
	err := r.db.WithContext(ctx).First(&target, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &target, nil
}

// GetByName retrieves a target by name
func (r *targetRepository) GetByName(ctx context.Context, name string) (*models.ForwardTarget, error) {
	var target models.ForwardTarget
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&target).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &target, nil
}

// GetAll retrieves all targets
func (r *targetRepository) GetAll(ctx context.Context) ([]*models.ForwardTarget, error) {
	var targets []*models.ForwardTarget
	err := r.db.WithContext(ctx).Find(&targets).Error

	if err != nil {
		return nil, err
	}

	return targets, nil
}

// GetEnabled retrieves all enabled targets
func (r *targetRepository) GetEnabled(ctx context.Context, limit, offset int) ([]*models.ForwardTarget, error) {
	var targets []*models.ForwardTarget
	err := r.db.WithContext(ctx).Where("status = ?", 1).Limit(limit).Offset(offset).Find(&targets).Error

	if err != nil {
		return nil, err
	}

	return targets, nil
}

// Update updates a target by ID
func (r *targetRepository) Update(ctx context.Context, id int, target *models.ForwardTarget) error {
	// Validate email before updating
	if target.Email != "" {
		if err := target.ValidateEmail(); err != nil {
			return err
		}
	}

	result := r.db.WithContext(ctx).Model(&models.ForwardTarget{}).Where("id = ?", id).Updates(target)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete deletes a target by ID
func (r *targetRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&models.ForwardTarget{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Exists checks if a target exists by name
func (r *targetRepository) Exists(ctx context.Context, name string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ForwardTarget{}).Where("name = ?", name).Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
