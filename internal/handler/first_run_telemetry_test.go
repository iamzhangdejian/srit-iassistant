package handler

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/middleware"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newFirstRunTestEnv(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:firstrun-test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&FirstRunEvent{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	db.Exec("DELETE FROM first_run_events")
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.Use(func(c *gin.Context) { c.Set(types.TenantIDContextKey.String(), uint64(1)) })
	h := NewFirstRunTelemetryHandler(db)
	grp := router.Group("/api/v1/first-run")
	grp.POST("/events", h.Ingest)
	grp.GET("/summary", h.Summary)
	return router, db
}

func TestFirstRunIngest_DropsUnknownEvents(t *testing.T) {
	router, db := newFirstRunTestEnv(t)
	body := `{"events":[
		{"install_id":"i-1","event":"wizard_started","occurred_at":"2026-12-11T10:00:00Z"},
		{"install_id":"i-1","event":"not_a_real_event","occurred_at":"2026-12-11T10:00:01Z"},
		{"install_id":"","event":"wizard_started"}
	]}`
	w := doEvalJSON(t, router, http.MethodPost, "/api/v1/first-run/events", body)
	if w.Code != http.StatusOK {
		t.Fatalf("ingest: %d body=%s", w.Code, w.Body.String())
	}
	var stored struct {
		Data struct {
			Stored int `json:"stored"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &stored)
	if stored.Data.Stored != 1 {
		t.Fatalf("expected only the valid event to be stored, got %d", stored.Data.Stored)
	}
	var count int64
	db.Model(&FirstRunEvent{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 row, got %d", count)
	}
}

func TestFirstRunSummary_ComputesTimeToFirstQuestion(t *testing.T) {
	router, _ := newFirstRunTestEnv(t)
	now := time.Now()
	body := map[string]interface{}{"events": []map[string]interface{}{
		{"install_id": "fast", "event": "wizard_started", "occurred_at": now.Add(-10 * time.Minute).Format(time.RFC3339)},
		{"install_id": "fast", "event": "first_question_sent", "occurred_at": now.Add(-5 * time.Minute).Format(time.RFC3339)},
		{"install_id": "slow", "event": "wizard_started", "occurred_at": now.Add(-30 * time.Minute).Format(time.RFC3339)},
		{"install_id": "slow", "event": "wizard_step_viewed", "step": "model", "occurred_at": now.Add(-29 * time.Minute).Format(time.RFC3339)},
	}}
	raw, _ := json.Marshal(body)
	if w := doEvalJSON(t, router, http.MethodPost, "/api/v1/first-run/events", string(raw)); w.Code != http.StatusOK {
		t.Fatalf("ingest: %d body=%s", w.Code, w.Body.String())
	}
	w := doEvalJSON(t, router, http.MethodGet, "/api/v1/first-run/summary", "")
	if w.Code != http.StatusOK {
		t.Fatalf("summary: %d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Data firstRunSummary `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Data.Installs != 2 || resp.Data.FirstQuestionSent != 1 {
		t.Fatalf("unexpected totals: %+v", resp.Data)
	}
	if resp.Data.MedianSeconds < 299 || resp.Data.MedianSeconds > 301 {
		t.Fatalf("expected 300s, got %f", resp.Data.MedianSeconds)
	}
	if resp.Data.StepDrops["model"] != 1 {
		t.Fatalf("expected 1 drop on model step, got %+v", resp.Data.StepDrops)
	}
}
