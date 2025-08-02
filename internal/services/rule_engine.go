package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"gmail-system/internal/interfaces"
	"gmail-system/internal/repository"
)

var (
	// ErrInvalidSubjectFormat indicates the subject doesn't match expected format
	ErrInvalidSubjectFormat = errors.New("invalid subject format")
	// ErrKeywordNotFound indicates the keyword doesn't exist in database
	ErrKeywordNotFound = errors.New("keyword not found")
	// ErrTargetNotFound indicates the target doesn't exist in database
	ErrTargetNotFound = errors.New("target not found")
	// ErrKeywordDisabled indicates the keyword is disabled
	ErrKeywordDisabled = errors.New("keyword is disabled")
	// ErrTargetDisabled indicates the target is disabled
	ErrTargetDisabled = errors.New("target is disabled")
)

// ruleEngineService implements the RuleEngine interface
type ruleEngineService struct {
	keywordRepo       repository.KeywordRepository
	targetRepo        repository.TargetRepository
	subjectRegex      *regexp.Regexp
	subjectRegexAlt   *regexp.Regexp // 备用正则，支持不带方括号的格式
	cache             *ruleCache
	mu                sync.RWMutex
}

// ruleCache 规则缓存
type ruleCache struct {
	rules     map[string]*interfaces.ForwardingRule
	ttl       time.Duration
	lastCheck time.Time
	mu        sync.RWMutex
}

// NewRuleEngineService creates a new rule engine service
func NewRuleEngineService(keywordRepo repository.KeywordRepository, targetRepo repository.TargetRepository) interfaces.RuleEngine {
	// Regex pattern for "[keyword] - [target_name]" format
	// Allows for optional whitespace around the dash and components
	subjectRegex := regexp.MustCompile(`^\s*\[\s*([^[\]]+?)\s*\]\s*-\s*\[\s*([^[\]]+?)\s*\]\s*$`)
	
	// 备用正则，支持 "keyword - target_name" 格式（不带方括号）
	// 更严格的匹配：单个单词-单个单词，避免误匹配长邮件主题
	subjectRegexAlt := regexp.MustCompile(`^\s*([a-zA-Z0-9_]+)\s*-\s*([a-zA-Z0-9_]+)\s*$`)

	return &ruleEngineService{
		keywordRepo:     keywordRepo,
		targetRepo:      targetRepo,
		subjectRegex:    subjectRegex,
		subjectRegexAlt: subjectRegexAlt,
		cache: &ruleCache{
			rules: make(map[string]*interfaces.ForwardingRule),
			ttl:   5 * time.Minute, // 缓存5分钟
		},
	}
}

// ParseSubject parses an email subject for keyword and target name
func (r *ruleEngineService) ParseSubject(subject string) (*interfaces.ParsedSubject, error) {
	if subject == "" {
		return &interfaces.ParsedSubject{
			IsValid: false,
		}, ErrInvalidSubjectFormat
	}

	// 首先尝试标准格式 "[keyword] - [target_name]"
	matches := r.subjectRegex.FindStringSubmatch(subject)
	if len(matches) == 3 {
		keyword := strings.TrimSpace(matches[1])
		targetName := strings.TrimSpace(matches[2])

		if keyword != "" && targetName != "" {
			return &interfaces.ParsedSubject{
				Keyword:         keyword,
				TargetName:      targetName,
				IsValid:         true,
				OriginalSubject: subject,
			}, nil
		}
	}

	// 如果标准格式不匹配，尝试备用格式 "keyword - target_name"
	matchesAlt := r.subjectRegexAlt.FindStringSubmatch(subject)
	if len(matchesAlt) == 3 {
		keyword := strings.TrimSpace(matchesAlt[1])
		targetName := strings.TrimSpace(matchesAlt[2])

		if keyword != "" && targetName != "" {
			return &interfaces.ParsedSubject{
				Keyword:         keyword,
				TargetName:      targetName,
				IsValid:         true,
				OriginalSubject: subject,
			}, nil
		}
	}

	// 两种格式都不匹配
	return &interfaces.ParsedSubject{
		IsValid: false,
	}, ErrInvalidSubjectFormat
}

// ValidateRule validates that both keyword and target exist and are enabled
func (r *ruleEngineService) ValidateRule(ctx context.Context, keyword, targetName string) (*interfaces.ForwardingRule, error) {
	// 检查缓存
	if rule := r.getCachedRule(keyword, targetName); rule != nil {
		return rule, nil
	}
	// Get keyword from database
	keywordModel, err := r.keywordRepo.GetByKeyword(ctx, keyword)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrKeywordNotFound, keyword)
	}

	// Check if keyword is enabled
	if !keywordModel.IsEnabled() {
		return nil, fmt.Errorf("%w: %s", ErrKeywordDisabled, keyword)
	}

	// Get target from database
	targetModel, err := r.targetRepo.GetByName(ctx, targetName)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrTargetNotFound, targetName)
	}

	// Check if target is enabled
	if !targetModel.IsEnabled() {
		return nil, fmt.Errorf("%w: %s", ErrTargetDisabled, targetName)
	}

	rule := &interfaces.ForwardingRule{
		Keyword:     keyword,
		TargetName:  targetName,
		TargetEmail: targetModel.Email,
		IsEnabled:   true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 缓存规则
	r.cacheRule(keyword, targetName, rule)

	return rule, nil
}

