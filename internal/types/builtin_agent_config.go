package types

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// YAML data structures for config/builtin_agents.yaml
// ---------------------------------------------------------------------------

// BuiltinAgentI18n holds localised name and description for a single locale.
type BuiltinAgentI18n struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// BuiltinAgentEntry is one entry in the builtin_agents list in YAML.
type BuiltinAgentEntry struct {
	ID        string                      `yaml:"id"`
	Avatar    string                      `yaml:"avatar"`
	IsBuiltin bool                        `yaml:"is_builtin"`
	I18n      map[string]BuiltinAgentI18n `yaml:"i18n"`
	Config    CustomAgentConfig           `yaml:"config"`
}

// builtinAgentsFile is the top-level YAML structure.
type builtinAgentsFile struct {
	BuiltinAgents []BuiltinAgentEntry `yaml:"builtin_agents"`
}

// ---------------------------------------------------------------------------
// Global registry (populated from YAML at startup)
// ---------------------------------------------------------------------------

var (
	builtinAgentEntries     map[string]*BuiltinAgentEntry // keyed by agent ID
	builtinAgentIDsInFile   []string                      // YAML 文件里的声明顺序
	builtinAgentEntriesMu   sync.RWMutex
	builtinAgentEntriesOnce sync.Once
)

// GetBuiltinAgentIDsInFile 返回 builtin_agents.yaml 中声明的 ID 顺序。
//
// 与 GetBuiltinAgentIDs 的区别：后者是「对话智能体选择器」的固定展示顺序（含硬编码
// 内置项、不含内部智能体），而这里就是文件里写了什么、什么顺序——岗位专家包等
// 「运营在 YAML 里加一段就上线」的能力需要它，否则每加一个包都要改 Go 常量。
func GetBuiltinAgentIDsInFile() []string {
	builtinAgentEntriesMu.RLock()
	defer builtinAgentEntriesMu.RUnlock()
	out := make([]string, len(builtinAgentIDsInFile))
	copy(out, builtinAgentIDsInFile)
	return out
}

// LoadBuiltinAgentsConfig loads built-in agent definitions from the given
// config directory (e.g. "./config"). The file must be named "builtin_agents.yaml".
// This should be called once at startup, after config.LoadConfig determines
// the config directory.
//
// If the file does not exist, the function is a no-op and the hard-coded
// defaults in BuiltinAgentRegistry remain effective.
func LoadBuiltinAgentsConfig(configDir string) error {
	var loadErr error
	builtinAgentEntriesOnce.Do(func() {
		filePath := filepath.Join(configDir, "builtin_agents.yaml")
		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				// File not found – perfectly fine, keep using hard-coded defaults.
				return
			}
			loadErr = fmt.Errorf("read builtin_agents.yaml: %w", err)
			return
		}

		var file builtinAgentsFile
		if err := yaml.Unmarshal(data, &file); err != nil {
			loadErr = fmt.Errorf("parse builtin_agents.yaml: %w", err)
			return
		}

		builtinAgentEntriesMu.Lock()
		defer builtinAgentEntriesMu.Unlock()

		builtinAgentEntries = make(map[string]*BuiltinAgentEntry, len(file.BuiltinAgents))
		builtinAgentIDsInFile = make([]string, 0, len(file.BuiltinAgents))
		for i := range file.BuiltinAgents {
			entry := &file.BuiltinAgents[i]
			builtinAgentEntries[entry.ID] = entry
			builtinAgentIDsInFile = append(builtinAgentIDsInFile, entry.ID)
		}

		// Rebuild the BuiltinAgentRegistry so that IsBuiltinAgentID / GetBuiltinAgent
		// continue to work transparently.
		rebuildRegistryFromConfig()
	})
	return loadErr
}

// rebuildRegistryFromConfig replaces the BuiltinAgentRegistry entries with
// factory functions that read from the YAML-loaded config. Must be called
// while builtinAgentEntriesMu is held.
func rebuildRegistryFromConfig() {
	for id := range builtinAgentEntries {
		agentID := id // capture for closure
		BuiltinAgentRegistry[agentID] = func(tenantID uint64) *CustomAgent {
			return buildAgentFromEntry(agentID, tenantID, "")
		}
	}
}

// ---------------------------------------------------------------------------
// Public API — context-aware, i18n-capable
// ---------------------------------------------------------------------------

