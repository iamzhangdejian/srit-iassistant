package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/application/service"
	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
)

// SettingsBundleHandler 暴露配置包的导出/导入。
//
// 两个端点都是 Admin+：导出若带密钥就是「把可用的模型凭据交出去」，
// 导入会改本机模型与运维设置——两件事都不该让 Viewer 做。
type SettingsBundleHandler struct {
	svc *service.SettingsBundleService
}

// NewSettingsBundleHandler 构造处理器。
func NewSettingsBundleHandler(svc *service.SettingsBundleService) *SettingsBundleHandler {
	return &SettingsBundleHandler{svc: svc}
}

// ExportBundleRequest 是导出参数。
type ExportBundleRequest struct {
	// IncludeSecrets 为 true 时，API Key 等凭证会写进 secrets 段（加密）。
	IncludeSecrets bool `json:"include_secrets"`
	// Password 仅用于加密，不落盘、不回显；含密钥时必填且至少 8 位。
	Password string `json:"password"`
}

// ExportBundle godoc
// @Summary      导出配置包
// @Description  把本机模型配置（可选含加密凭证）与白名单运维设置打包为 JSON。
// @Tags         系统设置
// @Accept       json
// @Produce      json
// @Param        body body ExportBundleRequest true "导出参数"
// @Success      200 {object} types.ConfigBundle
// @Router       /settings-bundle/export [post]
func (h *SettingsBundleHandler) ExportBundle(c *gin.Context) {
	ctx := c.Request.Context()

	var req ExportBundleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 允许空 body：默认「不含密钥」，是最安全的默认。
		req = ExportBundleRequest{}
	}

	bundle, err := h.svc.Export(ctx, req.IncludeSecrets, req.Password)
	if err != nil {
		logger.Warnf(ctx, "[SettingsBundle] 导出失败: %v", err)
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": bundle})
}

// ImportBundle godoc
// @Summary      导入配置包
// @Description  dry_run=true 时只返回将发生的变化，不写库。
// @Tags         系统设置
// @Accept       json
// @Produce      json
// @Param        body body types.ConfigBundleImportRequest true "配置包"
// @Success      200 {object} types.ConfigBundleImportReport
// @Router       /settings-bundle/import [post]
func (h *SettingsBundleHandler) ImportBundle(c *gin.Context) {
	ctx := c.Request.Context()

	var req types.ConfigBundleImportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errors.NewBadRequestError("配置包请求格式不正确: " + err.Error()))
		return
	}

	report, err := h.svc.Import(ctx, req.Bundle, req.Password, req.DryRun)
	if err != nil {
		logger.Warnf(ctx, "[SettingsBundle] 导入失败: %v", err)
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": report})
}