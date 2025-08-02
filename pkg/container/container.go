package container

import (
	"gmail-system/internal/interfaces"
	"sync"
)

// Container provides dependency injection for services
type Container struct {
	mu sync.RWMutex

	ruleEngine     interfaces.RuleEngine
}

// NewContainer creates a new dependency injection container
func NewContainer() *Container {
	return &Container{}
}

// SetRuleEngine sets the rule engine implementation
func (c *Container) SetRuleEngine(engine interfaces.RuleEngine) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ruleEngine = engine
}

// GetRuleEngine returns the rule engine implementation
func (c *Container) GetRuleEngine() interfaces.RuleEngine {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ruleEngine
}
