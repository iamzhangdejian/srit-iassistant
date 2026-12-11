package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/types"
)

// ExpertPackHandler 暴露「岗位专家包」列表。
//
// 为什么单独一个端点、而不是复用 /api/v1/agents：OEM 交付把智能体管理整组裁掉了
// （FeatCutAgents=true），但「选一个岗位专家来干活」是产品能力而不是管理能力。
// 这里只读、只读内置包，不提供任何增删改，因此不受裁剪开关影响。
type ExpertPackHandler struct{}

// NewExpertPackHandler 构造处理器。
func NewExpertPackHandler() *ExpertPackHandler {
	return &ExpertPackHandler{}
}

// ListExpertPacks godoc
// @Summary      岗位专家包列表
// @Description  返回当前语言下的内置岗位专家包（id/名称/说明/图标），用于对话页选择。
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

	packs := types.ListExpertPacks(ctx, tenantID)
	c.JSON(http.StatusOK, gin.H{
		"success":              true,
		"data":                 packs,
		"expert_packs_available": len(packs) > 0,
	})
}