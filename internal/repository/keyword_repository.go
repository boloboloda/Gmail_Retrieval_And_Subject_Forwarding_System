package repository

import (
	"context"
	"errors"
	"gmail-system/internal/db"
	"gmail-system/internal/models"

	"gorm.io/gorm"
)

// keywordRepository implements KeywordRepository interface
type keywordRepository struct {
	db *gorm.DB
}

// NewKeywordRepository creates a new keyword repository
func NewKeywordRepository(ctx context.Context) KeywordRepository {
	return &keywordRepository{
		db: db.DB(ctx),
	}
}

// Create creates a new keyword
func (r *keywordRepository) Create(ctx context.Context, keyword *models.Keywords) error {
	return r.db.WithContext(ctx).Create(keyword).Error
}

// GetByID retrieves a keyword by ID
func (r *keywordRepository) GetByID(ctx context.Context, id int) (*models.Keywords, error) {
	var keyword models.Keywords
	err := r.db.WithContext(ctx).First(&keyword, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &keyword, nil
}

// GetByKeyword retrieves a keyword by keyword string
func (r *keywordRepository) GetByKeyword(ctx context.Context, keyword string) (*models.Keywords, error) {
	var k models.Keywords
	err := r.db.WithContext(ctx).Where("keyword = ?", keyword).First(&k).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &k, nil
}

// GetAll retrieves all keywords
func (r *keywordRepository) GetAll(ctx context.Context) ([]*models.Keywords, error) {
	var keywords []*models.Keywords
	err := r.db.WithContext(ctx).Find(&keywords).Error

	if err != nil {
		return nil, err
	}

	return keywords, nil
}

// GetEnabled retrieves all enabled keywords
func (r *keywordRepository) GetEnabled(ctx context.Context, limit, offset int) ([]*models.Keywords, error) {
	var keywords []*models.Keywords
	err := r.db.WithContext(ctx).Where("status = ?", 1).Limit(limit).Offset(offset).Find(&keywords).Error

	if err != nil {
		return nil, err
	}

	return keywords, nil
}

// Update updates a keyword by ID
func (r *keywordRepository) Update(ctx context.Context, id int, keyword *models.Keywords) error {
	result := r.db.WithContext(ctx).Model(&models.Keywords{}).Where("id = ?", id).Updates(keyword)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Delete deletes a keyword by ID
func (r *keywordRepository) Delete(ctx context.Context, id int) error {
	result := r.db.WithContext(ctx).Delete(&models.Keywords{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Exists checks if a keyword exists
func (r *keywordRepository) Exists(ctx context.Context, keyword string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Keywords{}).Where("keyword = ?", keyword).Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
