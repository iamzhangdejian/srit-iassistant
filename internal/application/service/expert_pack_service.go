package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
)

// ExpertPackService 管理「岗位专家包」的可编辑定义（v3.60）。
//
// 两类来源合并在一次读取里：
//   - YAML 随包分发的内置包（builtin_agents.yaml）：本身不可删，库里存在同 id 的行
//     时，行里的名字/描述/头像/提示词/工具/检索参数整体覆盖 YAML 的值；
//   - 界面上新建的包：没有任何 YAML 定义，行本身就是全部内容。
//
// 运行时通过 types.SetExpertPackResolver 挂进智能体解析链，因此对话、定时任务、
// IM 渠道取到的是同一份定义，不需要各自适配。
type ExpertPackService struct {
	db *gorm.DB
}

// NewExpertPackService 构造服务。
func NewExpertPackService(db *gorm.DB) *ExpertPackService {
	return &ExpertPackService{db: db}
}

// ExpertPackInput 是保存请求：字段为空表示「不覆盖该项」。
type ExpertPackInput struct {
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Avatar           string   `json:"avatar"`
	SystemPrompt     string   `json:"system_prompt"`
	AllowedTools     []string `json:"allowed_tools"`
	KBSelectionMode  string   `json:"kb_selection_mode"`
	Temperature      float64  `json:"temperature"`
	EmbeddingTopK    int      `json:"embedding_top_k"`
	KeywordThreshold float64  `json:"keyword_threshold"`
	VectorThreshold  float64  `json:"vector_threshold"`
	RerankTopK       int      `json:"rerank_top_k"`
	RerankThreshold  float64  `json:"rerank_threshold"`
	Enabled          *bool    `json:"enabled"`
	Position         int      `json:"position"`
}

const (
	expertPackMaxNameRunes   = 100
	expertPackMaxDescRunes   = 500
	expertPackMaxAvatarRunes = 64
	expertPackMaxPromptRunes = 20000
	expertPackMaxTools       = 50
)

// List 返回合并后的专家包列表（YAML 顺序在前，界面新建的按 position 追加）。
// 停用的包对对话页不可见，因此这里直接过滤；管理页用 ListAdmin 拿全量。
func (s *ExpertPackService) List(ctx context.Context, tenantID uint64) []*types.ExpertPack {
	records, err := s.loadAll(ctx, tenantID)
	if err != nil {
		return types.ListExpertPacks(ctx, tenantID)
	}
	byID := make(map[string]*types.ExpertPackRecord, len(records))
	for _, r := range records {
		byID[r.ID] = r
	}

	yamlIDs := types.GetBuiltinAgentIDsInFile()
	if len(yamlIDs) == 0 {
		yamlIDs = types.GetBuiltinAgentIDs()
	}
	out := make([]*types.ExpertPack, 0, len(yamlIDs)+len(records))
	seen := make(map[string]bool, len(yamlIDs))
	for _, id := range yamlIDs {
		if !types.IsExpertPackAgentID(id) {
			continue
		}
		seen[id] = true
		agent := types.GetBuiltinAgentWithContext(ctx, id, tenantID)
		pack := &types.ExpertPack{}
		if agent != nil {
			pack.ID, pack.Name, pack.Description, pack.Avatar = agent.ID, agent.Name, agent.Description, agent.Avatar
		} else {
			pack.ID = id
		}
		if rec, ok := byID[id]; ok {
			if !rec.Enabled {
				continue
			}
			pack.Name = firstNonEmpty(rec.Name, pack.Name)
			pack.Description = firstNonEmpty(rec.Description, pack.Description)
			pack.Avatar = firstNonEmpty(rec.Avatar, pack.Avatar)
		}
		if strings.TrimSpace(pack.Name) == "" {
			pack.Name = pack.ID
		}
		out = append(out, pack)
	}
	custom := make([]*types.ExpertPackRecord, 0)
	for _, rec := range records {
		if seen[rec.ID] || !rec.Enabled {
			continue
		}
		custom = append(custom, rec)
	}
	sort.SliceStable(custom, func(i, j int) bool { return custom[i].Position < custom[j].Position })
	for _, rec := range custom {
		out = append(out, &types.ExpertPack{
			ID:          rec.ID,
			Name:        firstNonEmpty(rec.Name, rec.ID),
			Description: rec.Description,
			Avatar:      rec.Avatar,
		})
	}
	return out
}

