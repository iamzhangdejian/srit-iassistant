package router

import (
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/gin-gonic/gin"
)

// RegisterFirstRunRoutes registers the first-run telemetry surface (v3.44).
//
// Ingest is open to any authenticated user — it is append-only, validated
// against an allow-list and carries no free text beyond 512 bytes of step
// detail. The summary is Admin-only: it exposes install-level behaviour across
// the workspace and is meant for support/QA, not for every member.
func RegisterFirstRunRoutes(r *gin.RouterGroup, h *handler.FirstRunTelemetryHandler, g *rbacGuards) {
	grp := r.Group("/first-run")
	{
		grp.POST("/events", g.Viewer(), h.Ingest)
		grp.GET("/summary", g.Admin(), h.Summary)
	}
}
