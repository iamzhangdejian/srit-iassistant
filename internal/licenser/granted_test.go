package licenser

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/license"
)

// 没有授权服务时默认放行：非 OEM 构建与单测不应因为「没人 publish」而全部关掉。
func TestFeatureGrantedDefaultsOpen(t *testing.T) {
	latest.Store(nil)
	if !FeatureGranted(license.FeatureMCP) {
		t.Fatal("no snapshot should mean no restriction")
	}
}

// 过期降级（readonly）必须让进程内工具也拿不到功能位，
// 否则「管理接口 403、对话照旧调 MCP」就会自相矛盾。
func TestFeatureGrantedRespectsState(t *testing.T) {
	t.Cleanup(func() { latest.Store(nil) })

	publish(license.Evaluation{
		State:   license.StateValid,
		Payload: &license.Payload{Feat: []license.Feature{license.FeatureMCP}},
	})
	if !FeatureGranted(license.FeatureMCP) {
		t.Fatal("valid + granted should be usable")
	}
	if FeatureGranted(license.FeatureBrowser) {
		t.Fatal("a feature not in the payload must stay off")
	}

	publish(license.Evaluation{State: license.StateReadOnly, Payload: &license.Payload{Feat: license.AllFeatures}})
	if FeatureGranted(license.FeatureMCP) {
		t.Fatal("readonly downgrade must revoke in-process features")
	}

	publish(license.Evaluation{State: license.StateGrace, Payload: &license.Payload{Feat: []license.Feature{license.FeatureMCP}}})
	if !FeatureGranted(license.FeatureMCP) {
		t.Fatal("grace state is still licensed")
	}
}