// IsEnabled checks if both keyword and target are enabled
func (r *ruleEngineService) IsEnabled(ctx context.Context, keyword, targetName string) (bool, error) {
	// Get keyword from database
	keywordModel, err := r.keywordRepo.GetByKeyword(ctx, keyword)
	if err != nil {
		return false, err
	}

	// Check if keyword is enabled
	if !keywordModel.IsEnabled() {
		return false, nil
	}

	// Get target from database
	targetModel, err := r.targetRepo.GetByName(ctx, targetName)
	if err != nil {
		return false, err
	}

	// Check if target is enabled
	if !targetModel.IsEnabled() {
		return false, nil
	}

	return true, nil
}

// GetRule 获取转发规则
func (r *ruleEngineService) GetRule(ctx context.Context, keyword, targetName string) (*interfaces.ForwardingRule, error) {
	return r.ValidateRule(ctx, keyword, targetName)
}

// CreateRule 创建新的转发规则
func (r *ruleEngineService) CreateRule(ctx context.Context, rule *interfaces.ForwardingRule) error {
	// 这里需要实现创建规则的逻辑
	// 由于当前架构使用分离的keyword和target表，需要确保两者都存在

	// 验证关键词是否存在
	_, err := r.keywordRepo.GetByKeyword(ctx, rule.Keyword)
	if err != nil {
		return fmt.Errorf("关键词不存在: %w", err)
	}

	// 验证目标是否存在
	_, err = r.targetRepo.GetByName(ctx, rule.TargetName)
	if err != nil {
		return fmt.Errorf("目标不存在: %w", err)
	}

	// 清除相关缓存
	r.clearCache(rule.Keyword, rule.TargetName)

	return nil
}

// UpdateRule 更新转发规则
func (r *ruleEngineService) UpdateRule(ctx context.Context, rule *interfaces.ForwardingRule) error {
	// 这里需要实现更新规则的逻辑
	// 清除相关缓存
	r.clearCache(rule.Keyword, rule.TargetName)

	return nil
}

// DeleteRule 删除转发规则
func (r *ruleEngineService) DeleteRule(ctx context.Context, keyword, targetName string) error {
	// 这里需要实现删除规则的逻辑
	// 清除相关缓存
	r.clearCache(keyword, targetName)

	return nil
}

// ListRules 列出所有规则
func (r *ruleEngineService) ListRules(ctx context.Context, limit, offset int) ([]*interfaces.ForwardingRule, error) {
	// 获取所有关键词
	keywords, err := r.keywordRepo.GetEnabled(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("获取关键词列表失败: %w", err)
	}

	var rules []*interfaces.ForwardingRule

	for _, keyword := range keywords {
		// 获取所有目标
		targets, err := r.targetRepo.GetEnabled(ctx, 100, 0) // 假设目标数量不会太多
		if err != nil {
			continue
		}

		for _, target := range targets {
			if keyword.IsEnabled() && target.IsEnabled() {
				rule := &interfaces.ForwardingRule{
					Keyword:     keyword.Keyword,
					TargetName:  target.Name,
					TargetEmail: target.Email,
					IsEnabled:   true,
					CreatedAt:   keyword.CreatedAt,
					UpdatedAt:   keyword.UpdatedAt,
				}
				rules = append(rules, rule)
			}
		}
	}

	return rules, nil
}

// getCachedRule 获取缓存的规则
func (r *ruleEngineService) getCachedRule(keyword, targetName string) *interfaces.ForwardingRule {
	r.cache.mu.RLock()
	defer r.cache.mu.RUnlock()

	// 检查缓存是否过期
	if time.Since(r.cache.lastCheck) > r.cache.ttl {
		return nil
	}

	key := fmt.Sprintf("%s:%s", keyword, targetName)
	if rule, exists := r.cache.rules[key]; exists {
		return rule
	}

	return nil
}

// cacheRule 缓存规则
func (r *ruleEngineService) cacheRule(keyword, targetName string, rule *interfaces.ForwardingRule) {
	r.cache.mu.Lock()
	defer r.cache.mu.Unlock()

	key := fmt.Sprintf("%s:%s", keyword, targetName)
	r.cache.rules[key] = rule
	r.cache.lastCheck = time.Now()
}

// clearCache 清除指定规则的缓存
func (r *ruleEngineService) clearCache(keyword, targetName string) {
	r.cache.mu.Lock()
	defer r.cache.mu.Unlock()

	key := fmt.Sprintf("%s:%s", keyword, targetName)
	delete(r.cache.rules, key)
}

// ClearAllCache 清除所有缓存
func (r *ruleEngineService) ClearAllCache() {
	r.cache.mu.Lock()
	defer r.cache.mu.Unlock()

	r.cache.rules = make(map[string]*interfaces.ForwardingRule)
	r.cache.lastCheck = time.Time{}
}
