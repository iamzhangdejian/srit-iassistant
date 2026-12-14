package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/Tencent/WeKnora/internal/types"
)

func newExpertPackTestService(t *testing.T) (*ExpertPackService, context.Context) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.ExpertPackRecord{}))
	ctx := context.WithValue(context.Background(), types.TenantIDContextKey, uint64(1))
	return NewExpertPackService(db), ctx
}

// 新建包：落在库里、出现在列表里、能被解析成可运行的智能体。
func TestExpertPackCreateAndResolve(t *testing.T) {
	svc, ctx := newExpertPackTestService(t)
	enabled := true
	view, err := svc.Save(ctx, 1, "", &ExpertPackInput{
		Name:         "财务报销顾问",
		Description:  "回答报销政策问题",
		Avatar:       "🧾",
		SystemPrompt: "你是财务报销顾问，回答必须引用依据。",
		AllowedTools: []string{"search_knowledge", "search_knowledge"},
		Enabled:      &enabled,
	})
	require.NoError(t, err)
	require.True(t, types.IsExpertPackAgentID(view.ID))
	require.True(t, view.IsCustom)

	list := svc.List(ctx, 1)
	var found *types.ExpertPack
	for _, p := range list {
		if p.ID == view.ID {
			found = p
		}
	}
	require.NotNil(t, found, "新建包必须出现在对话页列表里")
	require.Equal(t, "财务报销顾问", found.Name)

	agent := svc.ResolveAgent(ctx, 1, view.ID)
	require.NotNil(t, agent)
	require.Equal(t, "财务报销顾问", agent.Name)
	require.Equal(t, []string{"search_knowledge"}, agent.Config.AllowedTools, "工具列表要去重")
	// 新建包默认只检索本会话显式选中的库（v3.65）：预绑全部库会让模型在新对话里
	// 张口就说「已绑定 XXX」，而这正是用户要避免的。
	require.Equal(t, "selected", agent.Config.KBSelectionMode)
}

// 停用的包：列表与解析都不可见，管理列表仍能看到（否则无法重新启用）。
func TestExpertPackDisabledHidden(t *testing.T) {
	svc, ctx := newExpertPackTestService(t)
	enabled := true
	view, err := svc.Save(ctx, 1, "", &ExpertPackInput{Name: "停用包", SystemPrompt: "p", Enabled: &enabled})
	require.NoError(t, err)

	disabled := false
	_, err = svc.Save(ctx, 1, view.ID, &ExpertPackInput{
		Name: view.Name, SystemPrompt: "p", Enabled: &disabled,
	})
	require.NoError(t, err)

	for _, p := range svc.List(ctx, 1) {
		require.NotEqual(t, view.ID, p.ID, "停用后对话页不应再列出")
	}
	require.Nil(t, svc.ResolveAgent(ctx, 1, view.ID))

	admin, err := svc.ListAdmin(ctx, 1)
	require.NoError(t, err)
	var hit bool
	for _, v := range admin {
		if v.ID == view.ID {
			hit = true
			require.False(t, v.Enabled)
		}
	}
	require.True(t, hit, "管理列表要保留停用项")
}

// 覆盖内置包：保存后 Get 返回覆盖值，Delete 回到 YAML 默认。
func TestExpertPackOverrideBuiltinAndReset(t *testing.T) {
	svc, ctx := newExpertPackTestService(t)
	builtinID := types.ExpertPackAgentIDPrefix + "policy"
	if types.GetBuiltinAgentWithContext(ctx, builtinID, 1) == nil {
		t.Skip("policy expert pack not registered in this build")
	}
	base, err := svc.Get(ctx, 1, builtinID)
	require.NoError(t, err)
	require.True(t, base.IsBuiltin)

	enabled := true
	overridden, err := svc.Save(ctx, 1, builtinID, &ExpertPackInput{
		Name:         "政策研究员（本地版）",
		Description:  "覆盖后的说明",
		SystemPrompt: "覆盖后的提示词",
		Enabled:      &enabled,
	})
	require.NoError(t, err)
	require.True(t, overridden.IsOverridden)
	require.Equal(t, "政策研究员（本地版）", overridden.Name)

	got, err := svc.Get(ctx, 1, builtinID)
	require.NoError(t, err)
	require.Equal(t, "覆盖后的提示词", got.SystemPrompt)

	agent := svc.ResolveAgent(ctx, 1, builtinID)
	require.NotNil(t, agent)
	require.Equal(t, "政策研究员（本地版）", agent.Name)
	require.Equal(t, "覆盖后的提示词", agent.Config.SystemPrompt)

	require.NoError(t, svc.Delete(ctx, 1, builtinID))
	after, err := svc.Get(ctx, 1, builtinID)
	require.NoError(t, err)
	require.False(t, after.IsOverridden, "删除覆盖行后应回到 YAML 默认")
	require.NotEqual(t, "覆盖后的提示词", after.SystemPrompt)
}

func TestExpertPackValidation(t *testing.T) {
	svc, ctx := newExpertPackTestService(t)
	enabled := true
	_, err := svc.Save(ctx, 1, "", &ExpertPackInput{Name: "", SystemPrompt: "p", Enabled: &enabled})
	require.Error(t, err, "新建包必须有名字")

	_, err = svc.Save(ctx, 1, "", &ExpertPackInput{Name: "n", SystemPrompt: "", Enabled: &enabled})
	require.Error(t, err, "新建包必须有提示词")

	_, err = svc.Save(ctx, 1, "", &ExpertPackInput{Name: "n", SystemPrompt: "p", KBSelectionMode: "bogus", Enabled: &enabled})
	require.Error(t, err)

	_, err = svc.Save(ctx, 1, "not-a-pack", &ExpertPackInput{Name: "n", SystemPrompt: "p"})
	require.Error(t, err)

	longName := make([]rune, expertPackMaxNameRunes+1)
	for i := range longName {
		longName[i] = 'x'
	}
	_, err = svc.Save(ctx, 1, "", &ExpertPackInput{Name: string(longName), SystemPrompt: "p", Enabled: &enabled})
	require.Error(t, err)
}
