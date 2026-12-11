package service

import (
	"context"
	"testing"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/license"
	"github.com/Tencent/WeKnora/internal/types"
)

// 授权里的知识库上限（lim.kb）必须真的拦住第 N 个库。
// v3.42 之前这个字段只解析不执行，按库数卖的合同实际拦不住。
func TestEnforceKnowledgeBaseQuota(t *testing.T) {
	const tenant = uint64(1)
	repo := newFakeKBRepo()
	for _, id := range []string{"kb-1", "kb-2", "kb-3"} {
		repo.rows[id] = &types.KnowledgeBase{ID: id, TenantID: tenant}
	}
	// 别的租户的库不占本租户的额度。
	repo.rows["kb-other"] = &types.KnowledgeBase{ID: "kb-other", TenantID: 2}

	svc := &knowledgeBaseService{repo: repo}

	// 没有授权上下文 = 不限，与改造前行为一致。
	if err := svc.enforceKnowledgeBaseQuota(context.Background(), tenant); err != nil {
		t.Fatalf("no license context must not enforce: %v", err)
	}

	// 上限 5、已用 3：还能建。
	ctx := license.WithLimits(context.Background(), license.Limits{KB: 5})
	if err := svc.enforceKnowledgeBaseQuota(ctx, tenant); err != nil {
		t.Fatalf("under quota must pass: %v", err)
	}

	// 上限 3、已用 3：第 4 个被拒，且错误码是专用的。
	ctx = license.WithLimits(context.Background(), license.Limits{KB: 3})
	err := svc.enforceKnowledgeBaseQuota(ctx, tenant)
	if err == nil {
		t.Fatal("at quota must be rejected")
	}
	appErr, ok := apperrors.IsAppError(err)
	if !ok {
		t.Fatalf("error must be a typed AppError, got %T", err)
	}
	if appErr.Code != apperrors.ErrKnowledgeBaseLimitReached {
		t.Fatalf("code = %d, want %d", appErr.Code, apperrors.ErrKnowledgeBaseLimitReached)
	}

	// 上限 0 = 不限（老码没有 lim 字段时的默认值）。
	ctx = license.WithLimits(context.Background(), license.Limits{})
	if err := svc.enforceKnowledgeBaseQuota(ctx, tenant); err != nil {
		t.Fatalf("zero limit means unlimited: %v", err)
	}
}
