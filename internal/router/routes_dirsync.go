package router

import (
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/gin-gonic/gin"
)

// RegisterDirSyncRoutes registers the per-KB directory sync endpoints (v3.45).
//
// A binding makes the app read the user's local directory, so adding or
// scanning one is a KB-write operation (Contributor + KB write). Listing is a
// read. Deleting a binding only drops the index — imported documents stay.
func RegisterDirSyncRoutes(r *gin.RouterGroup, h *handler.DirSyncHandler, g *rbacGuards) {
	kbSync := g.apiKeyGroup(r.Group("/knowledge-bases/:id/sync-dirs"), apiKeyRetrieve(apiKeyFullAccess()))
	{
		kbSync.GET("", g.Viewer(), g.KBAccessRead("id"), h.List)
		kbSync.POST("", g.Contributor(), g.KBAccessWrite("id"), h.Create)
		kbSync.DELETE("/:dir_id", g.Contributor(), g.KBAccessWrite("id"), h.Delete)
		kbSync.POST("/:dir_id/scan", g.Contributor(), g.KBAccessWrite("id"), h.Scan)
		kbSync.GET("/:dir_id/files", g.Viewer(), g.KBAccessRead("id"), h.ListFiles)
	}
}
