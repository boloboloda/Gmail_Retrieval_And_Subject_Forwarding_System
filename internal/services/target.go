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

// TargetService implements the interfaces.TargetService interface
type TargetService struct {
	repo              repository.TargetRepository

	// Caching
	targetCache       map[string]*interfaces.ForwardTarget
	targetCacheMutex  sync.RWMutex
	cacheExpiry       time.Duration
	lastCacheUpdate   time.Time
}

// NewTargetService creates a new TargetService instance
func NewTargetService(repo repository.TargetRepository) *TargetService {
	return &TargetService{
		repo:            repo,
		targetCache:     make(map[string]*interfaces.ForwardTarget),
		cacheExpiry:     5 * time.Minute, // Cache expires after 5 minutes
		lastCacheUpdate: time.Time{},
	}
}

// GetTargets retrieves all targets with caching
func (t *TargetService) GetTargets(ctx context.Context) ([]*interfaces.ForwardTarget, error) {
	// Check if cache needs refresh
	if t.shouldRefreshCache() {
		if err := t.refreshTargetCache(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh target cache: %w", err)
		}
	}

	t.targetCacheMutex.RLock()
	defer t.targetCacheMutex.RUnlock()

	targets := make([]*interfaces.ForwardTarget, 0, len(t.targetCache))
	for _, target := range t.targetCache {
		targets = append(targets, target)
	}

	return targets, nil
}

// CreateTarget creates a new target with validation
func (t *TargetService) CreateTarget(ctx context.Context, target *interfaces.ForwardTarget) error {
	if err := t.validateTarget(target); err != nil {
		return fmt.Errorf("target validation failed: %w", err)
	}

	// Check if target name already exists
	exists, err := t.repo.Exists(ctx, target.Name)
	if err != nil {
		return fmt.Errorf("failed to check target existence: %w", err)
	}
	if exists {
		return fmt.Errorf("target '%s' already exists", target.Name)
	}

	// Convert to model and create
	modelTarget := t.interfaceToModelTarget(target)
	if err := t.repo.Create(ctx, modelTarget); err != nil {
		return fmt.Errorf("failed to create target: %w", err)
	}

	// Update target with generated ID
	target.ID = modelTarget.ID
	target.CreatedAt = modelTarget.CreatedAt
	target.UpdatedAt = modelTarget.UpdatedAt

	// Invalidate cache
	t.invalidateTargetCache()

	return nil
}

// UpdateTarget updates an existing target with validation
func (t *TargetService) UpdateTarget(ctx context.Context, id int, target *interfaces.ForwardTarget) error {
	if err := t.validateTarget(target); err != nil {
		return fmt.Errorf("target validation failed: %w", err)
	}

	// Check if target exists
	existing, err := t.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing target: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("target with ID %d not found", id)
	}

	// Check if new target name conflicts with another record
	if existing.Name != target.Name {
		exists, err := t.repo.Exists(ctx, target.Name)
		if err != nil {
			return fmt.Errorf("failed to check target existence: %w", err)
		}
		if exists {
			return fmt.Errorf("target '%s' already exists", target.Name)
		}
	}

	// Convert to model and update
	modelTarget := t.interfaceToModelTarget(target)
	modelTarget.ID = id
	if err := t.repo.Update(ctx, id, modelTarget); err != nil {
		return fmt.Errorf("failed to update target: %w", err)
	}

	// Invalidate cache
	t.invalidateTargetCache()

	return nil
}

// DeleteTarget deletes a target
func (t *TargetService) DeleteTarget(ctx context.Context, id int) error {
	// Check if target exists
	existing, err := t.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get existing target: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("target with ID %d not found", id)
	}

	if err := t.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete target: %w", err)
	}

	// Invalidate cache
	t.invalidateTargetCache()

	return nil
}

// validateTarget validates target input using the validator package
func (t *TargetService) validateTarget(target *interfaces.ForwardTarget) error {
	if target == nil {
		return fmt.Errorf("target cannot be nil")
	}

	v := validator.New()

	// Validate target name
	v.ValidateTargetName("name", target.Name)

	// Normalize name after validation
	target.Name = strings.TrimSpace(target.Name)

	// Validate email
	v.ValidateRequired("email", target.Email, "email")
	v.ValidateEmail("email", target.Email, "email")
	v.ValidateLength("email", target.Email, "email", 0, 255)

	// Normalize email after validation
	target.Email = strings.TrimSpace(strings.ToLower(target.Email))

	// Validate status
	v.ValidateStatus("status", target.Status, "status")

	if v.HasErrors() {
		return v.Errors()
	}

	return nil
}

// Cache management methods
func (t *TargetService) shouldRefreshCache() bool {
	return time.Since(t.lastCacheUpdate) > t.cacheExpiry
}

func (t *TargetService) refreshTargetCache(ctx context.Context) error {
	targets, err := t.repo.GetAll(ctx)
	if err != nil {
		return err
	}

	t.targetCacheMutex.Lock()
	defer t.targetCacheMutex.Unlock()

	// Clear existing cache
	t.targetCache = make(map[string]*interfaces.ForwardTarget)

	// Populate cache
	for _, target := range targets {
		interfaceTarget := t.modelToInterfaceTarget(target)
		t.targetCache[target.Name] = interfaceTarget
	}

	t.lastCacheUpdate = time.Now()
	return nil
}

func (t *TargetService) invalidateTargetCache() {
	t.targetCacheMutex.Lock()
	defer t.targetCacheMutex.Unlock()
	t.lastCacheUpdate = time.Time{} // Force refresh on next access
}

func (t *TargetService) interfaceToModelTarget(target *interfaces.ForwardTarget) *models.ForwardTarget {
	return &models.ForwardTarget{
		ID:        target.ID,
		Name:      target.Name,
		Email:     target.Email,
		Status:    target.Status,
		CreatedAt: target.CreatedAt,
		UpdatedAt: target.UpdatedAt,
	}
}

func (t *TargetService) modelToInterfaceTarget(target *models.ForwardTarget) *interfaces.ForwardTarget {
	return &interfaces.ForwardTarget{
		ID:        target.ID,
		Name:      target.Name,
		Email:     target.Email,
		Status:    target.Status,
		CreatedAt: target.CreatedAt,
		UpdatedAt: target.UpdatedAt,
	}
}
