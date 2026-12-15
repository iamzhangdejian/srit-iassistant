package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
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

// rewrite 一类模板由系统侧 (content) 和用户侧 (user) 两部分组成，两边都要按语种
// 替换。只换系统侧会得到「中文指令 + 英文任务描述」，实测就是这样漏掉的。
func TestLocalizeTemplatesReplacesUser(t *testing.T) {
	templates := []PromptTemplate{{
		ID:      "rewrite",
		Content: "Rewrite the query.",
		User:    "Current time: {{current_time}}\n## User Question\n{{query}}",
		I18n: map[string]PromptTemplateI18n{
			"zh-CN": {
				Content: "改写问题。",
				User:    "当前时间：{{current_time}}\n## 用户问题\n{{query}}",
			},
		},
	}}

	got := LocalizeTemplates(templates, "zh-CN")[0]
	if got.Content != "改写问题。" {
		t.Errorf("Content not localized: %q", got.Content)
	}
	if got.User != "当前时间：{{current_time}}\n## 用户问题\n{{query}}" {
		t.Errorf("User not localized: %q", got.User)
	}
	if templates[0].User == got.User {
		t.Error("LocalizeTemplates mutated the source User")
	}

	// 没配 user 的语种保持英文原文，不能把它清空。
	en := LocalizeTemplates(templates, "en-US")[0]
	if en.User != templates[0].User {
		t.Errorf("en-US User changed: %q", en.User)
	}
}

// 这四类模板此前只给 i18n 配了 name/description，正文一直是英文。
// 用仓库里的真实 YAML 兜住：任何一类漏配中文正文，或有占位符/枚举值在翻译
// 过程中被改坏，这里都会失败。
func TestShippedPromptTemplatesLocalizeToChinese(t *testing.T) {
	placeholder := regexp.MustCompile(`\{\{(\w+)\}\}`)
	token := regexp.MustCompile("`(\\w+)`")

	for _, f := range []struct {
		file string
		want int
	}{
		{"context_template.yaml", 4},
		{"intent_prompts.yaml", 7},
		{"rewrite.yaml", 3},
		{"fallback.yaml", 5},
	} {
		path := filepath.Join(promptTemplateDir(t), f.file)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", f.file, err)
		}
		var doc struct {
			Templates []PromptTemplate `yaml:"templates"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("%s: %v", f.file, err)
		}
		if len(doc.Templates) != f.want {
			t.Fatalf("%s: got %d templates, want %d", f.file, len(doc.Templates), f.want)
		}
		for _, en := range doc.Templates {
			zh := LocalizeTemplates([]PromptTemplate{en}, "zh-CN")[0]
			if zh.Content == en.Content {
				t.Errorf("%s/%s: content 未随语言替换", f.file, en.ID)
				continue
			}
			// 占位符集合必须与英文一致，多一个少一个都是运行期拼装出错。
			if got, want := setOf(placeholder, zh.Content), setOf(placeholder, en.Content); !sameSet(got, want) {
				t.Errorf("%s/%s: 占位符不一致 got=%v want=%v", f.file, en.ID, got, want)
			}
			// 反引号包住的枚举值（意图类名）必须原样保留，否则分类逻辑崩掉。
			if got, want := setOf(token, zh.Content), setOf(token, en.Content); !sameSet(got, want) {
				t.Errorf("%s/%s: 枚举值不一致 got=%v want=%v", f.file, en.ID, got, want)
			}
			if en.User != "" {
				if zh.User == en.User {
					t.Errorf("%s/%s: user 未随语言替换", f.file, en.ID)
				}
				if got, want := setOf(placeholder, zh.User), setOf(placeholder, en.User); !sameSet(got, want) {
					t.Errorf("%s/%s: user 占位符不一致 got=%v want=%v", f.file, en.ID, got, want)
				}
			}
		}
	}
}

func promptTemplateDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../../config/prompt_templates")
	if err != nil {
		t.Fatalf("resolve prompt template dir: %v", err)
	}
	return dir
}

func setOf(re *regexp.Regexp, s string) map[string]bool {
	out := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		out[m[1]] = true
	}
	return out
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// 改写提示词在 LoadConfig 时被固化进 Conversation.RewritePromptSystem（那一刻只有
// 英文），运行时必须按请求语种重新解析，否则编辑器显示中文、发给模型的却是英文。
func TestResolveConversationPromptsFollowsLocale(t *testing.T) {
	rewrite := []PromptTemplate{{
		ID:      "default_rewrite",
		Content: "Rewrite the query.",
		User:    "Current time: {{current_time}}",
		I18n: map[string]PromptTemplateI18n{
			"zh-CN": {Content: "改写问题。", User: "当前时间：{{current_time}}"},
		},
	}}
	cfg := &Config{
		PromptTemplates: &PromptTemplatesConfig{Rewrite: rewrite},
		Conversation: &ConversationConfig{
			RewritePromptID:     "default_rewrite",
			RewritePromptSystem: "Rewrite the query.", // 启动时的英文快照
			RewritePromptUser:   "Current time: {{current_time}}",
		},
	}

	sys, usr := cfg.ResolveConversationPrompts("zh-CN")
	if sys != "改写问题。" {
		t.Errorf("zh system = %q, want 改写问题。", sys)
	}
	if usr != "当前时间：{{current_time}}" {
		t.Errorf("zh user = %q", usr)
	}

	// 英文请求仍拿英文原文，不能被中文覆盖。
	sysEn, _ := cfg.ResolveConversationPrompts("en-US")
	if sysEn != "Rewrite the query." {
		t.Errorf("en system = %q", sysEn)
	}

	// 语种缺失时退回快照，不能把提示词丢掉。
	sysNone, _ := cfg.ResolveConversationPrompts("")
	if sysNone != "Rewrite the query." {
		t.Errorf("empty locale system = %q, want snapshot", sysNone)
	}

	// id 对应不上（用户改了 YAML 里的正文但没设 id）也要退回快照。
	cfg.Conversation.RewritePromptID = "gone"
	if sys, _ := cfg.ResolveConversationPrompts("zh-CN"); sys != "Rewrite the query." {
		t.Errorf("unknown id system = %q, want snapshot", sys)
	}
}
