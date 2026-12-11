package router

import (
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/gin-gonic/gin"
)

// RegisterKnowledgeEvalRoutes registers the per-KB retrieval-quality
// evaluation endpoints (v3.44).
//
// Reads follow the KB read boundary; writes (the golden set and starting a
// run) are content-scale operations on the KB's model budget, so they take
// the same Contributor + KB-write gate as batch reparse. A run drives one
// hybrid search per question against the KB's embedding model.
func RegisterKnowledgeEvalRoutes(r *gin.RouterGroup, h *handler.KnowledgeEvalHandler, g *rbacGuards) {
	kbEval := g.apiKeyGroup(r.Group("/knowledge-bases/:id/eval"), apiKeyRetrieve(apiKeyFullAccess()))
	kbEvalRead := kbEval.With(apiKeyRetrieve(apiKeyFullAccess()))
	{
		kbEvalRead.GET("/questions", g.Viewer(), g.KBAccessRead("id"), h.ListQuestions)
		kbEvalRead.GET("/runs", g.Viewer(), g.KBAccessRead("id"), h.ListRuns)
		kbEvalRead.GET("/runs/:run_id", g.Viewer(), g.KBAccessRead("id"), h.GetRun)
		kbEvalRead.GET("/runs/:run_id/export", g.Viewer(), g.KBAccessRead("id"), h.ExportRun)

		kbEval.PUT("/questions", g.Contributor(), g.KBAccessWrite("id"), h.ReplaceQuestions)
		kbEval.POST("/runs", g.Contributor(), g.KBAccessWrite("id"), h.StartRun)
	}
}
