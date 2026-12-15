package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// v3.77：模板正文（content）此前无法本地化，中文界面下模型收到的系统提示词
// 是英文。这些测试把「正文能按语种替换」和「随包模板确实补了中文」都钉住。
func TestLocalizeTemplatesReplacesContent(t *testing.T) {
	templates := []PromptTemplate{{
		ID:          "demo",
		Name:        "English name",
		Description: "English description",
		Content:     "You are a helpful assistant.",
		I18n: map[string]PromptTemplateI18n{
			"zh-CN": {Name: "中文名", Description: "中文描述", Content: "你是一个乐于助人的助手。"},
		},
	}}

	got := LocalizeTemplates(templates, "zh-CN")
	if len(got) != 1 {
		t.Fatalf("want 1 template, got %d", len(got))
	}
	tpl := got[0]
	if tpl.Content != "你是一个乐于助人的助手。" {
		t.Errorf("Content not localized: %q", tpl.Content)
	}
	if tpl.Name != "中文名" || tpl.Description != "中文描述" {
		t.Errorf("name/description regressed: %q / %q", tpl.Name, tpl.Description)
	}
	// 原切片不能被改动。
	if templates[0].Content != "You are a helpful assistant." {
		t.Errorf("LocalizeTemplates mutated the source: %q", templates[0].Content)
	}
}

func TestLocalizeTemplatesKeepsContentWhenLocaleLacksIt(t *testing.T) {
	templates := []PromptTemplate{{
		ID:      "demo",
		Content: "You are a helpful assistant.",
		I18n: map[string]PromptTemplateI18n{
			// 只翻译了名称，没给正文：正文必须保留英文而不是被清空。
			"ja-JP": {Name: "デモ"},
		},
	}}

	tpl := LocalizeTemplates(templates, "ja-JP")[0]
	if tpl.Content != "You are a helpful assistant." {
		t.Errorf("empty localized content must fall back to the default, got %q", tpl.Content)
	}
	if tpl.Name != "デモ" {
		t.Errorf("name should still be localized, got %q", tpl.Name)
	}
}

func TestLocalizeTemplatesFallsBackToPrimarySubtag(t *testing.T) {
	templates := []PromptTemplate{{
		ID:      "demo",
		Content: "English body",
		I18n: map[string]PromptTemplateI18n{
			"zh": {Content: "中文正文"},
		},
	}}

	if got := LocalizeTemplates(templates, "zh-CN")[0].Content; got != "中文正文" {
		t.Errorf("want subtag fallback, got %q", got)
	}
}

// 随包的系统提示词模板必须有中文正文，否则中文用户拿到的仍是英文指令。
// 这条断言覆盖 config/prompt_templates 下真正参与对话的模板。
func TestShippedSystemPromptsHaveChineseContent(t *testing.T) {
	files := []string{
		filepath.Join("..", "..", "config", "prompt_templates", "system_prompt.yaml"),
		filepath.Join("..", "..", "config", "prompt_templates", "agent_system_prompt.yaml"),
	}

	han := regexp.MustCompile(`[\p{Han}]`)
	// 只有产品名（国研智研体）不像「中文正文」，用一个下限过滤掉这种假阳性。
	const minHanRunes = 40

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		body := string(data)

		// 逐个模板检查：每个 `- id: "x"` 到下一个模板之间必须出现 zh-CN content。
		for _, block := range splitTemplateBlocks(body) {
			if !strings.Contains(block.text, "content:") {
				continue
			}
			if !strings.Contains(block.text, "zh-CN:") {
				t.Errorf("%s: template %q has no zh-CN translation", filepath.Base(f), block.id)
				continue
			}
			zh := extractZhContent(block.text)
			if len(han.FindAllString(zh, -1)) < minHanRunes {
				t.Errorf("%s: template %q zh-CN content looks untranslated (%d Han chars)", filepath.Base(f), block.id, len(han.FindAllString(zh, -1)))
			}
		}
	}
}

type templateBlock struct {
	id   string
	text string
}

var idPattern = regexp.MustCompile(`(?m)^\s*- id: "([\w_]+)"`)

func splitTemplateBlocks(s string) []templateBlock {
	locs := idPattern.FindAllStringSubmatchIndex(s, -1)
	out := make([]templateBlock, 0, len(locs))
	for i, loc := range locs {
		end := len(s)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out = append(out, templateBlock{id: s[loc[2]:loc[3]], text: s[loc[0]:end]})
	}
	return out
}

// extractZhContent 取 zh-CN 块里 content 的值（支持 `|` 块标量）。
func extractZhContent(block string) string {
	i := strings.Index(block, "zh-CN:")
	if i < 0 {
		return ""
	}
	rest := block[i:]
	j := strings.Index(rest, "content:")
	if j < 0 {
		return ""
	}
	return rest[j:]
}
