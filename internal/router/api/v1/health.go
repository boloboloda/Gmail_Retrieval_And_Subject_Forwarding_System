package v1

import (
	"github.com/gin-gonic/gin"
	"gmail-system/internal/handlers"
)

// RegisterHealthRoutes 注册健康检查相关路由
func RegisterHealthRoutes(router *gin.RouterGroup, healthHandler *handlers.HealthHandler) {
	health := router.Group("/health")
	{
		health.GET("", healthHandler.Health)
		health.GET("/readiness", healthHandler.Readiness)
		health.GET("/liveness", healthHandler.Liveness)
	}
}