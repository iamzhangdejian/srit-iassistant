package types

import (
	"context"
	"testing"
)

// 内置智能体的名称和描述按 locale 覆盖，正文却来自启动时固化的英文快照。
// 这组测试锁住后面那半个修复：引用型正文必须随语言变化，用户自写的正文不能被覆盖。
func TestApplyBuiltinAgentLocalizationOverlaysReferencedPrompt(t *testing.T) {
	restore := OverrideBuiltinAgentEntriesForTest(map[string]*BuiltinAgentEntry{
		"agent-with-ref": {
			ID:        "agent-with-ref",
			I18n:      map[string]BuiltinAgentI18n{"zh-CN": {Name: "中文名", Description: "中文描述"}},
			Config:    CustomAgentConfig{SystemPromptID: "tpl", SystemPrompt: "ENGLISH SNAPSHOT"},
			IsBuiltin: true,
		},
		"agent-with-inline": {
			ID:        "agent-with-inline",
			I18n:      map[string]BuiltinAgentI18n{"zh-CN": {Name: "中文名"}},
			Config:    CustomAgentConfig{SystemPrompt: "用户自己写的提示词"},
			IsBuiltin: true,
		},
	})
	defer restore()
	defer SetBuiltinAgentPromptLocalizer(nil)

	var seenID, seenLocale string
	SetBuiltinAgentPromptLocalizer(func(id, locale string) string {
		seenID, seenLocale = id, locale
		if id == "tpl" && locale == "zh-CN" {
			return "中文提示词"
		}
		if id == "tpl" && locale == "en-US" {
			return "English prompt"
		}
		return ""
	})

	ctx := context.WithValue(context.Background(), LanguageContextKey, "zh-CN")

	agent := &CustomAgent{ID: "agent-with-ref", Config: CustomAgentConfig{SystemPromptID: "tpl", SystemPrompt: "ENGLISH SNAPSHOT"}}
	ApplyBuiltinAgentLocalization(ctx, agent)
	if agent.Name != "中文名" {
		t.Errorf("Name = %q, want 中文名", agent.Name)
	}
	if agent.Config.SystemPrompt != "中文提示词" {
		t.Errorf("SystemPrompt = %q, want 中文提示词（引用型正文应按语种覆盖）", agent.Config.SystemPrompt)
	}
	if seenID != "tpl" || seenLocale != "zh-CN" {
		t.Errorf("localizer called with (%q, %q), want (tpl, zh-CN)", seenID, seenLocale)
	}

	// 没有引用的正文是用户自己写的，不能被覆盖。
	inline := &CustomAgent{ID: "agent-with-inline", Config: CustomAgentConfig{SystemPrompt: "用户自己写的提示词"}}
	ApplyBuiltinAgentLocalization(ctx, inline)
	if inline.Config.SystemPrompt != "用户自己写的提示词" {
		t.Errorf("SystemPrompt = %q, want 原样保留", inline.Config.SystemPrompt)
	}
}

// 解析器返回空（比如该语种没配正文）时必须保留原值，否则会把启动时那份
// 英文快照清成空串，模型收到的系统提示词就消失了。
func TestApplyBuiltinAgentLocalizationKeepsSnapshotWhenLocaleMissing(t *testing.T) {
	restore := OverrideBuiltinAgentEntriesForTest(map[string]*BuiltinAgentEntry{
		"agent-with-ref": {ID: "agent-with-ref", IsBuiltin: true, Config: CustomAgentConfig{SystemPromptID: "tpl"}},
	})
	defer restore()
	defer SetBuiltinAgentPromptLocalizer(nil)

	SetBuiltinAgentPromptLocalizer(func(id, locale string) string { return "" })

	ctx := context.WithValue(context.Background(), LanguageContextKey, "ja-JP")
	agent := &CustomAgent{ID: "agent-with-ref", Config: CustomAgentConfig{SystemPromptID: "tpl", SystemPrompt: "ENGLISH SNAPSHOT"}}
	ApplyBuiltinAgentLocalization(ctx, agent)
	if agent.Config.SystemPrompt != "ENGLISH SNAPSHOT" {
		t.Errorf("SystemPrompt = %q, want 保留快照", agent.Config.SystemPrompt)
	}
}
