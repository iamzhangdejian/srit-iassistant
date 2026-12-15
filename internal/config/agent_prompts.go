// Package config loads WeKnora runtime configuration.
package config

import (
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
)

// ResolveConversationPrompts 返回改写（rewrite）一类提示词在指定语种下的系统侧与
// 用户侧正文。
//
// 这两个字段由 backfillConversationDefaults 在 LoadConfig 时写入 —— 那一刻还没有
// 请求，只有英文原文，之后 Conversation.RewritePromptSystem 全语种共用。结果是
// 编辑器里（/prompt-templates 走 LocalizeTemplates）显示中文，真正发给模型的却是
// 英文，两边对不上。这里按 rewrite_prompt_id 在请求期重新取值。
//
// 若用户改过 config.yaml 里的 prompt_templates.rewrite 而未设 id，或 id 找不到，
// 就退回启动时那份正文：宁可语种不对，也不能把提示词丢掉。
func (c *Config) ResolveConversationPrompts(locale string) (system, user string) {
	if c == nil {
		return "", ""
	}
	system, user = c.Conversation.RewritePromptSystem, c.Conversation.RewritePromptUser
	id := c.Conversation.RewritePromptID
	if id == "" || c.PromptTemplates == nil || locale == "" {
		return
	}
	for _, template := range LocalizeTemplates(c.PromptTemplates.Rewrite, locale) {
		if template.ID != id {
			continue
		}
		if template.Content != "" {
			system = template.Content
		}
		if template.User != "" {
			user = template.User
		}
		break
	}
	return system, user
}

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
