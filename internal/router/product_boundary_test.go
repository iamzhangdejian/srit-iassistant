package router

import (
	"os"
	"strings"
	"testing"
)

// 产品边界守卫（v3.49）。
//
// 交付文档 §8.3 写了「明确不做」的六件事，它们的实现方式就是 router.go 里的一组
// FeatCut* 常量。文档与代码之间最容易发生的漂移不是「写了没做」，而是
// 「有人为了一个客户把开关翻回 false，文档还写着不做」——这种改动只改一个字符，
// 评审时极易漏过。这里把它钉住：任何一项被放开，先红测试，再谈改文档。
//
// 反面也钉住：开关必须真的被路由注册点用到，否则就是「以为关了其实没关」。
func TestProductBoundaryCutsStayCut(t *testing.T) {
	cuts := []struct {
		name string
		cut  bool
	}{
		{"自建智能体管理", FeatCutAgents},
		{"MCP 服务/端点", FeatCutMCP},
		{"多步骤工作流/定时自动化", FeatCutAutomation},
		{"第三方数据源同步", FeatCutDataSource},
		{"知识图谱/多跳检索", FeatCutGraph},
		{"浏览器自动化技能", FeatCutBrowserSkill},
		{"组织与成员共享", FeatCutOrganization},
	}
	for _, c := range cuts {
		if !c.cut {
			t.Fatalf("%s 在 OEM 交付里是「明确不做」的能力（见 docs/WeKnora-OEM-交付文档.md §8.3），"+
				"要把开关翻回来，请先改文档与复审条件，再改这一行", c.name)
		}
	}
}

// 每个被裁剪的能力都必须真正挂着路由或能力位，否则关的是一个死开关。
func TestEveryCutFlagIsWired(t *testing.T) {
	files := []string{
		"router.go",
		"routes_chat.go",
		"routes_auth_tenant.go",
		"routes_infra.go",
		"deployment_capabilities.go",
		"operations.go",
	}
	flags := []string{
		"FeatCutAgents", "FeatCutMCP", "FeatCutAutomation", "FeatCutDataSource",
		"FeatCutGraph", "FeatCutBrowserSkill", "FeatCutOrganization",
	}
	joined := strings.Builder{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("读不到 %s：%v", f, err)
		}
		joined.Write(data)
	}
	src := joined.String()
	for _, flag := range flags {
		// 至少要出现两次：常量定义处一次、使用处一次。
		if n := strings.Count(src, flag); n < 2 {
			t.Fatalf("%s 只出现 %d 次，说明它不是被真正使用，而是遗留的死开关", flag, n)
		}
	}
}