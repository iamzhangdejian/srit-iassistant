// Package config loads WeKnora runtime configuration.
package config

import (
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
)

// ResolveCustomAgentPrompts resolves inherited references at request time. Explicit
// text always wins, including legacy saved prompts; never rewrite user content.
// References are scoped to their field/mode so a context template cannot become
// system instructions just because it has a matching ID.
//
// locale 决定模板正文与上下文的语种（如 "zh-CN"）：此前 system_prompt_id 解析出的
// content 全语种共用同一段英文，中文界面下模型收到的仍是英文指令，只能靠末尾
// 的 "Default response language" 把回复语种拉回来。调用方应传
// types.LanguageFromContextOrDefault(ctx)；传空串则沿用模板默认正文。
func (c *Config) ResolveCustomAgentPrompts(agent *types.CustomAgent, locale string) (system, context string) {
	if agent == nil {
		return "", ""
	}
	system, context = agent.Config.SystemPrompt, agent.Config.ContextTemplate
	if c == nil || c.PromptTemplates == nil {
		return
	}
	resolve := func(body, id string, templates []PromptTemplate) string {
		if body != "" || id == "" {
			return body
		}
		for _, template := range LocalizeTemplates(templates, locale) {
			if template.ID == id {
				return template.Content
			}
		}
		return ""
	}
	list := c.PromptTemplates.SystemPrompt
	if agent.IsAgentMode() {
		list = c.PromptTemplates.AgentSystemPrompt
	}
	system = resolve(system, agent.Config.SystemPromptID, list)
	context = resolve(context, agent.Config.ContextTemplateID, c.PromptTemplates.ContextTemplate)
	return
}

// PureChatTemplateID is the prompt_templates/system_prompt.yaml entry used when a
// turn performs no knowledge retrieval (pure conversation).
const PureChatTemplateID = "pure_chat"

// defaultPureChatPrompt is the built-in fallback used when the YAML template is
// missing or empty, so a broken config never leaves the model without a system
// prompt on the pure-chat path.
const defaultPureChatPrompt = `You are 国研智研体, an intelligent conversational assistant.
Answer general questions directly and helpfully. No knowledge base is being searched for this turn, so do not claim to be checking one and do not tell the user that materials are missing.
Default response language: {{language}}; follow an explicit request for another language.`

// ResolvePureChatPrompt returns the system prompt for a turn that performs no
// knowledge retrieval. Agents are usually configured with a knowledge-base
// prompt ("answer only from the supplied materials, say what is missing
// otherwise"); applying that to free conversation makes the model refuse
// ordinary questions such as the current date or offline general knowledge.
// Resolution order: the pure_chat template in prompt_templates, then a built-in
// fallback.
func (c *Config) ResolvePureChatPrompt(locale string) string {
	if c != nil && c.PromptTemplates != nil {
		for _, template := range LocalizeTemplates(c.PromptTemplates.SystemPrompt, locale) {
			if template.ID == PureChatTemplateID && strings.TrimSpace(template.Content) != "" {
				return template.Content
			}
		}
	}
	return defaultPureChatPrompt
}