// GetBuiltinAgentWithContext returns a built-in agent whose Name and
// Description are localised according to the language in ctx.
// Falls back to GetBuiltinAgent (default locale) when no YAML config is loaded.
func GetBuiltinAgentWithContext(ctx context.Context, id string, tenantID uint64) *CustomAgent {
	locale := localeFromCtx(ctx)

	builtinAgentEntriesMu.RLock()
	entry, ok := builtinAgentEntries[id]
	builtinAgentEntriesMu.RUnlock()

	if !ok || entry == nil {
		// No YAML entry — fall back to hard-coded factory.
		if factory, exists := BuiltinAgentRegistry[id]; exists {
			return factory(tenantID)
		}
		return nil
	}

	return buildAgentFromEntry(id, tenantID, locale)
}

// ApplyBuiltinAgentLocalization overlays the locale-specific name, description,
// and avatar from builtin_agents.yaml onto a persisted built-in agent.
// Tenant-specific Config and other DB fields are left untouched.
//
// Built-in agents are seeded into the database with the locale that was active
// at first run. ListAgents / GetAgentByID used to return those stored strings
// verbatim, so switching the UI language left the cards in Chinese (or
// whichever language was seeded). YAML already has per-locale copy; this
// applies it on the read path.
func ApplyBuiltinAgentLocalization(ctx context.Context, agent *CustomAgent) {
	if agent == nil {
		return
	}
	localized := GetBuiltinAgentWithContext(ctx, agent.ID, agent.TenantID)
	if localized == nil {
		return
	}
	if localized.Name != "" {
		agent.Name = localized.Name
	}
	if localized.Description != "" {
		agent.Description = localized.Description
	}
	agent.Avatar = localized.Avatar

	// 名称和描述能按语种覆盖，正文原先不能：entry.Config 里那份正文是启动时
	// 解析的英文快照。引用型正文（有 system_prompt_id / context_template_id）
	// 按当前语种重新取一次；用户或租户自己写过的正文没有引用的语义，原样保留。
	locale := localeFromCtx(ctx)
	if id := agent.Config.SystemPromptID; id != "" {
		if content := resolveBuiltinPromptContent(id, locale); content != "" {
			agent.Config.SystemPrompt = content
		}
	}
	if id := agent.Config.ContextTemplateID; id != "" {
		if content := resolveBuiltinPromptContent(id, locale); content != "" {
			agent.Config.ContextTemplate = content
		}
	}
}

// builtinAgentPromptLocalizer resolves a prompt template ID to its content in
// the requested locale. Registered at startup by internal/config, which owns
// the template files; nil means only the startup-time English snapshot is
// available.
//
// 为什么要这个钩子：ResolveBuiltinAgentPromptRefs 在启动时把 system_prompt_id
// 解析成一段正文写进 entry.Config，此后所有请求共用同一种语言。改名和描述
// 靠 i18n 覆盖，正文却没有对应机制，于是中文界面下内置智能体的提示词仍是
// 英文——这类正文恰恰最需要和界面语言一致，因为它是模型读的指令。
var (
	builtinAgentPromptLocalizerMu sync.RWMutex
	builtinAgentPromptLocalizer   func(id, locale string) string
)

// SetBuiltinAgentPromptLocalizer installs the per-locale template resolver.
// Passing nil restores the startup-only behaviour.
func SetBuiltinAgentPromptLocalizer(fn func(id, locale string) string) {
	builtinAgentPromptLocalizerMu.Lock()
	builtinAgentPromptLocalizer = fn
	builtinAgentPromptLocalizerMu.Unlock()
}

func resolveBuiltinPromptContent(id, locale string) string {
	if id == "" || locale == "" {
		return ""
	}
	builtinAgentPromptLocalizerMu.RLock()
	fn := builtinAgentPromptLocalizer
	builtinAgentPromptLocalizerMu.RUnlock()
	if fn == nil {
		return ""
	}
	return fn(id, locale)
}

var builtinAgentEntriesTestMu sync.Mutex