// Get 返回单个包的完整定义（含 YAML 默认值），供管理页编辑。
func (s *ExpertPackService) Get(ctx context.Context, tenantID uint64, id string) (*types.ExpertPackAdminView, error) {
	if !types.IsExpertPackAgentID(id) {
		return nil, apperrors.NewBadRequestError("not an expert pack id")
	}
	rec, err := s.loadOne(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	base := types.GetBuiltinAgentWithContext(ctx, id, tenantID)
	view := &types.ExpertPackAdminView{ID: id, Enabled: true, Scope: types.ExpertPackScopeWorkspace}
	if base != nil {
		view.Name = base.Name
		view.Description = base.Description
		view.Avatar = base.Avatar
		view.SystemPrompt = base.Config.SystemPrompt
		view.AllowedTools = append([]string(nil), base.Config.AllowedTools...)
		view.KBSelectionMode = base.Config.KBSelectionMode
		view.Temperature = base.Config.Temperature
		view.EmbeddingTopK = base.Config.EmbeddingTopK
		view.KeywordThreshold = base.Config.KeywordThreshold
		view.VectorThreshold = base.Config.VectorThreshold
		view.RerankTopK = base.Config.RerankTopK
		view.RerankThreshold = base.Config.RerankThreshold
		view.IsBuiltin = true
	}
	if rec != nil {
		view.IsOverridden = true
		view.IsCustom = base == nil
		view.Name = firstNonEmpty(rec.Name, view.Name)
		view.Description = firstNonEmpty(rec.Description, view.Description)
		view.Avatar = firstNonEmpty(rec.Avatar, view.Avatar)
		view.SystemPrompt = rec.SystemPrompt
		view.AllowedTools = append([]string(nil), rec.AllowedTools...)
		view.KBSelectionMode = rec.KBSelectionMode
		view.Temperature = rec.Temperature
		view.EmbeddingTopK = rec.EmbeddingTopK
		view.KeywordThreshold = rec.KeywordThreshold
		view.VectorThreshold = rec.VectorThreshold
		view.RerankTopK = rec.RerankTopK
		view.RerankThreshold = rec.RerankThreshold
		view.Enabled = rec.Enabled
		view.Position = rec.Position
		view.UpdatedAt = rec.UpdatedAt
	}
	if base == nil && rec == nil {
		return nil, apperrors.NewNotFoundError("expert pack not found")
	}
	if strings.TrimSpace(view.Name) == "" {
		view.Name = id
	}
	return view, nil
}

// ListAdmin 是管理页用的全量视图：包含停用项，并按 YAML / 新建标注来源。
func (s *ExpertPackService) ListAdmin(ctx context.Context, tenantID uint64) ([]*types.ExpertPackAdminView, error) {
	records, err := s.loadAll(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*types.ExpertPackRecord, len(records))
	for _, r := range records {
		byID[r.ID] = r
	}
	yamlIDs := types.GetBuiltinAgentIDsInFile()
	if len(yamlIDs) == 0 {
		yamlIDs = types.GetBuiltinAgentIDs()
	}
	views := make([]*types.ExpertPackAdminView, 0, len(yamlIDs)+len(records))
	seen := make(map[string]bool, len(yamlIDs))
	for _, id := range yamlIDs {
		if !types.IsExpertPackAgentID(id) {
			continue
		}
		seen[id] = true
		base := types.GetBuiltinAgentWithContext(ctx, id, tenantID)
		view := &types.ExpertPackAdminView{ID: id, Enabled: true, IsBuiltin: true}
		if base != nil {
			view.Name = base.Name
			view.Description = base.Description
			view.Avatar = base.Avatar
		}
		if rec, ok := byID[id]; ok {
			view.IsOverridden = true
			view.Name = firstNonEmpty(rec.Name, view.Name)
			view.Description = firstNonEmpty(rec.Description, view.Description)
			view.Avatar = firstNonEmpty(rec.Avatar, view.Avatar)
			view.Enabled = rec.Enabled
			view.Position = rec.Position
			view.UpdatedAt = rec.UpdatedAt
		}
		if strings.TrimSpace(view.Name) == "" {
			view.Name = id
		}
		views = append(views, view)
	}
	custom := make([]*types.ExpertPackRecord, 0)
	for _, rec := range records {
		if seen[rec.ID] {
			continue
		}
		custom = append(custom, rec)
	}
	sort.SliceStable(custom, func(i, j int) bool { return custom[i].Position < custom[j].Position })
	for _, rec := range custom {
		views = append(views, &types.ExpertPackAdminView{
			ID:           rec.ID,
			Scope:        types.ExpertPackScopeWorkspace,
			Name:         firstNonEmpty(rec.Name, rec.ID),
			Description:  rec.Description,
			Avatar:       rec.Avatar,
			Enabled:      rec.Enabled,
			Position:     rec.Position,
			IsCustom:     true,
			IsOverridden: true,
			UpdatedAt:    rec.UpdatedAt,
		})
	}
	return views, nil
}

// Save 新建或更新一个包。id 为空时生成新 id；id 在 YAML 里时写入的是覆盖行。
func (s *ExpertPackService) Save(ctx context.Context, tenantID uint64, id string, in *ExpertPackInput) (*types.ExpertPackAdminView, error) {
	if in == nil {
		return nil, apperrors.NewBadRequestError("empty payload")
	}
	id = strings.TrimSpace(id)
	isNew := id == ""
	if isNew {
		id = types.ExpertPackAgentIDPrefix + newExpertPackSuffix()
	} else if !types.IsExpertPackAgentID(id) {
		return nil, apperrors.NewBadRequestError("expert pack id must start with " + types.ExpertPackAgentIDPrefix)
	}
	if err := validateExpertPackInput(in, isNew); err != nil {
		return nil, err
	}
	rec, err := s.loadOne(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		rec = &types.ExpertPackRecord{
			ID:       id,
			TenantID: tenantID,
			Enabled:  true,
			Scope:    types.ExpertPackScopeWorkspace,
		}
	}
	base := types.GetBuiltinAgentWithContext(ctx, id, tenantID)
	// 种子来源决定「删除后是回落 YAML 还是彻底消失」。新建时按 YAML 里
	// 是否真有这个 id 判定；已有行不动，避免升级前建的包被改判成内置。
	if rec.SeedSource == "" {
		rec.SeedSource = types.ExpertPackSeedCustom
		if base != nil {
			rec.SeedSource = types.ExpertPackSeedBuiltin
		}
	}
	if base == nil && isNew {
		// 新建包默认沿用内置助手的检索口径，避免空值落到“0 条召回”。
		rec.KBSelectionMode = "selected"
		rec.EmbeddingTopK = 10
		rec.KeywordThreshold = 0.3
		rec.VectorThreshold = 0.5
		rec.RerankTopK = 0
	}
	rec.Name = strings.TrimSpace(in.Name)
	rec.Description = strings.TrimSpace(in.Description)
	rec.Avatar = strings.TrimSpace(in.Avatar)
	rec.SystemPrompt = strings.TrimSpace(in.SystemPrompt)
	rec.AllowedTools = normalizeExpertPackTools(in.AllowedTools)
	rec.KBSelectionMode = strings.TrimSpace(in.KBSelectionMode)
	if rec.KBSelectionMode == "" {
		rec.KBSelectionMode = "selected"
	}
	rec.Temperature = in.Temperature
	if in.EmbeddingTopK > 0 {
		rec.EmbeddingTopK = in.EmbeddingTopK
	}
	if in.KeywordThreshold > 0 {
		rec.KeywordThreshold = in.KeywordThreshold
	}
	if in.VectorThreshold > 0 {
		rec.VectorThreshold = in.VectorThreshold
	}
	if in.RerankTopK > 0 {
		rec.RerankTopK = in.RerankTopK
	}
	if in.RerankThreshold > 0 {
		rec.RerankThreshold = in.RerankThreshold
	}
	if in.Enabled != nil {
		rec.Enabled = *in.Enabled
	}
	rec.Position = in.Position
	if err := s.db.WithContext(ctx).Save(rec).Error; err != nil {
		return nil, fmt.Errorf("save expert pack: %w", err)
	}
	return s.Get(ctx, tenantID, id)
}

// Delete 删除覆盖行。YAML 内置包删除后回到 YAML 默认；新建包删除后彻底消失。
func (s *ExpertPackService) Delete(ctx context.Context, tenantID uint64, id string) error {
	if !types.IsExpertPackAgentID(id) {
		return apperrors.NewBadRequestError("not an expert pack id")
	}
	res := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&types.ExpertPackRecord{})
	if res.Error != nil {
		return fmt.Errorf("delete expert pack: %w", res.Error)
	}
	return nil
}

