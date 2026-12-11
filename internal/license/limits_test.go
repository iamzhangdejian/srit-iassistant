package license

import (
	"context"
	"testing"
)

func TestLimitsContextRoundTrip(t *testing.T) {
	ctx := WithLimits(context.Background(), Limits{KB: 5})
	got, ok := LimitsFromContext(ctx)
	if !ok {
		t.Fatal("LimitsFromContext: not found")
	}
	if got.MaxKnowledgeBases() != 5 {
		t.Fatalf("KB = %d, want 5", got.MaxKnowledgeBases())
	}
}

func TestLimitsFromContextAbsent(t *testing.T) {
	if _, ok := LimitsFromContext(context.Background()); ok {
		t.Fatal("missing context must report ok=false")
	}
	// nil context 也不能 panic：服务层可能在没有请求上下文的路径里调用。
	if _, ok := LimitsFromContext(nil); ok {
		t.Fatal("nil context must report ok=false")
	}
}

func TestLimitsNegativeTreatedAsUnlimited(t *testing.T) {
	// 签发端已经禁止负数；这里再兜一次，避免坏数据把产品变成
	// 「一个库都建不了」。
	if got := (Limits{KB: -3}).MaxKnowledgeBases(); got != 0 {
		t.Fatalf("negative KB = %d, want 0 (unlimited)", got)
	}
}

func TestReadOnlyAllowsKeepsReadOnlyFeatures(t *testing.T) {
	// 只读期保留知识库与问答：用户必须能查自己的资料。
	for _, f := range []Feature{FeatureKB, FeatureChat} {
		if !ReadOnlyAllows(f) {
			t.Errorf("%s must stay available in readonly", f)
		}
	}
	// 产生新内容的能力必须关闭：「能不能用」与「能不能新增」是两件事。
	for _, f := range []Feature{FeatureOCR, FeatureOffice} {
		if ReadOnlyAllows(f) {
			t.Errorf("%s must be denied in readonly", f)
		}
	}
}
