package router

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/license"
)

type fakeLicense struct {
	enabled bool
	state   license.State
	feat    []license.Feature
}

func (f fakeLicense) Enabled() bool { return f.enabled }
func (f fakeLicense) Status() license.Evaluation {
	return license.Evaluation{State: f.state, Payload: &license.Payload{Feat: f.feat}}
}

func resetCutFlags(t *testing.T) {
	t.Helper()
	old := []bool{FeatCutAgents, FeatCutMCP, FeatCutDataSource, FeatCutAutomation, FeatCutBrowserSkill}
	t.Cleanup(func() {
		FeatCutAgents, FeatCutMCP, FeatCutDataSource = old[0], old[1], old[2]
		FeatCutAutomation, FeatCutBrowserSkill = old[3], old[4]
	})
	FeatCutAgents, FeatCutMCP, FeatCutDataSource = true, true, true
	FeatCutAutomation, FeatCutBrowserSkill = true, true
}

// 默认：没有任何授权时五项全部保持裁剪。
func TestCutFlagsDefaultClosed(t *testing.T) {
	resetCutFlags(t)
	applyLicenseUnlocks(nil)
	if !FeatCutAgents || !FeatCutMCP || !FeatCutDataSource || !FeatCutAutomation || !FeatCutBrowserSkill {
		t.Fatal("capabilities must stay cut without a license")
	}
}

// 授权位只打开对应项，未授权的项继续关着。
func TestLicenseUnlocksOnlyGrantedFeatures(t *testing.T) {
	resetCutFlags(t)
	applyLicenseUnlocks(fakeLicense{
		enabled: true,
		state:   license.StateValid,
		feat:    []license.Feature{license.FeatureAgent, license.FeatureMCP},
	})
	if FeatCutAgents || FeatCutMCP {
		t.Fatal("granted features should be unlocked")
	}
	if !FeatCutDataSource || !FeatCutAutomation || !FeatCutBrowserSkill {
		t.Fatal("ungranted features must stay cut")
	}
}

// 过期降级（readonly）后必须退回关闭，避免「授权过期但功能还在」。
func TestExpiredLicenseKeepsEverythingCut(t *testing.T) {
	resetCutFlags(t)
	applyLicenseUnlocks(fakeLicense{
		enabled: true,
		state:   license.StateReadOnly,
		feat:    license.AllFeatures,
	})
	if !FeatCutAgents || !FeatCutMCP || !FeatCutDataSource || !FeatCutAutomation || !FeatCutBrowserSkill {
		t.Fatal("readonly state must not keep features unlocked")
	}
}

// 授权闸门关闭的构建（无授权服务）同样不解锁——否则 FeatCut 形同虚设。
func TestDisabledGateDoesNotUnlock(t *testing.T) {
	resetCutFlags(t)
	applyLicenseUnlocks(fakeLicense{enabled: false, state: license.StateValid, feat: license.AllFeatures})
	if !FeatCutAgents || !FeatCutMCP {
		t.Fatal("disabled gate must not unlock features")
	}
}
