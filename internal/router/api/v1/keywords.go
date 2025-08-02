package v1

import (
	"github.com/gin-gonic/gin"
	"gmail-system/internal/handlers"
)

// RegisterKeywordRoutes 注册关键词管理相关路由
func RegisterKeywordRoutes(router *gin.RouterGroup, keywordHandler *handlers.KeywordHandler) {
	keywords := router.Group("/keywords")
	{
		keywords.GET("", keywordHandler.GetKeywords)
		keywords.POST("", keywordHandler.CreateKeyword)
		keywords.PUT("/:id", keywordHandler.UpdateKeyword)
		keywords.DELETE("/:id", keywordHandler.DeleteKeyword)
	}
}