package service

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newExpertPackEnv(t *testing.T) (*ExpertPackService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "scope.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.AutoMigrate(&types.ExpertPackRecord{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return &ExpertPackService{db: db}, db
}

// 新建的包 seed_source 必须是 custom：删除后要彻底消失，
// 不能因为 id 前缀与内置包相同而被当成覆盖行。
func TestExpertPackNewRecordIsCustomSeed(t *testing.T) {
	svc, db := newExpertPackEnv(t)
	ctx := context.Background()
	in := &ExpertPackInput{Name: "合同审阅", SystemPrompt: "你是合同审阅助手", KBSelectionMode: "selected"}
	if _, err := svc.Save(ctx, 1, "", in); err != nil {
		t.Fatalf("save: %v", err)
	}
	var rec types.ExpertPackRecord
	if err := db.First(&rec).Error; err != nil {
		t.Fatalf("load: %v", err)
	}
	if rec.SeedSource != types.ExpertPackSeedCustom {
		t.Fatalf("SeedSource = %q, want custom（id=%s）", rec.SeedSource, rec.ID)
	}
	if rec.Scope != types.ExpertPackScopeWorkspace {
		t.Fatalf("Scope = %q, want workspace", rec.Scope)
	}
}