// ResolveAgent 是挂进 types.SetExpertPackResolver 的实现：库里没有行时返回 nil，
// 让解析链回落到 YAML。
func (s *ExpertPackService) ResolveAgent(ctx context.Context, tenantID uint64, id string) *types.CustomAgent {
	rec, err := s.loadOne(ctx, tenantID, id)
	if err != nil || rec == nil || !rec.Enabled {
		return nil
	}
	return types.BuildExpertPackAgent(rec, tenantID)
}

func (s *ExpertPackService) loadAll(ctx context.Context, tenantID uint64) ([]*types.ExpertPackRecord, error) {
	var records []*types.ExpertPackRecord
	err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("position asc, created_at asc").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s *ExpertPackService) loadOne(ctx context.Context, tenantID uint64, id string) (*types.ExpertPackRecord, error) {
	var records []*types.ExpertPackRecord
	err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Limit(1).Find(&records).Error
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return records[0], nil
}

func validateExpertPackInput(in *ExpertPackInput, requireCore bool) error {
	if utf8.RuneCountInString(strings.TrimSpace(in.Name)) > expertPackMaxNameRunes {
		return apperrors.NewBadRequestError("name too long")
	}
	if utf8.RuneCountInString(in.Description) > expertPackMaxDescRunes {
		return apperrors.NewBadRequestError("description too long")
	}
	if utf8.RuneCountInString(in.Avatar) > expertPackMaxAvatarRunes {
		return apperrors.NewBadRequestError("avatar too long")
	}
	if utf8.RuneCountInString(in.SystemPrompt) > expertPackMaxPromptRunes {
		return apperrors.NewBadRequestError("prompt too long")
	}
	if len(in.AllowedTools) > expertPackMaxTools {
		return apperrors.NewBadRequestError("too many tools")
	}
	if in.Temperature < 0 || in.Temperature > 2 {
		return apperrors.NewBadRequestError("temperature out of range")
	}
	if in.Position < 0 || in.Position > 999 {
		return apperrors.NewBadRequestError("position out of range")
	}
	switch in.KBSelectionMode {
	case "", "all", "selected", "none":
	default:
		return apperrors.NewBadRequestError("invalid kb_selection_mode")
	}
	if requireCore {
		if strings.TrimSpace(in.Name) == "" {
			return apperrors.NewBadRequestError("name is required")
		}
		if strings.TrimSpace(in.SystemPrompt) == "" {
			return apperrors.NewBadRequestError("system prompt is required")
		}
	}
	return nil
}

func normalizeExpertPackTools(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func newExpertPackSuffix() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("t%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
