package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/application/service"
	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
)

// ExpertPackHandler 暴露「岗位专家包」列表与管理接口（v3.60）。
//
// 只读列表对所有登录用户开放：OEM 交付把智能体管理整组裁掉了
// （FeatCutAgents=true），但「选一个岗位专家来干活」是产品能力而不是管理能力。
// 增删改走 /expert-packs/admin/*，由路由层加 Admin 守卫；这里不再实现权限判断。
type ExpertPackHandler struct {
	packs *service.ExpertPackService
}

// NewExpertPackHandler 构造处理器。
func NewExpertPackHandler(packs *service.ExpertPackService) *ExpertPackHandler {
	return &ExpertPackHandler{packs: packs}
}

// ListExpertPacks godoc
// @Summary      岗位专家包列表
// @Description  返回当前语言下的岗位专家包（id/名称/说明/图标），YAML 内置包与界面新建包合并。
// @Tags         对话
// @Produce      json
// @Success      200 {object} types.ListExpertPacksResponse
// @Router       /expert-packs [get]
func (h *ExpertPackHandler) ListExpertPacks(c *gin.Context) {
	ctx := c.Request.Context()

	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok {
		tenantID = 0
	}

	var packs []*types.ExpertPack
	if h.packs != nil {
		packs = h.packs.List(ctx, tenantID)
	} else {
		packs = types.ListExpertPacks(ctx, tenantID)
	}
	c.JSON(http.StatusOK, gin.H{
		"success":                true,
		"data":                   packs,
		"expert_packs_available": len(packs) > 0,
	})
}

// ListExpertPacksAdmin godoc
// @Summary      岗位专家包管理列表
// @Description  管理员视图：包含停用项与完整提示词/检索参数，标注内置/新建/已覆盖。
// @Tags         设置
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /expert-packs/admin [get]
func (h *ExpertPackHandler) ListExpertPacksAdmin(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	items, err := h.packs.ListAdmin(c.Request.Context(), tenantID)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// GetExpertPackAdmin godoc
// @Summary      岗位专家包详情
// @Tags         设置
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /expert-packs/admin/{id} [get]
func (h *ExpertPackHandler) GetExpertPackAdmin(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	item, err := h.packs.Get(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// CreateExpertPack godoc
// @Summary      新建岗位专家包
// @Tags         设置
// @Accept       json
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /expert-packs/admin [post]
func (h *ExpertPackHandler) CreateExpertPack(c *gin.Context) {
	var in service.ExpertPackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.Error(apperrors.NewBadRequestError("invalid payload: " + err.Error()))
		return
	}
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	item, err := h.packs.Save(c.Request.Context(), tenantID, "", &in)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// UpdateExpertPack godoc
// @Summary      更新岗位专家包（内置包写入覆盖行）
// @Tags         设置
// @Accept       json
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /expert-packs/admin/{id} [put]
func (h *ExpertPackHandler) UpdateExpertPack(c *gin.Context) {
	var in service.ExpertPackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.Error(apperrors.NewBadRequestError("invalid payload: " + err.Error()))
		return
	}
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	item, err := h.packs.Save(c.Request.Context(), tenantID, c.Param("id"), &in)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// DeleteExpertPack godoc
// @Summary      删除/恢复岗位专家包
// @Description  内置包删除覆盖后回到 YAML 默认；新建包删除后彻底消失。
// @Tags         设置
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /expert-packs/admin/{id} [delete]
func (h *ExpertPackHandler) DeleteExpertPack(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	if err := h.packs.Delete(c.Request.Context(), tenantID, c.Param("id")); err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}
