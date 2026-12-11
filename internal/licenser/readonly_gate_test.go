package licenser

import (
	"net/http"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/license"
)

// newReadOnlyService 构造一个「已过期且超过宽限期」的服务，功能位全开。
func newReadOnlyService(t *testing.T) *Service {
	t.Helper()
	pub, priv := testKeyPair(1)
	exp := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	activatedAt := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	now := exp.Add(30 * 24 * time.Hour)

	store := license.NewStore(license.StoreOptions{
		Dir:       t.TempDir(),
		PublicKey: pub,
		LocalMACs: []string{macA, macB},
		Now:       func() time.Time { return activatedAt },
	})
	payload := license.Payload{
		V:   1,
		SN:  "SN-READONLY",
		FP:  license.Fingerprint([]string{macA, macB}),
		MAC: []string{macA, macB},
		IAT: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix(),
		EXP: exp.Unix(),
		Feat: []license.Feature{
			license.FeatureKB, license.FeatureChat,
			license.FeatureOCR, license.FeatureOffice,
		},
	}
	code, err := license.Encode(payload, priv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if _, err := store.Apply(code); err != nil {
		t.Fatalf("apply: %v", err)
	}
	store.SetNowFunc(func() time.Time { return now })
	svc := NewService(Options{Store: store, Enabled: true})
	svc.Refresh()
	if got := svc.Status().State; got != license.StateReadOnly {
		t.Fatalf("state = %s, want readonly", got)
	}
	return svc
}

// 只读期必须把 OCR 与「新建知识库」一起关掉。
//
// v3.42 之前 gate 只拦 office：过期的机器仍然能解析新扫描件、能新建库，
// 与状态页展示的「只读」自相矛盾。
func TestReadOnlyBlocksOCRAndKBCreation(t *testing.T) {
	svc := newReadOnlyService(t)

	denied := []struct{ method, path string }{
		{http.MethodPost, "/api/v1/knowledge/ocr"},
		{http.MethodPost, "/api/v1/knowledge/image"},
		{http.MethodPost, "/api/v1/knowledge-bases"},
		{http.MethodPost, "/api/v1/knowledge-bases/copy"},
		{http.MethodPost, "/api/v1/knowledge-bases/abc/duplicate"},
		{http.MethodPost, "/api/v1/artifacts"},
		{http.MethodPost, "/api/v1/skills"},
	}
	for _, c := range denied {
		d := svc.GateFor(c.method, c.path)
		if d.Allowed {
			t.Errorf("%s %s must be denied in readonly", c.method, c.path)
			continue
		}
		if d.Code != CodeLicenseExpired {
			t.Errorf("%s %s code = %s, want %s", c.method, c.path, d.Code, CodeLicenseExpired)
		}
	}

	// 读与检索必须继续可用：降级不能变成锁死。
	allowed := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/knowledge-bases"},
		{http.MethodPost, "/api/v1/knowledge-bases/abc/hybrid-search"},
		{http.MethodGet, "/api/v1/knowledge"},
		{http.MethodPost, "/api/v1/knowledge-chat/abc"},
	}
	for _, c := range allowed {
		if d := svc.GateFor(c.method, c.path); !d.Allowed {
			t.Errorf("%s %s must stay readable: %+v", c.method, c.path, d)
		}
	}
}

// 上限字段要能从授权里读出来，供日志与诊断使用。
func TestMaxKnowledgeBasesFromPayload(t *testing.T) {
	pub, priv := testKeyPair(2)
	store := license.NewStore(license.StoreOptions{
		Dir:       t.TempDir(),
		PublicKey: pub,
		LocalMACs: []string{macA, macB},
		Now:       func() time.Time { return time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC) },
	})
	payload := license.Payload{
		V:    1,
		SN:   "SN-QUOTA",
		FP:   license.Fingerprint([]string{macA, macB}),
		MAC:  []string{macA, macB},
		IAT:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix(),
		EXP:  time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC).Unix(),
		Feat: []license.Feature{license.FeatureKB, license.FeatureChat},
		Lim:  license.Limits{KB: 5},
	}
	code, err := license.Encode(payload, priv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if _, err := store.Apply(code); err != nil {
		t.Fatalf("apply: %v", err)
	}
	svc := NewService(Options{Store: store, Enabled: true})
	if got := svc.MaxKnowledgeBases(); got != 5 {
		t.Fatalf("MaxKnowledgeBases = %d, want 5", got)
	}
}
