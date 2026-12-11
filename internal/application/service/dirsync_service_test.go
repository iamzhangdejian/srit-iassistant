package service

import (
	"context"
	"mime/multipart"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// fakeDirSyncKS 记录同步器对知识库的每一次写入，用来断言「何时导入、何时删除」。
type fakeDirSyncKS struct {
	created []string
	deleted []string
	failOn    map[string]bool
	duplicate bool
}

func (f *fakeDirSyncKS) CreateKnowledgeFromFile(_ context.Context, kbID string, file *multipart.FileHeader,
	metadata map[string]string, _ *bool, customFileName string, _ []string, channel string, _ *types.KnowledgeProcessOverrides,
) (*types.Knowledge, error) {
	if f.failOn[metadata["source_path"]] {
		return nil, os.ErrPermission
	}
	if f.duplicate {
		f.created = append(f.created, "dup-"+customFileName)
		return nil, &types.DuplicateKnowledgeError{
			Message:   "File already exists",
			Knowledge: &types.Knowledge{ID: "existing-" + customFileName},
		}
	}
	id := "k-" + customFileName
	f.created = append(f.created, id)
	return &types.Knowledge{ID: id, KnowledgeBaseID: kbID, Source: channel}, nil
}

func (f *fakeDirSyncKS) DeleteKnowledge(_ context.Context, id string) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func newDirSyncEnv(t *testing.T) (*DirSyncService, *fakeDirSyncKS, *types.KBSyncDir, string) {
	t.Helper()
	// 每个用例独立库：共享内存库会让上一个用例的索引行污染下一个用例。
	db, err := gorm.Open(sqlite.Open("file:dirsync-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	// 只建同步需要的两张表 + 一张极简 knowledges 表（restore 走 Unscoped 更新）。
	if err := db.AutoMigrate(&types.KBSyncDir{}, &types.KBSyncFile{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS knowledges (
		id varchar(36) primary key, knowledge_base_id varchar(36), deleted_at datetime)`).Error; err != nil {
		t.Fatalf("create knowledges: %v", err)
	}

	root := t.TempDir()
	kb := "kb-1"
	ks := &fakeDirSyncKS{failOn: map[string]bool{}}
	svc := NewDirSyncService(db, ks)
	dir := &types.KBSyncDir{
		ID: "dir-1", TenantID: 1, KBID: kb, Path: root, Enabled: true,
		Status: types.SyncDirStatusIdle, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := db.Create(dir).Error; err != nil {
		t.Fatalf("create dir: %v", err)
	}
	return svc, ks, dir, root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func mustScan(t *testing.T, svc *DirSyncService, dir *types.KBSyncDir) {
	t.Helper()
	if err := svc.Scan(context.Background(), dir.TenantID, dir.ID); err != nil {
		t.Fatalf("scan: %v", err)
	}
}

func indexCount(t *testing.T, svc *DirSyncService, dirID string) (active, deleted int) {
	t.Helper()
	var rows []*types.KBSyncFile
	if err := svc.db.Where("dir_id = ?", dirID).Find(&rows).Error; err != nil {
		t.Fatalf("list files: %v", err)
	}
	for _, r := range rows {
		if r.State == types.SyncFileStateActive {
			active++
		} else {
			deleted++
		}
	}
	return active, deleted
}

func TestDirSyncImportsNewFilesOnce(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	writeFile(t, filepath.Join(root, "a.md"), "alpha")
	writeFile(t, filepath.Join(root, "sub", "b.txt"), "beta")
	writeFile(t, filepath.Join(root, "skip.bin"), "binary")
	writeFile(t, filepath.Join(root, "node_modules", "x.md"), "ignored")

	mustScan(t, svc, dir)
	if len(ks.created) != 2 {
		t.Fatalf("created after first scan = %d, want 2 (%v)", len(ks.created), ks.created)
	}
	if active, deleted := indexCount(t, svc, dir.ID); active != 2 || deleted != 0 {
		t.Fatalf("index = %d active / %d deleted, want 2/0", active, deleted)
	}

	// 第二次扫描内容未变：不重复导入。
	mustScan(t, svc, dir)
	if len(ks.created) != 2 {
		t.Fatalf("created after unchanged scan = %d, want 2", len(ks.created))
	}
	var row types.KBSyncDir
	if err := svc.db.First(&row, "id = ?", dir.ID).Error; err != nil {
		t.Fatalf("reload dir: %v", err)
	}
	if row.LastScanFiles != 2 || row.LastScanAdded != 0 {
		t.Fatalf("stats files=%d added=%d, want files=2 added=0", row.LastScanFiles, row.LastScanAdded)
	}
}

func TestDirSyncReimportsChangedFile(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	file := filepath.Join(root, "a.md")
	writeFile(t, file, "v1")
	mustScan(t, svc, dir)

	writeFile(t, file, "v2")
	mustScan(t, svc, dir)
	if len(ks.created) != 2 {
		t.Fatalf("created = %d, want 2", len(ks.created))
	}
	if len(ks.deleted) != 1 || ks.deleted[0] != "k-a.md" {
		t.Fatalf("deleted = %v, want old k-a.md", ks.deleted)
	}
}

func TestDirSyncDeleteIsReversible(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	file := filepath.Join(root, "a.md")
	writeFile(t, file, "v1")
	mustScan(t, svc, dir)
	if err := svc.db.Exec(`INSERT INTO knowledges (id) VALUES ('k-a.md')`).Error; err != nil {
		t.Fatalf("seed knowledge: %v", err)
	}

	if err := os.Remove(file); err != nil {
		t.Fatalf("remove: %v", err)
	}
	mustScan(t, svc, dir)
	if len(ks.deleted) != 1 {
		t.Fatalf("deleted after removal = %v, want 1", ks.deleted)
	}
	if active, deleted := indexCount(t, svc, dir.ID); active != 0 || deleted != 1 {
		t.Fatalf("index = %d/%d, want 0 active / 1 deleted", active, deleted)
	}

	// 文件重新出现：复活原条目，不再导入新条目。
	writeFile(t, file, "v1")
	mustScan(t, svc, dir)
	if len(ks.created) != 1 {
		t.Fatalf("created after restore = %v, want still 1", ks.created)
	}
	if active, _ := indexCount(t, svc, dir.ID); active != 1 {
		t.Fatalf("active after restore = %d, want 1", active)
	}
}

func TestDirSyncRenameDoesNotDuplicate(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	writeFile(t, filepath.Join(root, "old.md"), "same content")
	mustScan(t, svc, dir)
	if len(ks.created) != 1 {
		t.Fatalf("created = %v, want 1", ks.created)
	}

	// 改名：内容不变，先删旧路径再写新路径。
	if err := os.Rename(filepath.Join(root, "old.md"), filepath.Join(root, "new.md")); err != nil {
		t.Fatalf("rename: %v", err)
	}
	mustScan(t, svc, dir)

	if len(ks.created) != 1 {
		t.Fatalf("created after rename = %v, want 1 (rename must not reimport)", ks.created)
	}
	if len(ks.deleted) != 0 {
		t.Fatalf("deleted after rename = %v, want 0", ks.deleted)
	}
	var row types.KBSyncFile
	if err := svc.db.Where("dir_id = ? AND path = ?", dir.ID, "new.md").First(&row).Error; err != nil {
		t.Fatalf("new path missing in index: %v", err)
	}
	if row.State != types.SyncFileStateActive || row.KnowledgeID != "k-old.md" {
		t.Fatalf("new path row = %+v, want active with same knowledge", row)
	}
}

func TestDirSyncDuplicateContentReusesExisting(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	ks.duplicate = true
	writeFile(t, filepath.Join(root, "same.md"), "identical")

	mustScan(t, svc, dir)
	var row types.KBSyncFile
	if err := svc.db.Where("dir_id = ?", dir.ID).First(&row).Error; err != nil {
		t.Fatalf("index row missing: %v", err)
	}
	if row.KnowledgeID != "existing-same.md" {
		t.Fatalf("row.KnowledgeID = %q, want the existing entry (dedupe)", row.KnowledgeID)
	}
	if row.State != types.SyncFileStateActive {
		t.Fatalf("row.State = %q, want active", row.State)
	}
}

func TestDirSyncSkipsUnreadableFile(t *testing.T) {
	svc, ks, dir, root := newDirSyncEnv(t)
	writeFile(t, filepath.Join(root, "bad.md"), "x")
	ks.failOn["bad.md"] = true
	mustScan(t, svc, dir)
	if len(ks.created) != 0 {
		t.Fatalf("created = %v, want none for failing file", ks.created)
	}
	if active, deleted := indexCount(t, svc, dir.ID); active != 0 || deleted != 0 {
		t.Fatalf("index = %d/%d, want 0/0 (no row for failed import)", active, deleted)
	}
}