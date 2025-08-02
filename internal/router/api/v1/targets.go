package v1

import (
	"github.com/gin-gonic/gin"
	"gmail-system/internal/handlers"
)

// RegisterTargetRoutes 注册转发目标管理相关路由
func RegisterTargetRoutes(router *gin.RouterGroup, targetHandler *handlers.TargetHandler) {
	targets := router.Group("/targets")
	{
		targets.GET("", targetHandler.GetTargets)
		targets.POST("", targetHandler.CreateTarget)
		targets.PUT("/:id", targetHandler.UpdateTarget)
		targets.DELETE("/:id", targetHandler.DeleteTarget)
	}
}