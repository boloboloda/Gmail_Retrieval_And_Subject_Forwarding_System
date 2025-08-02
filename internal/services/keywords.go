package services

import (
	"context"
	"fmt"
	"gmail-system/internal/interfaces"
	"gmail-system/internal/models"
	"gmail-system/internal/repository"
	"gmail-system/pkg/validator"
	"strings"
	"sync"
	"time"
)

type KeywordService struct {
	repo repository.KeywordRepository

	// Caching
	keywordCache      map[string]*interfaces.Keyword
	keywordCacheMutex sync.RWMutex
	cacheExpiry       time.Duration
	lastCacheUpdate   time.Time
}


// NewConfigService creates a new ConfigService instance
func NewKeywordService(keywordRepo repository.KeywordRepository) *KeywordService {
	return &KeywordService{
		repo:            keywordRepo,
		keywordCache:    make(map[string]*interfaces.Keyword),
		cacheExpiry:     5 * time.Minute, // Cache expires after 5 minutes
		lastCacheUpdate: time.Time{},
	}
}

// GetKeywords retrieves all keywords with caching
func (k *KeywordService) GetKeywords(ctx context.Context) ([]*interfaces.Keyword, error) {
	// Check if cache needs refresh
	if k.shouldRefreshCache() {
		if err := k.refreshKeywordCache(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh keyword cache: %w", err)
		}
	}

	k.keywordCacheMutex.RLock()
	defer k.keywordCacheMutex.RUnlock()

	keywords := make([]*interfaces.Keyword, 0, len(k.keywordCache))
	for _, keyword := range k.keywordCache {
		keywords = append(keywords, keyword)
	}

	return keywords, nil
}

// CreateKeyword creates a new keyword with validation
func (k *KeywordService) CreateKeyword(ctx context.Context, keyword *interfaces.Keyword) error {
	if err := k.validateKeyword(keyword); err != nil {
		return fmt.Errorf("keyword validation failed: %w", err)
	}

	// Check if keyword already exists
	exists, err := k.repo.Exists(ctx, keyword.Keyword)
	if err != nil {
		return fmt.Errorf("failed to check keyword existence: %w", err)
	}
	if exists {
		return fmt.Errorf("keyword '%s' already exists", keyword.Keyword)
	}

	// Convert to model and create
	modelKeyword := k.interfaceToModelKeyword(keyword)
	if err := k.repo.Create(ctx, modelKeyword); err != nil {
		return fmt.Errorf("failed to create keyword: %w", err)
	}

	// Update keyword with generated ID
	keyword.ID = modelKeyword.ID
	keyword.CreatedAt = modelKeyword.CreatedAt
	keyword.UpdatedAt = modelKeyword.UpdatedAt

	// Invalidate cache
	k.invalidateKeywordCache()

	return nil
}

// UpdateKeyword updates an existing keyword with validation
func (k *KeywordService) UpdateKeyword(ctx context.Context, id int, keyword *interfaces.Keyword) error {
	if err := k.validateKeyword(keyword); err != nil {
		return fmt.Errorf("keyword validation failed: %w", err)
	}

	// Check if keyword exists
	existing, err := k.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing keyword: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("keyword with ID %d not found", id)
	}

	// Check if new keyword name conflicts with another record
	if existing.Keyword != keyword.Keyword {
		exists, err := k.repo.Exists(ctx, keyword.Keyword)
		if err != nil {
			return fmt.Errorf("failed to check keyword existence: %w", err)
		}
		if exists {
			return fmt.Errorf("keyword '%s' already exists", keyword.Keyword)
		}
	}

	// Convert to model and update
	modelKeyword := k.interfaceToModelKeyword(keyword)
	modelKeyword.ID = id
	if err := k.repo.Update(ctx, id, modelKeyword); err != nil {
		return fmt.Errorf("failed to update keyword: %w", err)
	}

	// Invalidate cache
	k.invalidateKeywordCache()

	return nil
}

// DeleteKeyword deletes a keyword
func (k *KeywordService) DeleteKeyword(ctx context.Context, id int) error {
	// Check if keyword exists
	existing, err := k.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing keyword: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("keyword with ID %d not found", id)
	}

	if err := k.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete keyword: %w", err)
	}

	// Invalidate cache
	k.invalidateKeywordCache()

	return nil
}

// validateKeyword validates keyword input using the validator package
func (k *KeywordService) validateKeyword(keyword *interfaces.Keyword) error {
	if keyword == nil {
		return fmt.Errorf("keyword cannot be nil")
	}

	v := validator.New()

	// Validate keyword string
	v.ValidateKeyword("keyword", keyword.Keyword)

	// Normalize keyword after validation
	keyword.Keyword = strings.TrimSpace(strings.ToLower(keyword.Keyword))

	// Validate description length
	v.ValidateLength("description", keyword.Description, "description", 0, 255)

	// Validate status
	v.ValidateStatus("status", keyword.Status, "status")

	if v.HasErrors() {
		return v.Errors()
	}

	return nil
}

// Cache management methods
func (k *KeywordService) shouldRefreshCache() bool {
	return time.Since(k.lastCacheUpdate) > k.cacheExpiry
}

func (k *KeywordService) refreshKeywordCache(ctx context.Context) error {
	keywords, err := k.repo.GetAll(ctx)
	if err != nil {
		return err
	}

	k.keywordCacheMutex.Lock()
	defer k.keywordCacheMutex.Unlock()

	// Clear existing cache
	k.keywordCache = make(map[string]*interfaces.Keyword)

	// Populate cache
	for _, keyword := range keywords {
		interfaceKeyword := k.modelToInterfaceKeyword(keyword)
		k.keywordCache[keyword.Keyword] = interfaceKeyword
	}

	k.lastCacheUpdate = time.Now()
	return nil
}

func (k *KeywordService) invalidateKeywordCache() {
	k.keywordCacheMutex.Lock()
	defer k.keywordCacheMutex.Unlock()
	k.lastCacheUpdate = time.Time{} // Force refresh on next access
}

// Conversion methods between interface and model types
func (k *KeywordService) interfaceToModelKeyword(keyword *interfaces.Keyword) *models.Keywords {
	return &models.Keywords{
		ID:          keyword.ID,
		Keyword:     keyword.Keyword,
		Description: keyword.Description,
		Status:      keyword.Status,
		CreatedAt:   keyword.CreatedAt,
		UpdatedAt:   keyword.UpdatedAt,
	}
}

func (k *KeywordService) modelToInterfaceKeyword(keyword *models.Keywords) *interfaces.Keyword {
	return &interfaces.Keyword{
		ID:          keyword.ID,
		Keyword:     keyword.Keyword,
		Description: keyword.Description,
		Status:      keyword.Status,
		CreatedAt:   keyword.CreatedAt,
		UpdatedAt:   keyword.UpdatedAt,
	}
}