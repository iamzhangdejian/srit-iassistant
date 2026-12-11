package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 知识库检索质量评测（v3.44）。
//
// 这一版只衡量**检索**，不调用生成模型：客户现场「答不出来」的第一病因是
// 召回没命中，而生成型评测每题一次模型调用，20 题就是 20 次付费调用、几十秒
// 起步，还引入模型本身的不确定性。先把 hit@k / MRR 钉死，报告才可复现；
// 「引用准确率」留到在同一套表上挂生成模式时再做。

// knowledgeEvalRetriever is the only slice of the retrieval service an eval run
// needs. Narrow on purpose: the handler test drives it with a hand-written fake
// instead of standing up the whole KnowledgeBaseService.
type knowledgeEvalRetriever interface {
	HybridSearch(ctx context.Context, id string, params types.SearchParams) ([]*types.SearchResult, error)
}

// KnowledgeEvalHandler serves the per-KB evaluation set.
type KnowledgeEvalHandler struct {
	db        *gorm.DB
	retriever knowledgeEvalRetriever
}

// NewKnowledgeEvalHandler wires the production retriever.
func NewKnowledgeEvalHandler(db *gorm.DB, kb interfaces.KnowledgeBaseService) *KnowledgeEvalHandler {
	return &KnowledgeEvalHandler{db: db, retriever: kb}
}

// newKnowledgeEvalHandlerWithRetriever is the test seam: keeps the package's
// fake retrieval service in play without faking the whole KB service.
func newKnowledgeEvalHandlerWithRetriever(db *gorm.DB, r knowledgeEvalRetriever) *KnowledgeEvalHandler {
	return &KnowledgeEvalHandler{db: db, retriever: r}
}

const (
	// knowledgeEvalMaxQuestions caps one KB's golden set. 20 is the "POC 报告"
	// size; the cap leaves room for customer-grown sets without letting an
	// accidental paste of 10k rows turn a run into an hour-long job.
	knowledgeEvalMaxQuestions = 200
	// knowledgeEvalDefaultTopK mirrors the UI default.
	knowledgeEvalDefaultTopK = 5
	knowledgeEvalMaxTopK     = 20
	// knowledgeEvalGoldSnippet is how much chunk text the containment match
	// looks at: a gold string must appear in the chunk, not in the whole doc.
	knowledgeEvalGoldSnippet = 1 << 20
)

// evalQuestionPayload is the import shape. Rows are replaced wholesale so the
// UI can edit a pasted list and press save.
type evalQuestionPayload struct {
	Question         string   `json:"question"`
	GoldAnswer       string   `json:"gold_answer"`
	GoldChunkIDs     []string `json:"gold_chunk_ids"`
	GoldKnowledgeIDs []string `json:"gold_knowledge_ids"`
	Note             string   `json:"note"`
}

type evalStartRunRequest struct {
	TopK int `json:"top_k"`
}

// ListQuestions returns the KB's golden set, oldest first.
func (h *KnowledgeEvalHandler) ListQuestions(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	var rows []*types.KnowledgeEvalQuestion
	if err := h.db.WithContext(c.Request.Context()).
		Where("tenant_id = ? AND kb_id = ?", tenantID, kbID).
		Order("created_at ASC").Find(&rows).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to list eval questions").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rows})
}

