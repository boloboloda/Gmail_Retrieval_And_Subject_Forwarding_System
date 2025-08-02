package interfaces

import (
	"context"
	"time"
)

// ParsedSubject 解析后的主题结构
type ParsedSubject struct {
	Keyword         string // 关键词
	TargetName      string // 目标名称
	IsValid         bool   // 是否有效
	OriginalSubject string // 原始主题
}

// ForwardingRule 转发规则结构
type ForwardingRule struct {
	ID          uint      `json:"id"`
	Keyword     string    `json:"keyword"`     // 关键词
	TargetName  string    `json:"target_name"` // 目标名称
	TargetEmail string    `json:"target_email"` // 目标邮箱
	IsEnabled   bool      `json:"is_enabled"`  // 是否启用
	Description string    `json:"description"` // 描述
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RuleEngine 规则引擎接口
type RuleEngine interface {
	// ParseSubject 解析邮件主题
	ParseSubject(subject string) (*ParsedSubject, error)
	
	// ValidateRule 验证转发规则
	ValidateRule(ctx context.Context, keyword, targetName string) (*ForwardingRule, error)
	
	// IsEnabled 检查规则是否启用
	IsEnabled(ctx context.Context, keyword, targetName string) (bool, error)
	
	// GetRule 获取转发规则
	GetRule(ctx context.Context, keyword, targetName string) (*ForwardingRule, error)
	
	// CreateRule 创建新的转发规则
	CreateRule(ctx context.Context, rule *ForwardingRule) error
	
	// UpdateRule 更新转发规则
	UpdateRule(ctx context.Context, rule *ForwardingRule) error
	
	// DeleteRule 删除转发规则
	DeleteRule(ctx context.Context, keyword, targetName string) error
	
	// ListRules 列出所有规则
	ListRules(ctx context.Context, limit, offset int) ([]*ForwardingRule, error)
}
