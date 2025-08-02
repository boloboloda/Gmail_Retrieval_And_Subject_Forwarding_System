package v1

import (
	"context"

	"gmail-system/internal/handlers"
	"gmail-system/internal/repository"
	"gmail-system/internal/services"

	"github.com/gin-gonic/gin"
)

// RegisterV1Routes 注册V1版本的所有路由
func RegisterV1Routes(router *gin.RouterGroup) {
	ctx := context.Background()

	// 初始化仓储层
	keywordRepo := repository.NewKeywordRepository(ctx)
	targetRepo := repository.NewTargetRepository(ctx)

	// 初始化服务层

	keywordService := services.NewKeywordService(keywordRepo)
	targetService := services.NewTargetService(targetRepo)

	// 初始化处理器
	healthHandler := handlers.NewHealthHandler(keywordService)
	keywordHandler := handlers.NewKeywordHandler(keywordService)
	targetHandler := handlers.NewTargetHandler(targetService)

	// 注册路由
	RegisterHealthRoutes(router, healthHandler)
	RegisterKeywordRoutes(router, keywordHandler)
	RegisterTargetRoutes(router, targetHandler)
}
