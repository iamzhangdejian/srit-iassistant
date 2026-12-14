package router

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/license"
	"github.com/Tencent/WeKnora/internal/licenser"
)

// 端到端：真签名码 → Store.Apply → Service → 开关。
// 单测里 fake 只证明映射，这条证明「签出来的码真的能把能力打开」。
func TestSignedCodeDrivesUnlock(t *testing.T) {
	resetCutFlags(t)

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const mac = "aa:bb:cc:dd:ee:ff"
	now := time.Now().Unix()
	code, err := license.Encode(license.Payload{
		V:    1,
		SN:   "SN-E2E-UNLOCK",
		FP:   license.Fingerprint([]string{mac}),
		IAT:  now,
		EXP:  now + 3600,
		Feat: []license.Feature{license.FeatureKB, license.FeatureChat, license.FeatureAgent},
	}, priv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	store := license.NewStore(license.StoreOptions{
		Dir:       t.TempDir(),
		PublicKey: pub,
		LocalMACs: []string{mac},
	})
	if _, err := store.Apply(code); err != nil {
		t.Fatalf("apply: %v", err)
	}
	svc := licenser.NewService(licenser.Options{Store: store, Enabled: true})
	if svc.Status().State != license.StateValid {
		t.Fatalf("state = %s, want valid", svc.Status().State)
	}

	applyLicenseUnlocks(svc)
	if FeatCutAgents {
		t.Fatal("a code carrying the agent bit must unlock agents")
	}
	if !FeatCutMCP || !FeatCutDataSource || !FeatCutAutomation || !FeatCutBrowserSkill {
		t.Fatal("features not in the code must stay cut")
	}
}