// ReplaceQuestions swaps the whole set in one transaction.
func (h *KnowledgeEvalHandler) ReplaceQuestions(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	var body struct {
		Questions []evalQuestionPayload `json:"questions"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.Error(errors.NewBadRequestError("invalid body: expected {questions: [...]}").WithDetails(err.Error()))
		return
	}
	if len(body.Questions) > knowledgeEvalMaxQuestions {
		c.Error(errors.NewBadRequestError(fmt.Sprintf("too many questions: %d > %d", len(body.Questions), knowledgeEvalMaxQuestions)))
		return
	}
	now := time.Now()
	rows := make([]*types.KnowledgeEvalQuestion, 0, len(body.Questions))
	seen := make(map[string]bool, len(body.Questions))
	for _, q := range body.Questions {
		question := strings.TrimSpace(q.Question)
		if question == "" {
			c.Error(errors.NewBadRequestError("question must not be empty"))
			return
		}
		if seen[question] {
			// Duplicates in a golden set silently double the weight of one
			// question in the hit rate; rejecting is cheaper than explaining.
			c.Error(errors.NewBadRequestError("duplicate question: " + question))
			return
		}
		seen[question] = true
		chunkIDs, _ := json.Marshal(trimEmpty(q.GoldChunkIDs))
		knowledgeIDs, _ := json.Marshal(trimEmpty(q.GoldKnowledgeIDs))
		rows = append(rows, &types.KnowledgeEvalQuestion{
			ID:               uuid.New().String(),
			TenantID:         tenantID,
			KBID:             kbID,
			Question:         question,
			GoldAnswer:       strings.TrimSpace(q.GoldAnswer),
			GoldChunkIDs:     string(chunkIDs),
			GoldKnowledgeIDs: string(knowledgeIDs),
			Note:             strings.TrimSpace(q.Note),
			CreatedAt:        now,
		})
	}
	err := h.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND kb_id = ?", tenantID, kbID).
			Delete(&types.KnowledgeEvalQuestion{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
	if err != nil {
		c.Error(errors.NewInternalServerError("Failed to save eval questions").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rows})
}

// StartRun begins an async evaluation and returns the run record immediately.
func (h *KnowledgeEvalHandler) StartRun(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	topK := knowledgeEvalDefaultTopK
	if c.Request.ContentLength > 0 {
		var req evalStartRunRequest
		if err := c.ShouldBindJSON(&req); err == nil && req.TopK > 0 {
			topK = req.TopK
		}
	}
	if topK > knowledgeEvalMaxTopK {
		topK = knowledgeEvalMaxTopK
	}

	var questions []*types.KnowledgeEvalQuestion
	if err := h.db.WithContext(c.Request.Context()).
		Where("tenant_id = ? AND kb_id = ?", tenantID, kbID).
		Order("created_at ASC").Find(&questions).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to load eval questions").WithDetails(err.Error()))
		return
	}
	if len(questions) == 0 {
		c.Error(errors.NewBadRequestError("no eval questions: import at least one before running"))
		return
	}
	// One run at a time per KB: two concurrent runs double the embedding load
	// and the progress UI can only follow one.
	var running int64
	if err := h.db.WithContext(c.Request.Context()).Model(&types.KnowledgeEvalRun{}).
		Where("tenant_id = ? AND kb_id = ? AND status = ?", tenantID, kbID, "running").
		Count(&running).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to check running eval").WithDetails(err.Error()))
		return
	}
	if running > 0 {
		c.Error(errors.NewBadRequestError("an evaluation is already running for this knowledge base"))
		return
	}

	run := &types.KnowledgeEvalRun{
		ID:        uuid.New().String(),
		TenantID:  tenantID,
		KBID:      kbID,
		Status:    "running",
		TopK:      topK,
		Total:     len(questions),
		StartedAt: time.Now(),
	}
	if err := h.db.WithContext(c.Request.Context()).Create(run).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to start eval run").WithDetails(err.Error()))
		return
	}

	// The run outlives the request: detach from its context but carry the
	// tenant so retrieval stays scoped (HybridSearch resolves models per
	// tenant). UserID travels too, for audit-friendly logs inside the search.
	runCtx := context.WithValue(context.Background(), types.TenantIDContextKey, tenantID)
	if userID, ok := c.Get(types.UserIDContextKey.String()); ok {
		runCtx = context.WithValue(runCtx, types.UserIDContextKey, userID)
	}
	go h.executeRun(runCtx, run, questions)

	c.JSON(http.StatusOK, gin.H{"success": true, "data": run})
}

// executeRun evaluates every question and rolls the run's counters up.
func (h *KnowledgeEvalHandler) executeRun(ctx context.Context, run *types.KnowledgeEvalRun, questions []*types.KnowledgeEvalQuestion) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf(ctx, "[KnowledgeEval] run %s panicked: %v", run.ID, r)
			h.finishRun(run, "failed", fmt.Sprintf("panic: %v", r))
		}
	}()

	items := make([]*types.KnowledgeEvalItem, 0, len(questions))
	hits := 0
	mrrSum := 0.0
	for _, q := range questions {
		item := h.evaluateQuestion(ctx, run, q)
		if item.Hit == 1 {
			hits++
			mrrSum += 1.0 / float64(item.Rank)
		}
		items = append(items, item)
	}
	// Batch-insert in chunks: SQLite has a variable cap per statement.
	const chunkSize = 100
	for start := 0; start < len(items); start += chunkSize {
		end := start + chunkSize
		if end > len(items) {
			end = len(items)
		}
		if err := h.db.WithContext(ctx).Create(items[start:end]).Error; err != nil {
			logger.Errorf(ctx, "[KnowledgeEval] failed to persist items for run %s: %v", run.ID, err)
			h.finishRun(run, "failed", "failed to persist items: "+err.Error())
			return
		}
	}

	finished := time.Now()
	mrr := 0.0
	if len(items) > 0 {
		mrr = mrrSum / float64(len(items))
	}
	if err := h.db.WithContext(ctx).Model(&types.KnowledgeEvalRun{}).Where("id = ?", run.ID).
		Updates(map[string]interface{}{
			"status":      "done",
			"hits":        hits,
			"total":       len(items),
			"mrr":         mrr,
			"finished_at": finished,
		}).Error; err != nil {
		logger.Errorf(ctx, "[KnowledgeEval] failed to finish run %s: %v", run.ID, err)
	}
}

// finishRun marks a failed run with its reason.
func (h *KnowledgeEvalHandler) finishRun(run *types.KnowledgeEvalRun, status, reason string) {
	finished := time.Now()
	_ = h.db.Model(&types.KnowledgeEvalRun{}).Where("id = ?", run.ID).Updates(map[string]interface{}{
		"status": status, "error": reason, "finished_at": finished,
	}).Error
}

// evaluateQuestion runs one retrieval and decides hit/rank.
func (h *KnowledgeEvalHandler) evaluateQuestion(ctx context.Context, run *types.KnowledgeEvalRun, q *types.KnowledgeEvalQuestion) *types.KnowledgeEvalItem {
	item := &types.KnowledgeEvalItem{
		ID:         uuid.New().String(),
		RunID:      run.ID,
		QuestionID: q.ID,
		Question:   q.Question,
		TopTitles:  "[]",
	}
	results, err := h.retriever.HybridSearch(ctx, run.KBID, types.SearchParams{
		QueryText:  q.Question,
		MatchCount: run.TopK,
	})
	if err != nil {
		item.Error = err.Error()
		return item
	}
	titles := make([]string, 0, len(results))
	for i, r := range results {
		if i >= run.TopK {
			break
		}
		titles = append(titles, r.KnowledgeTitle)
		if item.Hit == 1 {
			continue
		}
		if chunkMatchesQuestion(r, q) {
			item.Hit = 1
			item.Rank = i + 1
			item.MatchedChunkID = r.ID
			item.MatchedTitle = r.KnowledgeTitle
		}
	}
	if encoded, err := json.Marshal(titles); err == nil {
		item.TopTitles = string(encoded)
	}
	return item
}

// chunkMatchesQuestion applies the three gold rules in order.
func chunkMatchesQuestion(r *types.SearchResult, q *types.KnowledgeEvalQuestion) bool {
	if r == nil {
		return false
	}
	if ids := decodeIDList(q.GoldChunkIDs); len(ids) > 0 && containsString(ids, r.ID) {
		return true
	}
	if ids := decodeIDList(q.GoldKnowledgeIDs); len(ids) > 0 && containsString(ids, r.KnowledgeID) {
		return true
	}
	gold := strings.TrimSpace(q.GoldAnswer)
	if gold == "" {
		return false
	}
	content := r.Content
	if len(content) > knowledgeEvalGoldSnippet {
		content = content[:knowledgeEvalGoldSnippet]
	}
	normGold := normalizeForMatch(gold)
	if normGold == "" {
		return false
	}
	return strings.Contains(normalizeForMatch(content), normGold)
}

// normalizeForMatch lowercases and collapses whitespace so a gold string
// written with different spacing still matches the chunk text.
func normalizeForMatch(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func decodeIDList(raw string) []string {
	if raw == "" {
		return nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil
	}
	return trimEmpty(ids)
}

func trimEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// ListRuns returns the newest runs first (summary only, no items).
func (h *KnowledgeEvalHandler) ListRuns(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	var runs []*types.KnowledgeEvalRun
	if err := h.db.WithContext(c.Request.Context()).
		Where("tenant_id = ? AND kb_id = ?", tenantID, kbID).
		Order("started_at DESC").Limit(limit).Find(&runs).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to list eval runs").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": runs})
}

// GetRun returns one run with its items, ordered by rank (misses last).
func (h *KnowledgeEvalHandler) GetRun(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	runID := c.Param("run_id")
	var run types.KnowledgeEvalRun
	if err := h.db.WithContext(c.Request.Context()).
		Where("id = ? AND tenant_id = ? AND kb_id = ?", runID, tenantID, kbID).
		First(&run).Error; err != nil {
		c.Error(errors.NewNotFoundError("eval run not found"))
		return
	}
	var items []*types.KnowledgeEvalItem
	if err := h.db.WithContext(c.Request.Context()).
		Where("run_id = ?", runID).
		Order("hit ASC, rank ASC").Find(&items).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to load eval items").WithDetails(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"run": run, "items": items}})
}

// ExportRun streams the run as CSV (UTF-8 with BOM so Excel opens Chinese).
func (h *KnowledgeEvalHandler) ExportRun(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	kbID := c.Param("id")
	runID := c.Param("run_id")
	var run types.KnowledgeEvalRun
	if err := h.db.WithContext(c.Request.Context()).
		Where("id = ? AND tenant_id = ? AND kb_id = ?", runID, tenantID, kbID).
		First(&run).Error; err != nil {
		c.Error(errors.NewNotFoundError("eval run not found"))
		return
	}
	var items []*types.KnowledgeEvalItem
	if err := h.db.WithContext(c.Request.Context()).
		Where("run_id = ?", runID).Order("hit ASC, rank ASC").Find(&items).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to load eval items").WithDetails(err.Error()))
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="eval-%s.csv"`, runID[:8]))
	_, _ = c.Writer.Write([]byte("\xEF\xBB\xBF"))
	w := csv.NewWriter(c.Writer)
	defer w.Flush()
	_ = w.Write([]string{"knowledge_base", run.KBID})
	_ = w.Write([]string{"hit_rate", fmt.Sprintf("%.1f%%", hitRatePercent(run.Hits, run.Total))})
	_ = w.Write([]string{"mrr", fmt.Sprintf("%.3f", run.MRR)})
	_ = w.Write([]string{"top_k", strconv.Itoa(run.TopK)})
	_ = w.Write([]string{"started_at", run.StartedAt.Format(time.RFC3339)})
	_ = w.Write([]string{})
	_ = w.Write([]string{"question", "hit", "rank", "matched_title", "top_titles", "error"})
	for _, it := range items {
		hit := "miss"
		if it.Hit == 1 {
			hit = "hit"
		}
		_ = w.Write([]string{it.Question, hit, strconv.Itoa(it.Rank), it.MatchedTitle, it.TopTitles, it.Error})
	}
}

func hitRatePercent(hits, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(hits) * 100 / float64(total)
}