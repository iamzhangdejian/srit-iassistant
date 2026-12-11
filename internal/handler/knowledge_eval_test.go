package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// fakeEvalRetriever answers HybridSearch with a fixed hit list per query.
type fakeEvalRetriever struct {
	byQuery map[string][]*types.SearchResult
	err     error
	calls   []string
}

func (f *fakeEvalRetriever) HybridSearch(_ context.Context, _ string, params types.SearchParams) ([]*types.SearchResult, error) {
	f.calls = append(f.calls, params.QueryText)
	if f.err != nil {
		return nil, f.err
	}
	return f.byQuery[params.QueryText], nil
}

func newEvalTestEnv(t *testing.T, r knowledgeEvalRetriever) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:eval-test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	for _, model := range []interface{}{
		&types.KnowledgeEvalQuestion{}, &types.KnowledgeEvalRun{}, &types.KnowledgeEvalItem{},
	} {
		if err := db.AutoMigrate(model); err != nil {
			t.Fatalf("automigrate: %v", err)
		}
	}
	// Fresh tables per test even though the DSN keeps one shared memory DB.
	db.Exec("DELETE FROM knowledge_eval_questions")
	db.Exec("DELETE FROM knowledge_eval_runs")
	db.Exec("DELETE FROM knowledge_eval_items")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.Use(func(c *gin.Context) {
		c.Set(types.TenantIDContextKey.String(), uint64(1))
	})
	h := newKnowledgeEvalHandlerWithRetriever(db, r)
	grp := router.Group("/api/v1/knowledge-bases/:id/eval")
	grp.GET("/questions", h.ListQuestions)
	grp.PUT("/questions", h.ReplaceQuestions)
	grp.POST("/runs", h.StartRun)
	grp.GET("/runs", h.ListRuns)
	grp.GET("/runs/:run_id", h.GetRun)
	grp.GET("/runs/:run_id/export", h.ExportRun)
	return router, db
}

