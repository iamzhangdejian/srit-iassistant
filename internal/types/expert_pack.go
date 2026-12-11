package types

import (
	"context"
	"strings"
)

// ExpertPackAgentIDPrefix 是「岗位专家包」的 id 约定。
//
// 专家包就是内置智能体的一种：写完提示词、挂好工具，用户在对话里选一次即生效。
// 用前缀而不是新表，是因为内置智能体本来就有 i18n、按租户解析、不入库也能用
// 这一整套机制（见 builtin_agent_config.go），再建一套只会复制一遍。
const ExpertPackAgentIDPrefix = "builtin-expert-"

// IsExpertPackAgentID 判断该内置智能体是否作为「岗位专家包」暴露给用户。
func IsExpertPackAgentID(id string) bool {
	return strings.HasPrefix(id, ExpertPackAgentIDPrefix)
}

// ExpertPack 是发给前端的最小视图：对话页只需要「叫什么、干什么的、图标」。
// 提示词、工具白名单、检索参数一律不下发——它们是服务端行为，前端拿到也无用，
// 下发反而让「改个包」这种需求变成改两处。
type ExpertPack struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Avatar      string `json:"avatar"`
}

// ListExpertPacks 按当前语言解析出所有岗位专家包。
//
// 顺序与 builtin_agents.yaml 一致（GetBuiltinAgentIDs 保证），运营调顺序只改 YAML。
func ListExpertPacks(ctx context.Context, tenantID uint64) []*ExpertPack {
	ids := GetBuiltinAgentIDsInFile()
	if len(ids) == 0 {
		ids = GetBuiltinAgentIDs()
	}
	out := make([]*ExpertPack, 0, len(ids))
	for _, id := range ids {
		if !IsExpertPackAgentID(id) {
			continue
		}
		agent := GetBuiltinAgentWithContext(ctx, id, tenantID)
		if agent == nil {
			continue
		}
		out = append(out, &ExpertPack{
			ID:          agent.ID,
			Name:        agent.Name,
			Description: agent.Description,
			Avatar:      agent.Avatar,
		})
	}
	return out
}