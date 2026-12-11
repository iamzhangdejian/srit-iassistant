package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
)

// getExpertPacks 发一次列表请求，返回解析后的响应体。
func getExpertPacks(t *testing.T) (map[string]any, []map[string]any) {
	t.Helper()

	// 测试环境下的 config 目录与生产一致：仓库根下的 config/。
	t.Cleanup(func() { _ = types.LoadBuiltinAgentsConfig("") })
	require.NoError(t, types.LoadBuiltinAgentsConfig(filepath.Join("..", "..", "config")))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/expert-packs", nil)
	c.Request = req.WithContext(context.WithValue(req.Context(), types.TenantIDContextKey, uint64(1)))

	NewExpertPackHandler().ListExpertPacks(c)

	require.Equal(t, http.StatusOK, w.Code)
	var top map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &top))
	raw, _ := json.Marshal(top["data"])
	var packs []map[string]any
	require.NoError(t, json.Unmarshal(raw, &packs))
	return top, packs
}

func TestListExpertPacks(t *testing.T) {
	top, packs := getExpertPacks(t)

	assert.Equal(t, true, top["success"])
	assert.Equal(t, true, top["expert_packs_available"])
	require.GreaterOrEqual(t, len(packs), 3, "the three shipped job packs must be listed")

	seen := map[string]bool{}
	for _, p := range packs {
		id, _ := p["id"].(string)
		name, _ := p["name"].(string)
		desc, _ := p["description"].(string)
		assert.NotEmpty(t, id)
		assert.True(t, types.IsExpertPackAgentID(id), "only expert packs are listed, got %q", id)
		assert.NotEmpty(t, name, "pack %s has no localised name", id)
		assert.NotEmpty(t, desc, "pack %s has no localised description", id)
		assert.False(t, seen[id], "duplicate pack %s", id)
		seen[id] = true
	}
	// 岗位专家包的提示词属于服务端行为，不下发。
	_, hasPrompt := packs[0]["system_prompt"]
	assert.False(t, hasPrompt, "system prompt must not leak to the client")
}

// tenant 缺失时不该 500：列表是公共只读数据，租户只影响本地化，不影响可见性。
func TestListExpertPacksWithoutTenant(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/expert-packs", nil)
	c.Request = c.Request.WithContext(context.Background())

	NewExpertPackHandler().ListExpertPacks(c)

	require.Equal(t, http.StatusOK, w.Code)
}