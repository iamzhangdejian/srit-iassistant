package types

import (
	"context"
	"strings"
	"sync"
	"time"
)

// 专家包记录的 scope：岗位专家包属于工作区，全员可见、由管理员维护。
const (
	ExpertPackScopeWorkspace = "workspace"
	ExpertPackScopePersonal  = "personal"
)

// 专家包记录的种子来源。
const (
	// ExpertPackSeedBuiltin：本行是 YAML 内置包的覆盖内容，删除后回落 YAML。
	ExpertPackSeedBuiltin = "builtin"
	// ExpertPackSeedCustom：运营在界面上新建，删除后彻底消失。
	ExpertPackSeedCustom = "custom"
)

// ExpertPackRecord 是「岗位专家包」在库里的形态（v3.60）。
//
// 为什么单独建表、而不是写进 custom_agents：专家包有两类——YAML 里随包分发的
// 内置包，和运营在界面上新建的包。前者要能被覆盖（改名、换提示词、停用），
// 后者压根不在 YAML 里。用一张表统一表达「覆盖 + 新增」，读取时与 YAML 合并，
// 就不会出现「有的包能改、有的包改不了」的两种行为。
type ExpertPackRecord struct {
	ID               string   `json:"id" gorm:"primaryKey;type:varchar(128)"`
	TenantID         uint64   `json:"-" gorm:"not null;index"`
	Name             string   `json:"name" gorm:"type:varchar(255);not null"`
	Description      string   `json:"description" gorm:"type:text;not null"`
	Avatar           string   `json:"avatar" gorm:"type:varchar(64);not null"`
	SystemPrompt     string   `json:"system_prompt" gorm:"type:text;not null"`
	AllowedTools     []string `json:"allowed_tools" gorm:"serializer:json;type:text;not null"`
	KBSelectionMode  string   `json:"kb_selection_mode" gorm:"type:varchar(32);not null"`
	Temperature      float64  `json:"temperature" gorm:"not null"`
	EmbeddingTopK    int      `json:"embedding_top_k" gorm:"not null"`
	KeywordThreshold float64  `json:"keyword_threshold" gorm:"not null"`
	VectorThreshold  float64  `json:"vector_threshold" gorm:"not null"`
	RerankTopK       int      `json:"rerank_top_k" gorm:"not null"`
	RerankThreshold  float64  `json:"rerank_threshold" gorm:"not null"`
	// Scope 标记这条记录属于哪一类：workspace（岗位专家包，管理员配置、全员可见）
	// 或 personal（个人智能体）。两者运行时是同一个 CustomAgent，
	// 只是可见范围不同，所以放在同一层表达。
	Scope string `json:"scope" gorm:"type:varchar(32);not null;default:'workspace'"`
	// SeedSource 记录是否来自 YAML：builtin 表示本行是内置包的覆盖内容，
	// 删除后回落 YAML；custom 表示运营新建，删除后彻底消失。
	// 空串是老数据，读取时按 YAML 是否存在补写。
	SeedSource string    `json:"seed_source" gorm:"type:varchar(32);not null;default:''"`
	Enabled    bool      `json:"enabled" gorm:"not null;default:true"`
	Position   int       `json:"position" gorm:"not null;default:0"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TableName pins the table; the default pluralisation is not what the
// migration creates.
func (ExpertPackRecord) TableName() string { return "expert_packs" }

// IsNewExpertPackID reports whether id may name a pack that is not in the YAML
// bundle. The prefix is the same one the YAML packs use, so a server-side
// resolver only ever has to look at one namespace.
func IsNewExpertPackID(id string) bool { return IsExpertPackAgentID(id) }

var (
	expertPackResolverMu sync.RWMutex
	expertPackResolver   func(ctx context.Context, tenantID uint64, id string) *CustomAgent
)

// SetExpertPackResolver installs the DB-backed resolver used when an expert
// pack id is not (or not only) defined in the YAML bundle. Container wiring
// sets it once at startup; tests leave it nil and fall back to YAML only.
func SetExpertPackResolver(fn func(ctx context.Context, tenantID uint64, id string) *CustomAgent) {
	expertPackResolverMu.Lock()
	defer expertPackResolverMu.Unlock()
	expertPackResolver = fn
}

// ResolveExpertPackAgent returns a DB-defined or DB-overridden pack as a ready
// CustomAgent, or nil when nothing overrides it.
func ResolveExpertPackAgent(ctx context.Context, tenantID uint64, id string) *CustomAgent {
	expertPackResolverMu.RLock()
	fn := expertPackResolver
	expertPackResolverMu.RUnlock()
	if fn == nil || !IsExpertPackAgentID(id) {
		return nil
	}
	return fn(ctx, tenantID, id)
}

// BuildExpertPackAgent converts a stored pack into the agent shape every
// consumer (chat, automation, IM) already understands.
func BuildExpertPackAgent(rec *ExpertPackRecord, tenantID uint64) *CustomAgent {
	if rec == nil {
		return nil
	}
	name := strings.TrimSpace(rec.Name)
	if name == "" {
		name = rec.ID
	}
	agent := &CustomAgent{
		ID:          rec.ID,
		Name:        name,
		Description: rec.Description,
		Avatar:      rec.Avatar,
		IsBuiltin:   true,
		TenantID:    tenantID,
		Config: CustomAgentConfig{
			AgentMode:        AgentModeSmartReasoning,
			AgentType:        "rag-qa",
			SystemPrompt:     rec.SystemPrompt,
			AllowedTools:     rec.AllowedTools,
			KBSelectionMode:  rec.KBSelectionMode,
			Temperature:      rec.Temperature,
			EmbeddingTopK:    rec.EmbeddingTopK,
			KeywordThreshold: rec.KeywordThreshold,
			VectorThreshold:  rec.VectorThreshold,
			RerankTopK:       rec.RerankTopK,
			RerankThreshold:  rec.RerankThreshold,
		},
	}
	agent.EnsureDefaults()
	return agent
}

// ExpertPackAdminView 是管理页用的完整视图：包含提示词与检索参数，只下发给
// 管理员接口；对话页仍只拿 ExpertPack 的最小视图。
type ExpertPackAdminView struct {
	ID string `json:"id"`
	// Scope 恒为 workspace：岗位专家包是工作区级资产。
	// 暴露它是为了让前端不必再靠「是不是内置」来猜分类。
	Scope            string    `json:"scope"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Avatar           string    `json:"avatar"`
	SystemPrompt     string    `json:"system_prompt"`
	AllowedTools     []string  `json:"allowed_tools"`
	KBSelectionMode  string    `json:"kb_selection_mode"`
	Temperature      float64   `json:"temperature"`
	EmbeddingTopK    int       `json:"embedding_top_k"`
	KeywordThreshold float64   `json:"keyword_threshold"`
	VectorThreshold  float64   `json:"vector_threshold"`
	RerankTopK       int       `json:"rerank_top_k"`
	RerankThreshold  float64   `json:"rerank_threshold"`
	Enabled          bool      `json:"enabled"`
	Position         int       `json:"position"`
	IsBuiltin        bool      `json:"is_builtin"`
	IsCustom         bool      `json:"is_custom"`
	IsOverridden     bool      `json:"is_overridden"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}