// OverrideBuiltinAgentEntriesForTest replaces the in-memory YAML registry.
// Tests in other packages use this to assert locale overlays; call the
// returned func to restore the previous map. Concurrent tests are serialized
// so they do not clobber each other's entries.
func OverrideBuiltinAgentEntriesForTest(entries map[string]*BuiltinAgentEntry) func() {
	builtinAgentEntriesTestMu.Lock()
	builtinAgentEntriesMu.Lock()
	prev := builtinAgentEntries
	builtinAgentEntries = entries
	builtinAgentEntriesMu.Unlock()
	return func() {
		builtinAgentEntriesMu.Lock()
		builtinAgentEntries = prev
		builtinAgentEntriesMu.Unlock()
		builtinAgentEntriesTestMu.Unlock()
	}
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// buildAgentFromEntry constructs a *CustomAgent from a BuiltinAgentEntry.
// locale can be "" to use the "default" locale.
func buildAgentFromEntry(id string, tenantID uint64, locale string) *CustomAgent {
	builtinAgentEntriesMu.RLock()
	entry, ok := builtinAgentEntries[id]
	builtinAgentEntriesMu.RUnlock()

	if !ok || entry == nil {
		return nil
	}

	i18n := resolveI18n(entry.I18n, locale)

	agent := &CustomAgent{
		ID:          entry.ID,
		Name:        i18n.Name,
		Description: i18n.Description,
		Avatar:      entry.Avatar,
		IsBuiltin:   entry.IsBuiltin,
		TenantID:    tenantID,
		Config:      entry.Config, // value copy
	}
	// 名称和描述已按 locale 取好，正文同样要按 locale 重解析：entry.Config 里
	// 那份是启动时固化的快照，语种与当前请求无关。放在这里而不是只放在
	// ApplyBuiltinAgentLocalization，是因为 DB 无记录时 GetAgentByID 直接返回
	// 本函数的产物，根本不经过那个覆盖函数——内置智能体恰恰多数走这条路。
	if id := agent.Config.SystemPromptID; id != "" {
		if content := resolveBuiltinPromptContent(id, locale); content != "" {
			agent.Config.SystemPrompt = content
		}
	}
	if id := agent.Config.ContextTemplateID; id != "" {
		if content := resolveBuiltinPromptContent(id, locale); content != "" {
			agent.Config.ContextTemplate = content
		}
	}
	agent.EnsureDefaults()
	return agent
}

// resolveI18n picks the best locale match from the i18n map.
// Priority: exact match → language-only match → "default" → first entry.
func resolveI18n(m map[string]BuiltinAgentI18n, locale string) BuiltinAgentI18n {
	if len(m) == 0 {
		return BuiltinAgentI18n{}
	}

	// 1. Exact match  (e.g. "zh-CN")
	if v, ok := m[locale]; ok {
		return v
	}

	// 2. Language-only match (e.g. "zh-CN" → try "zh")
	if idx := strings.IndexAny(locale, "-_"); idx > 0 {
		lang := locale[:idx]
		if v, ok := m[lang]; ok {
			return v
		}
		// Also try matching entries that start with the same language prefix
		for k, v := range m {
			if strings.HasPrefix(k, lang) {
				return v
			}
		}
	}

	// 3. "default" key
	if v, ok := m["default"]; ok {
		return v
	}

	// 4. First available entry
	for _, v := range m {
		return v
	}
	return BuiltinAgentI18n{}
}

// localeFromCtx extracts the locale string from ctx, falling back to "".
func localeFromCtx(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	lang, _ := LanguageFromContext(ctx)
	return lang
}

// ResolveBuiltinAgentPromptRefs iterates over all builtin agent entries and
// resolves system_prompt_id / context_template_id references by calling the
// provided resolver function.  The resolver takes a template ID and returns
// the template content string (empty string if not found).
//
// This must be called after both LoadBuiltinAgentsConfig and prompt template
// loading have completed.
func ResolveBuiltinAgentPromptRefs(resolver func(id string) string) {
	builtinAgentEntriesMu.Lock()
	defer builtinAgentEntriesMu.Unlock()

	for _, entry := range builtinAgentEntries {
		if entry == nil {
			continue
		}
		// Resolve system_prompt_id → SystemPrompt
		if entry.Config.SystemPromptID != "" && entry.Config.SystemPrompt == "" {
			if content := resolver(entry.Config.SystemPromptID); content != "" {
				entry.Config.SystemPrompt = content
			} else {
				fmt.Printf("Warning: builtin agent %q references system_prompt_id %q but template not found\n",
					entry.ID, entry.Config.SystemPromptID)
			}
		}
		// Resolve context_template_id → ContextTemplate
		if entry.Config.ContextTemplateID != "" && entry.Config.ContextTemplate == "" {
			if content := resolver(entry.Config.ContextTemplateID); content != "" {
				entry.Config.ContextTemplate = content
			} else {
				fmt.Printf("Warning: builtin agent %q references context_template_id %q but template not found\n",
					entry.ID, entry.Config.ContextTemplateID)
			}
		}
	}
}