func doEvalJSON(t *testing.T, router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

const evalKB = "kb-1"

func TestEvalReplaceQuestions_RejectsDuplicate(t *testing.T) {
	router, _ := newEvalTestEnv(t, &fakeEvalRetriever{})
	body := `{"questions":[{"question":"授权过期还能用吗","gold_answer":"不能"},{"question":"授权过期还能用吗"}]}`
	w := doEvalJSON(t, router, http.MethodPut, "/api/v1/knowledge-bases/"+evalKB+"/eval/questions", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for duplicate question, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestEvalRun_ScoresHitRankAndMRR(t *testing.T) {
	retriever := &fakeEvalRetriever{byQuery: map[string][]*types.SearchResult{
		// Gold chunk sits at rank 2 → hit, MRR 0.5.
		"授权过期还能用吗": {
			{ID: "c-wrong", KnowledgeID: "doc-x", KnowledgeTitle: "无关文档", Content: "与问题无关的段落"},
			{ID: "c-gold", KnowledgeID: "doc-1", KnowledgeTitle: "授权说明", Content: "授权到期后，应用进入只读模式，不能再新建内容。"},
		},
		// Nothing matches → miss.
		"如何备份数据": {
			{ID: "c-noise", KnowledgeID: "doc-2", KnowledgeTitle: "备份指南", Content: "备份目录位于用户数据目录。"},
		},
	}}
	router, db := newEvalTestEnv(t, retriever)

	body := `{"questions":[
		{"question":"授权过期还能用吗","gold_answer":"只读模式","gold_knowledge_ids":["doc-1"]},
		{"question":"如何备份数据","gold_answer":"全量导出"}
	]}`
	if w := doEvalJSON(t, router, http.MethodPut, "/api/v1/knowledge-bases/"+evalKB+"/eval/questions", body); w.Code != http.StatusOK {
		t.Fatalf("import questions: %d body=%s", w.Code, w.Body.String())
	}

	w := doEvalJSON(t, router, http.MethodPost, "/api/v1/knowledge-bases/"+evalKB+"/eval/runs", `{"top_k":5}`)
	if w.Code != http.StatusOK {
		t.Fatalf("start run: %d body=%s", w.Code, w.Body.String())
	}
	var startResp struct {
		Data types.KnowledgeEvalRun `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &startResp); err != nil {
		t.Fatalf("decode run: %v", err)
	}
	runID := startResp.Data.ID

	// The run is async; poll for terminal state.
	var run types.KnowledgeEvalRun
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := db.Where("id = ?", runID).First(&run).Error; err != nil {
			t.Fatalf("load run: %v", err)
		}
		if run.Status != "running" || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if run.Status != "done" {
		t.Fatalf("expected done, got status=%q error=%q", run.Status, run.Error)
	}
	if run.Total != 2 || run.Hits != 1 {
		t.Fatalf("expected 1/2 hits, got %d/%d", run.Hits, run.Total)
	}
	// MRR averages over ALL questions, misses included: one hit at rank 2
	// out of two questions is 0.5/2 = 0.25.
	if run.MRR < 0.249 || run.MRR > 0.251 {
		t.Fatalf("expected MRR 0.25, got %f", run.MRR)
	}

	var items []*types.KnowledgeEvalItem
	if err := db.Where("run_id = ?", runID).Find(&items).Error; err != nil {
		t.Fatalf("load items: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	byQuestion := map[string]*types.KnowledgeEvalItem{}
	for _, it := range items {
		byQuestion[it.Question] = it
	}
	hit := byQuestion["授权过期还能用吗"]
	if hit == nil || hit.Hit != 1 || hit.Rank != 2 {
		t.Fatalf("expected hit at rank 2, got %+v", hit)
	}
	if hit.MatchedChunkID != "c-gold" {
		t.Fatalf("expected matched chunk c-gold, got %q", hit.MatchedChunkID)
	}
	miss := byQuestion["如何备份数据"]
	if miss == nil || miss.Hit != 0 {
		t.Fatalf("expected miss, got %+v", miss)
	}
}

func TestEvalRun_GoldAnswerContainmentMatches(t *testing.T) {
	retriever := &fakeEvalRetriever{byQuery: map[string][]*types.SearchResult{
		"多久同步一次": {{ID: "c1", KnowledgeID: "doc-9", KnowledgeTitle: "同步", Content: "系统每 15 分钟 同步一次目录变更。"}},
	}}
	router, db := newEvalTestEnv(t, retriever)
	body := `{"questions":[{"question":"多久同步一次","gold_answer":"每 15 分钟"}]}`
	doEvalJSON(t, router, http.MethodPut, "/api/v1/knowledge-bases/"+evalKB+"/eval/questions", body)
	w := doEvalJSON(t, router, http.MethodPost, "/api/v1/knowledge-bases/"+evalKB+"/eval/runs", "")
	var startResp struct {
		Data types.KnowledgeEvalRun `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &startResp)
	var run types.KnowledgeEvalRun
	for i := 0; i < 100; i++ {
		db.Where("id = ?", startResp.Data.ID).First(&run)
		if run.Status != "running" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if run.Hits != 1 {
		t.Fatalf("expected whitespace-insensitive containment hit, got hits=%d run=%+v", run.Hits, run)
	}
}

func TestEvalRun_RequiresQuestions(t *testing.T) {
	router, _ := newEvalTestEnv(t, &fakeEvalRetriever{})
	w := doEvalJSON(t, router, http.MethodPost, "/api/v1/knowledge-bases/"+evalKB+"/eval/runs", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without questions, got %d", w.Code)
	}
}

func TestEvalExport_ContainsReportHeader(t *testing.T) {
	retriever := &fakeEvalRetriever{byQuery: map[string][]*types.SearchResult{
		"授权期多久": {{ID: "c1", KnowledgeID: "doc-1", KnowledgeTitle: "授权", Content: "授权期三年。"}},
	}}
	router, db := newEvalTestEnv(t, retriever)
	body := `{"questions":[{"question":"授权期多久","gold_answer":"三年"}]}`
	doEvalJSON(t, router, http.MethodPut, "/api/v1/knowledge-bases/"+evalKB+"/eval/questions", body)
	w := doEvalJSON(t, router, http.MethodPost, "/api/v1/knowledge-bases/"+evalKB+"/eval/runs", "")
	var startResp struct {
		Data types.KnowledgeEvalRun `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &startResp)
	var run types.KnowledgeEvalRun
	for i := 0; i < 100; i++ {
		db.Where("id = ?", startResp.Data.ID).First(&run)
		if run.Status != "running" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	csvResp := doEvalJSON(t, router, http.MethodGet,
		fmt.Sprintf("/api/v1/knowledge-bases/%s/eval/runs/%s/export", evalKB, run.ID), "")
	if csvResp.Code != http.StatusOK {
		t.Fatalf("export: %d", csvResp.Code)
	}
	out := strings.TrimPrefix(csvResp.Body.String(), "\xEF\xBB\xBF")
	for _, want := range []string{"hit_rate", "mrr", "授权期多久", "hit"} {
		if !strings.Contains(out, want) {
			t.Fatalf("csv missing %q:\n%s", want, out)
		}
	}
}