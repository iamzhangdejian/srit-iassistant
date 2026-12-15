package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/Tencent/WeKnora/internal/types"
)

// 没选项目也不报错（v3.66）：侧栏「对话问答」就是一次性提问，
// 会话没有 project_id、没有工作目录，后面的沙箱会自建临时目录。
func TestResolveForSessionAllowsNoProject(t *testing.T) {
	svc := &ProjectService{repo: nil}
	project, err := svc.ResolveForSession(context.Background(), 1, "", "")
	require.NoError(t, err)
	require.Nil(t, project)
	require.NotErrorIs(t, err, types.ErrProjectRequired)
}
