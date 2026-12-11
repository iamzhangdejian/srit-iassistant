package handler

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 首启埋点（v3.44，P0「效果可证明」第二部分）。
//
// 目的只有一个：能回答「新装用户从打开向导到问出第一句，花了多久、卡在哪一屏」。
// 因此只收安装维度的事件流，不收问题内容、不收模型 Key，也不做设备指纹——
// install_id 是前端生成的随机 UUID，卸载重装即换新。
//
// 写入是尽力而为：埋点失败绝不能让向导或对话失败，所以前端 fire-and-forget，
// 后端也不在业务路径上做任何等待。

// FirstRunEvent is one telemetry row.
type FirstRunEvent struct {
	ID         string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	InstallID  string    `gorm:"column:install_id;not null;type:varchar(64)" json:"install_id"`
	TenantID   uint64    `gorm:"column:tenant_id;not null;default:0" json:"tenant_id"`
	Event      string    `gorm:"column:event;not null;type:varchar(64)" json:"event"`
	Step       string    `gorm:"column:step;not null;default:'';type:varchar(32)" json:"step"`
	Detail     string    `gorm:"column:detail;not null;default:'';type:text" json:"detail"`
	OccurredAt time.Time `gorm:"column:occurred_at" json:"occurred_at"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
}

func (FirstRunEvent) TableName() string { return "first_run_events" }

// FirstRunTelemetryHandler stores and summarises first-run events.
type FirstRunTelemetryHandler struct {
	db *gorm.DB
}

func NewFirstRunTelemetryHandler(db *gorm.DB) *FirstRunTelemetryHandler {
	return &FirstRunTelemetryHandler{db: db}
}

// firstRunKnownEvents is an allow-list: an unknown event name is dropped
// rather than stored, so a stale frontend can't grow the table with typos.
var firstRunKnownEvents = map[string]bool{
	"wizard_started":          true,
	"wizard_step_viewed":      true,
	"wizard_provider_tested":  true,
	"wizard_model_created":    true,
	"wizard_sample_kb_created": true,
	"wizard_project_created":  true,
	"wizard_finished":         true,
	"wizard_skipped":          true,
	"first_question_sent":     true,
}

type firstRunEventInput struct {
	InstallID string `json:"install_id"`
	Event     string `json:"event"`
	Step      string `json:"step"`
	Detail    string `json:"detail"`
	// OccurredAt is client-side wall clock; the summary prefers it because it
	// is what the user experienced, while CreatedAt orders the writes.
	OccurredAt time.Time `json:"occurred_at"`
}

// Ingest stores a batch of events (max 50 per call).
func (h *FirstRunTelemetryHandler) Ingest(c *gin.Context) {
	tenantID := c.GetUint64(types.TenantIDContextKey.String())
	var body struct {
		Events []firstRunEventInput `json:"events"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.Error(errors.NewBadRequestError("invalid body: expected {events: [...]}").WithDetails(err.Error()))
		return
	}
	if len(body.Events) > 50 {
		c.Error(errors.NewBadRequestError("too many events in one batch (max 50)"))
		return
	}
	now := time.Now()
	rows := make([]*FirstRunEvent, 0, len(body.Events))
	for _, in := range body.Events {
		installID := strings.TrimSpace(in.InstallID)
		event := strings.TrimSpace(in.Event)
		if installID == "" || len(installID) > 64 || !firstRunKnownEvents[event] {
			continue
		}
		occurred := in.OccurredAt
		if occurred.IsZero() {
			occurred = now
		}
		rows = append(rows, &FirstRunEvent{
			ID:         uuid.New().String(),
			InstallID:  installID,
			TenantID:   tenantID,
			Event:      event,
			Step:       truncateString(strings.TrimSpace(in.Step), 32),
			Detail:     truncateString(strings.TrimSpace(in.Detail), 512),
			OccurredAt: occurred,
			CreatedAt:  now,
		})
	}
	if len(rows) > 0 {
		if err := h.db.WithContext(c.Request.Context()).Create(&rows).Error; err != nil {
			c.Error(errors.NewInternalServerError("Failed to store first-run events").WithDetails(err.Error()))
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"stored": len(rows)}})
}

// firstRunSummary is what the operator sees in the eval report UI / support.
type firstRunSummary struct {
	Installs          int                `json:"installs"`
	WizardStarted     int                `json:"wizard_started"`
	WizardFinished    int                `json:"wizard_finished"`
	WizardSkipped     int                `json:"wizard_skipped"`
	FirstQuestionSent int                `json:"first_question_sent"`
	MedianSeconds     float64            `json:"median_seconds_to_first_question"`
	P90Seconds        float64            `json:"p90_seconds_to_first_question"`
	StepDrops         map[string]int     `json:"step_drops"`
	Recent            []*FirstRunEvent   `json:"recent"`
}

// Summary aggregates the last 30 days per install.
func (h *FirstRunTelemetryHandler) Summary(c *gin.Context) {
	ctx := c.Request.Context()
	since := time.Now().AddDate(0, 0, -30)
	var rows []*FirstRunEvent
	if err := h.db.WithContext(ctx).
		Where("occurred_at >= ?", since).
		Order("occurred_at ASC").Find(&rows).Error; err != nil {
		c.Error(errors.NewInternalServerError("Failed to load first-run events").WithDetails(err.Error()))
		return
	}

	type installTrace struct {
		started  *time.Time
		question *time.Time
		finished bool
		skipped  bool
		lastStep string
	}
	traces := map[string]*installTrace{}
	for _, ev := range rows {
		tr, ok := traces[ev.InstallID]
		if !ok {
			tr = &installTrace{}
			traces[ev.InstallID] = tr
		}
		t := ev.OccurredAt
		switch ev.Event {
		case "wizard_started":
			if tr.started == nil {
				copied := t
				tr.started = &copied
			}
		case "wizard_step_viewed":
			tr.lastStep = ev.Step
		case "wizard_finished":
			tr.finished = true
		case "wizard_skipped":
			tr.skipped = true
		case "first_question_sent":
			if tr.question == nil {
				copied := t
				tr.question = &copied
			}
		}
	}

	summary := firstRunSummary{StepDrops: map[string]int{}}
	var durations []float64
	for _, tr := range traces {
		summary.Installs++
		if tr.started != nil {
			summary.WizardStarted++
		}
		if tr.finished {
			summary.WizardFinished++
		}
		if tr.skipped {
			summary.WizardSkipped++
		}
		if tr.question != nil {
			summary.FirstQuestionSent++
			if tr.started != nil {
				durations = append(durations, tr.question.Sub(*tr.started).Seconds())
			}
			continue
		}
		// 向导开始了却没问到第一句：按停在的屏归因，这是最有用的一列。
		step := tr.lastStep
		if step == "" {
			step = "unknown"
		}
		summary.StepDrops[step]++
	}
	if len(durations) > 0 {
		sort.Float64s(durations)
		summary.MedianSeconds = durations[len(durations)/2]
		idx := int(float64(len(durations)) * 0.9)
		if idx >= len(durations) {
			idx = len(durations) - 1
		}
		summary.P90Seconds = durations[idx]
	}

	recent := rows
	if len(recent) > 20 {
		recent = recent[len(recent)-20:]
	}
	summary.Recent = recent
	c.JSON(http.StatusOK, gin.H{"success": true, "data": summary})
}

func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}