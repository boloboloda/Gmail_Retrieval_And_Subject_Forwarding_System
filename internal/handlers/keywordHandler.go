package handlers

import (
	"net/http"
	"strconv"

	"gmail-system/internal/interfaces"
	"gmail-system/pkg/validator"

	"github.com/gin-gonic/gin"
)

// KeywordHandler 关键词管理处理器
type KeywordHandler struct {
	keywordService interfaces.KeywordService
}

// NewKeywordHandler 创建关键词管理处理器
func NewKeywordHandler(service interfaces.KeywordService) *KeywordHandler {
	return &KeywordHandler{
		keywordService: service,
	}
}

// GetKeywords godoc
// @Tags keywords
// @Summary 获取关键词列表
// @Description 获取所有关键词的列表
// @Produce json
// @Success 200 {object} map[string]interface{} "关键词列表响应"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/keywords [get]
func (h *KeywordHandler) GetKeywords(c *gin.Context) {
	ctx := c.Request.Context()

	keywords, err := h.keywordService.GetKeywords(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "获取关键词失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"keywords": keywords,
			"count":    len(keywords),
		},
	})
}

type CreateKeywordRequest struct {
	Keyword     string `json:"keyword"`
	Description string `json:"description"`
	Status      *int   `json:"status,omitempty"`
}

// CreateKeyword godoc
// @Tags keywords
// @Summary 创建关键词
// @Description 创建新的关键词
// @Accept json
// @Produce json
// @Param keyword body CreateKeywordRequest true "关键词创建请求"
// @Success 201 {object} map[string]interface{} "关键词创建成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 409 {object} map[string]interface{} "关键词已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/keywords [post]
func (h *KeywordHandler) CreateKeyword(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateKeywordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "JSON格式无效",
			"data":      nil,
		})
		return
	}

	// 验证输入参数
	v := validator.New()
	v.ValidateKeyword("keyword", req.Keyword)
	v.ValidateLength("description", req.Description, "description", 0, 255)

	// 设置默认状态
	status := 1 // 默认启用
	if req.Status != nil {
		status = *req.Status
		v.ValidateStatus("status", status, "status")
	}

	if v.HasErrors() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "参数验证失败",
			"data":      v.Errors(),
		})
		return
	}

	// 创建关键词
	keyword := &interfaces.Keyword{
		Keyword:     req.Keyword,
		Description: req.Description,
		Status:      status,
	}

	if err := h.keywordService.CreateKeyword(ctx, keyword); err != nil {
		// 检查是否为重复键错误
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error_msg": "关键词已存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "创建关键词失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "关键词创建成功",
			"keyword": keyword,
		},
	})
}

type UpdateKeywordRequest struct {
	Keyword     string `json:"keyword"`
	Description string `json:"description"`
	Status      *int   `json:"status,omitempty"`
}

// UpdateKeyword godoc
// @Tags keywords
// @Summary 更新关键词
// @Description 根据ID更新关键词信息
// @Accept json
// @Produce json
// @Param id path int true "关键词ID"
// @Param keyword body UpdateKeywordRequest true "关键词更新请求"
// @Success 200 {object} map[string]interface{} "关键词更新成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "关键词不存在"
// @Failure 409 {object} map[string]interface{} "关键词已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/keywords/{id} [put]
func (h *KeywordHandler) UpdateKeyword(c *gin.Context) {
	ctx := c.Request.Context()

	// 解析URL中的ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "关键词ID无效",
			"data":      nil,
		})
		return
	}

	var req UpdateKeywordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "JSON格式无效",
			"data":      nil,
		})
		return
	}

	// 验证输入参数
	v := validator.New()
	v.ValidateID("id", id, "keyword ID")
	v.ValidateKeyword("keyword", req.Keyword)
	v.ValidateLength("description", req.Description, "description", 0, 255)

	if req.Status != nil {
		v.ValidateStatus("status", *req.Status, "status")
	}

	if v.HasErrors() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "参数验证失败",
			"data":      v.Errors(),
		})
		return
	}

	// 创建关键词更新对象
	keyword := &interfaces.Keyword{
		Keyword:     req.Keyword,
		Description: req.Description,
	}

	if req.Status != nil {
		keyword.Status = *req.Status
	} else {
		keyword.Status = 1 // 默认启用
	}

	if err := h.keywordService.UpdateKeyword(ctx, id, keyword); err != nil {
		// 检查是否为未找到错误
		if isNotFoundError(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error_msg": "关键词不存在",
				"data":      nil,
			})
			return
		}

		// 检查是否为重复键错误
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error_msg": "关键词已存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "更新关键词失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "关键词更新成功",
			"keyword": keyword,
		},
	})
}

// DeleteKeyword godoc
// @Tags keywords
// @Summary 删除关键词
// @Description 根据ID删除关键词
// @Produce json
// @Param id path int true "关键词ID"
// @Success 200 {object} map[string]interface{} "关键词删除成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "关键词不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/keywords/{id} [delete]
func (h *KeywordHandler) DeleteKeyword(c *gin.Context) {
	ctx := c.Request.Context()

	// 解析URL中的ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "关键词ID无效",
			"data":      nil,
		})
		return
	}

	// 验证ID
	v := validator.New()
	v.ValidateID("id", id, "keyword ID")

	if v.HasErrors() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "参数验证失败",
			"data":      v.Errors(),
		})
		return
	}

	if err := h.keywordService.DeleteKeyword(ctx, id); err != nil {
		// 检查是否为未找到错误
		if isNotFoundError(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error_msg": "关键词不存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "删除关键词失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "关键词删除成功",
		},
	})
}
