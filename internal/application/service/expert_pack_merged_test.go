package service

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 合并后专家包应当落在 custom_agents 里，且老表继续保留（回滚底气）。
func newMergedExpertPackService(t *testing.T) (*ExpertPackService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "merged.db")), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&types.ExpertPackRecord{}, &types.CustomAgent{}))
	return NewExpertPackService(db), db
}

func TestExpertPackLandsInCustomAgents(t *testing.T) {
	svc, db := newMergedExpertPackService(t)
	ctx := context.Background()

	view, err := svc.Save(ctx, 1, "", &ExpertPackInput{
		Name:         "合同审阅",
		SystemPrompt: "你是合同审阅助手",
		AllowedTools: []string{"knowledge_search"},
		Temperature:  0.2,
		EmbeddingTopK: 7,
	})
	require.NoError(t, err)

	var agent types.CustomAgent
	require.NoError(t, db.Where("tenant_id = ? AND id = ?", 1, view.ID).First(&agent).Error)
	require.Equal(t, expertPackAgentType, agent.Config.AgentType, "合并后要打上专家包标记")
	require.True(t, agent.IsBuiltin, "专家包是工作区级资产")
	require.Equal(t, "你是合同审阅助手", agent.Config.SystemPrompt)
	require.Equal(t, []string{"knowledge_search"}, agent.Config.AllowedTools)
	require.Equal(t, 7, agent.Config.EmbeddingTopK, "扁平检索参数要落到 config 里")

	// 老表同时留一份，供回滚后的旧代码读取。
	var legacy types.ExpertPackRecord
	require.NoError(t, db.Where("tenant_id = ? AND id = ?", 1, view.ID).First(&legacy).Error)
	require.Equal(t, "合同审阅", legacy.Name)
}

// 读取要走 custom_agents：直接改新表的内容，Get 应当看到新值，
// 而不是老表里那份没同步的旧值。
func TestExpertPackReadsFromCustomAgents(t *testing.T) {
	svc, db := newMergedExpertPackService(t)
	ctx := context.Background()

	view, err := svc.Save(ctx, 1, "", &ExpertPackInput{Name: "原名", SystemPrompt: "p"})
	require.NoError(t, err)

	var agent types.CustomAgent
	require.NoError(t, db.Where("tenant_id = ? AND id = ?", 1, view.ID).First(&agent).Error)
	agent.Name = "改名后"
	require.NoError(t, db.Save(&agent).Error)

	got, err := svc.Get(ctx, 1, view.ID)
	require.NoError(t, err)
	require.Equal(t, "改名后", got.Name, "Get 必须读 custom_agents 而不是老表")
}

func TestExpertPackDeleteClearsBothTables(t *testing.T) {
	svc, db := newMergedExpertPackService(t)
	ctx := context.Background()

	view, err := svc.Save(ctx, 1, "", &ExpertPackInput{Name: "待删", SystemPrompt: "p"})
	require.NoError(t, err)
	require.NoError(t, svc.Delete(ctx, 1, view.ID))

	var rows int64
	db.Model(&types.ExpertPackRecord{}).Where("id = ?", view.ID).Count(&rows)
	require.Zero(t, rows, "老表记录应删除")

	db.Model(&types.CustomAgent{}).Where("id = ?", view.ID).Count(&rows)
	require.Zero(t, rows, "custom_agents 应软删，不能再被查到")
}
