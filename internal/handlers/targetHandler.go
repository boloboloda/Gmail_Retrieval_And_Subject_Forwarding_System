package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"gmail-system/internal/interfaces"
	"gmail-system/pkg/validator"

	"github.com/gin-gonic/gin"
)

// TargetHandler 转发目标管理处理器
type TargetHandler struct {
	targetService interfaces.TargetService
}

// NewTargetHandler 创建转发目标管理处理器
func NewTargetHandler(service interfaces.TargetService) *TargetHandler {
	return &TargetHandler{
		targetService: service,
	}
}

// GetTargets godoc
// @Tags targets
// @Summary 获取转发目标列表
// @Description 获取所有转发目标的列表
// @Produce json
// @Success 200 {object} map[string]interface{} "转发目标列表响应"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/targets [get]
func (h *TargetHandler) GetTargets(c *gin.Context) {
	ctx := c.Request.Context()

	targets, err := h.targetService.GetTargets(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "获取转发目标失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"targets": targets,
			"count":   len(targets),
		},
	})
}

type CreateTargetRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status *int   `json:"status,omitempty"`
}

// CreateTarget godoc
// @Tags targets
// @Summary 创建转发目标
// @Description 创建新的转发目标
// @Accept json
// @Produce json
// @Param target body CreateTargetRequest true "转发目标创建请求"
// @Success 201 {object} map[string]interface{} "转发目标创建成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 409 {object} map[string]interface{} "转发目标已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/targets [post]
func (h *TargetHandler) CreateTarget(c *gin.Context) {
	ctx := c.Request.Context()

	var req CreateTargetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "JSON格式无效",
			"data":      nil,
		})
		return
	}

	// 验证输入参数
	v := validator.New()
	v.ValidateTargetName("name", req.Name)
	v.ValidateRequired("email", req.Email, "email")
	v.ValidateEmail("email", req.Email, "email")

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

	// 创建转发目标
	target := &interfaces.ForwardTarget{
		Name:   strings.TrimSpace(req.Name),
		Email:  strings.TrimSpace(req.Email),
		Status: status,
	}

	if err := h.targetService.CreateTarget(ctx, target); err != nil {
		// 检查是否为重复键错误
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error_msg": "转发目标名称已存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "创建转发目标失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "转发目标创建成功",
			"target":  target,
		},
	})
}

type UpdateTargetRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status *int   `json:"status,omitempty"`
}

// UpdateTarget godoc
// @Tags targets
// @Summary 更新转发目标
// @Description 根据ID更新转发目标信息
// @Accept json
// @Produce json
// @Param id path int true "转发目标ID"
// @Param target body UpdateTargetRequest true "转发目标更新请求"
// @Success 200 {object} map[string]interface{} "转发目标更新成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "转发目标不存在"
// @Failure 409 {object} map[string]interface{} "转发目标已存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/targets/{id} [put]
func (h *TargetHandler) UpdateTarget(c *gin.Context) {
	ctx := c.Request.Context()

	// 解析URL中的ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "转发目标ID无效",
			"data":      nil,
		})
		return
	}

	var req UpdateTargetRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "JSON格式无效",
			"data":      nil,
		})
		return
	}

	// 验证输入参数
	v := validator.New()
	v.ValidateID("id", id, "target ID")
	v.ValidateTargetName("name", req.Name)
	v.ValidateRequired("email", req.Email, "email")
	v.ValidateEmail("email", req.Email, "email")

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

	// 创建转发目标更新对象
	target := &interfaces.ForwardTarget{
		Name:  strings.TrimSpace(req.Name),
		Email: strings.TrimSpace(req.Email),
	}

	if req.Status != nil {
		target.Status = *req.Status
	} else {
		target.Status = 1 // 默认启用
	}

	if err := h.targetService.UpdateTarget(ctx, id, target); err != nil {
		// 检查是否为未找到错误
		if isNotFoundError(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error_msg": "转发目标不存在",
				"data":      nil,
			})
			return
		}

		// 检查是否为重复键错误
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error_msg": "转发目标名称已存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "更新转发目标失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "转发目标更新成功",
			"target":  target,
		},
	})
}

// DeleteTarget godoc
// @Tags targets
// @Summary 删除转发目标
// @Description 根据ID删除转发目标
// @Produce json
// @Param id path int true "转发目标ID"
// @Success 200 {object} map[string]interface{} "转发目标删除成功响应"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Failure 404 {object} map[string]interface{} "转发目标不存在"
// @Failure 500 {object} map[string]interface{} "服务器内部错误"
// @Router /api/v1/targets/{id} [delete]
func (h *TargetHandler) DeleteTarget(c *gin.Context) {
	ctx := c.Request.Context()

	// 解析URL中的ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "转发目标ID无效",
			"data":      nil,
		})
		return
	}

	// 验证ID
	v := validator.New()
	v.ValidateID("id", id, "target ID")

	if v.HasErrors() {
		c.JSON(http.StatusBadRequest, gin.H{
			"error_msg": "参数验证失败",
			"data":      v.Errors(),
		})
		return
	}

	if err := h.targetService.DeleteTarget(ctx, id); err != nil {
		// 检查是否为未找到错误
		if isNotFoundError(err) {
			c.JSON(http.StatusNotFound, gin.H{
				"error_msg": "转发目标不存在",
				"data":      nil,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error_msg": "删除转发目标失败",
			"data":      nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"error_msg": "",
		"data": gin.H{
			"message": "转发目标删除成功",
		},
	})
}
