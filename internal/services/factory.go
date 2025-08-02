package services

import (
	"gmail-system/internal/interfaces"
	"gmail-system/internal/repository"
)

// ServiceFactory 提供创建服务的工厂方法
type ServiceFactory struct {
	keywordRepo repository.KeywordRepository
	targetRepo  repository.TargetRepository
	logRepo     repository.LogRepository
}

// NewServiceFactory 创建新的服务工厂
func NewServiceFactory(
	keywordRepo repository.KeywordRepository,
	targetRepo repository.TargetRepository,
	logRepo repository.LogRepository,
) *ServiceFactory {
	return &ServiceFactory{
		keywordRepo: keywordRepo,
		targetRepo:  targetRepo,
		logRepo:     logRepo,
	}
}

// CreateRuleEngine 创建规则引擎服务实例
func (sf *ServiceFactory) CreateRuleEngine() interfaces.RuleEngine {
	return NewRuleEngineService(sf.keywordRepo, sf.targetRepo)
}
