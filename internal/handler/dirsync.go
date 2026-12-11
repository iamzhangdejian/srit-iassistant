package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// 目录增量同步（v3.45，P1「知识进不来、更新不了」）。
//
// 这一层只做参数搬运与权限边界；真正的判定（改名/内容变化/删除可撤销）
// 全在 service 里，便于用临时目录做纯逻辑测试。

// DirSyncHandler exposes the per-KB directory sync endpoints.
type DirSyncHandler struct {
	svc DirSyncService
}

// DirSyncService 是处理器依赖的目录同步服务（容器里由 service.DirSyncService 实现）。
type DirSyncService interface {
	Create(ctx context.Context, tenantID uint64, kbID, path string) (*types.KBSyncDir, error)
	List(ctx context.Context, tenantID uint64, kbID string) ([]*types.KBSyncDir, error)
	Delete(ctx context.Context, tenantID uint64, id string) error
	Scan(ctx context.Context, tenantID uint64, id string) error
	ListFiles(ctx context.Context, dirID string, limit int) ([]*types.KBSyncFile, error)
}

func NewDirSyncHandler(svc DirSyncService) *DirSyncHandler {
	return &DirSyncHandler{svc: svc}
}

func (h *DirSyncHandler) List(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := strings.TrimSpace(c.Param("id"))
	dirs, err := h.svc.List(c.Request.Context(), tenantID, kbID)
	if err != nil {
		c.Error(errors.NewInternalServerError("list sync dirs failed").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": dirs})
}

type dirSyncCreateRequest struct {
	Path string `json:"path"`
}

func (h *DirSyncHandler) Create(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := strings.TrimSpace(c.Param("id"))
	var body dirSyncCreateRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.Error(errors.NewBadRequestError("invalid body: expected {path: \"...\"}").WithDetails(err.Error()))
		return
	}
	path := strings.TrimSpace(body.Path)
	if path == "" {
		c.Error(errors.NewBadRequestError("path must not be empty"))
		return
	}
	dir, err := h.svc.Create(c.Request.Context(), tenantID, kbID, path)
	if err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": dir, "message": "目录已绑定，正在扫描"})
}

func (h *DirSyncHandler) Delete(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	dirID := strings.TrimSpace(c.Param("dir_id"))
	if err := h.svc.Delete(c.Request.Context(), tenantID, dirID); err != nil {
		c.Error(errors.NewBadRequestError("解除绑定失败").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "已解除绑定，已入库的文档保留"})
}

func (h *DirSyncHandler) Scan(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	dirID := strings.TrimSpace(c.Param("dir_id"))
	if err := h.svc.Scan(c.Request.Context(), tenantID, dirID); err != nil {
		c.Error(errors.NewBadRequestError("扫描失败").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "扫描完成"})
}

func (h *DirSyncHandler) ListFiles(c *gin.Context) {
	dirID := strings.TrimSpace(c.Param("dir_id"))
	files, err := h.svc.ListFiles(c.Request.Context(), dirID, 200)
	if err != nil {
		c.Error(errors.NewInternalServerError("list sync files failed").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": files})
}