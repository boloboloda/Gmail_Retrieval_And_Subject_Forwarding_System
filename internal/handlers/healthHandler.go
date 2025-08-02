package handlers

import (
	"net/http"

	"context"
	"gmail-system/internal/interfaces"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	keywordService interfaces.KeywordService
}

// NewHealthHandler 创建健康检查处理器
func NewHealthHandler(service interfaces.KeywordService) *HealthHandler {
	return &HealthHandler{
		keywordService: service,
	}
}

// Health godoc
// @Tags health
// @Summary 健康检查
// @Description 检查应用程序的基本健康状态
// @Produce json
// @Success 200 {object} map[string]interface{} "健康状态响应"
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
		"service":   "email-forwarding-system",
	})
}

// Readiness godoc
// @Tags health
// @Summary 就绪检查
// @Description 检查应用程序是否准备好接收流量，包括数据库连接测试（用于K8s readiness probe）
// @Produce json
// @Success 200 {object} map[string]interface{} "就绪状态响应"
// @Failure 503 {object} map[string]interface{} "服务不可用响应"
// @Router /api/v1/health/readiness [get]
func (h *HealthHandler) Readiness(c *gin.Context) {
	// 检查服务是否就绪
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	// 通过尝试获取关键词来测试数据库连接
	_, err := h.keywordService.GetKeywords(ctx)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "database connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().UTC(),
	})
}

// Liveness godoc
// @Tags health
// @Summary 存活检查
// @Description 检查应用程序是否存活（用于K8s liveness probe）
// @Produce json
// @Success 200 {object} map[string]interface{} "存活状态响应"
// @Router /api/v1/health/liveness [get]
func (h *HealthHandler) Liveness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "alive",
		"timestamp": time.Now().UTC(),
	})
}
