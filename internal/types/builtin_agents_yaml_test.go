package types

import (
	"path/filepath"
	"strings"
	"testing"
)

// 回归：config/builtin_agents.yaml 是交付物的一部分（打包进客户端），
// 一旦 YAML 写坏，启动日志只有一行 warn、界面静默回退到硬编码内置助手，
// 用户看到的「助手变少了」却没有任何报错。这个测试把「文件能解析、
// 每个内置助手都有名称与提示词」变成构建期就能发现的事。
func TestBuiltinAgentsYAMLIsValid(t *testing.T) {
	dir := filepath.Join("..", "..", "config")
	if err := LoadBuiltinAgentsConfig(dir); err != nil {
		t.Fatalf("LoadBuiltinAgentConfig: %v", err)
	}

	ids := GetBuiltinAgentIDsInFile()
	if len(ids) == 0 {
		t.Fatal("no builtin agents loaded")
	}

	for _, id := range ids {
		agent := GetBuiltinAgent(id, 1)
		if agent == nil {
			t.Fatalf("builtin agent %s not resolvable from registry", id)
		}
		if strings.TrimSpace(agent.Name) == "" {
			t.Errorf("builtin agent %s has no name", id)
		}
		if strings.TrimSpace(agent.Description) == "" {
			t.Errorf("builtin agent %s has no description", id)
		}
	}
}

// 回归（v3.64）：默认助手不能预绑「全部知识库」。
//
// 桌面版新建对话不再继承上一个对话的选择，所以如果默认助手仍是
// kb_selection_mode=all，系统提示里会列出工作区所有知识库，模型张口就是
// 「已绑定 XXX」——用户看到的正是这个错觉。这里把两个对话入口用的助手
// 钉死在 selected。
func TestDefaultAssistantsDoNotBindAllKnowledgeBases(t *testing.T) {
	dir := filepath.Join("..", "..", "config")
	if err := LoadBuiltinAgentsConfig(dir); err != nil {
		t.Fatalf("LoadBuiltinAgentConfig: %v", err)
	}
	for _, id := range []string{BuiltinMainAssistantID, BuiltinWeKnoraAssistantID} {
		agent := GetBuiltinAgent(id, 1)
		if agent == nil {
			t.Fatalf("%s not resolvable", id)
		}
		if mode := strings.TrimSpace(agent.Config.KBSelectionMode); mode == "all" {
			t.Errorf("%s still uses kb_selection_mode=all: new chats would list every workspace KB", id)
		}
	}
}
