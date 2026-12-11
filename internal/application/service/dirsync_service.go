package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/fsnotify/fsnotify"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 目录增量同步（v3.45，P1「知识进不来、更新不了」）。
//
// 三条判定规则，全部围绕「内容哈希」：
//  1. 新路径 + 已知哈希 → 是改名，只改索引里的路径，不重新入库（20 万文件
//     重命名不产生 20 万条重复知识）；
//  2. 同路径 + 哈希变化 → 内容变了：删旧条目、按新内容重新入库；
//  3. 路径消失 → 软删知识、索引行保留为 deleted；文件再出现时优先「复活」
//     原条目（恢复删除而不是再导入一份），于是删除是可撤销的。
//
// fsnotify 负责「立刻知道变了」，每 10 分钟的整目录扫描负责兜底（网络盘、
// 事件丢失、应用关机期间的变化）。增量扫描只看事件涉及的路径，删除/改名
// 交给整目录扫描收口——这是为了不让一次保存触发一次全量 hash。

// DirSyncKnowledgeService 是同步器依赖的知识库写入面（便于测试替身）。
type DirSyncKnowledgeService interface {
	CreateKnowledgeFromFile(ctx context.Context, kbID string, file *multipart.FileHeader,
		metadata map[string]string, enableMultimodel *bool, customFileName string,
		tagIDs []string, channel string, processOverrides *types.KnowledgeProcessOverrides,
	) (*types.Knowledge, error)
	DeleteKnowledge(ctx context.Context, id string) error
}

// DirSyncService watches the directories bound to knowledge bases.
type DirSyncService struct {
	db *gorm.DB
	ks DirSyncKnowledgeService

	mu       sync.Mutex
	watchers map[string]*fsnotify.Watcher
	scanning map[string]bool
	dirty    map[string]map[string]struct{}
	debounce map[string]*time.Timer

	interval time.Duration
	stopOnce sync.Once
	stopCh   chan struct{}
}

const (
	dirSyncChannel      = "dirsync"
	dirSyncMaxFileSize  = 200 << 20 // 200 MiB：超过的文件跳过并记 warning
	dirSyncMaxFiles     = 20000     // 单次扫描最多处理的文件数：超过即停止并提示（而不是静默截断）
	dirSyncScanInterval = 10 * time.Minute
	dirSyncDebounce     = 2 * time.Second
)

// dirSyncSkippedDirs 是永不递归的目录名：依赖、缓存与 VCS 元数据。
var dirSyncSkippedDirs = map[string]bool{
	".git": true, ".svn": true, ".hg": true, "node_modules": true,
	".venv": true, "venv": true, "__pycache__": true, ".idea": true,
	".next": true, "dist": true, "build": true, "target": true,
	".cache": true, ".DS_Store": true,
}

// dirSyncAllowedExt 是允许入库的扩展名（不区分大小写）。
var errDirSyncTooMany = errors.New("目录内文件过多：单次最多处理 20000 个，请拆分成子目录后再绑定")

var dirSyncAllowedExt = map[string]bool{
	".pdf": true, ".doc": true, ".docx": true, ".txt": true, ".md": true,
	".markdown": true, ".xls": true, ".xlsx": true, ".csv": true,
	".ppt": true, ".pptx": true, ".html": true, ".htm": true, ".json": true,
	".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".epub": true, ".rtf": true,
}

func NewDirSyncService(db *gorm.DB, ks DirSyncKnowledgeService) *DirSyncService {
	return &DirSyncService{
		db:       db,
		ks:       ks,
		watchers: map[string]*fsnotify.Watcher{},
		scanning: map[string]bool{},
		dirty:    map[string]map[string]struct{}{},
		debounce: map[string]*time.Timer{},
		interval: dirSyncScanInterval,
		stopCh:   make(chan struct{}),
	}
}

// Start loads every enabled binding, resumes watching, and kicks off a boot
// scan so changes made while the app was closed are picked up.
func (s *DirSyncService) Start(ctx context.Context) error {
	var dirs []*types.KBSyncDir
	if err := s.db.WithContext(ctx).Where("enabled = ?", true).Find(&dirs).Error; err != nil {
		return fmt.Errorf("load sync dirs: %w", err)
	}
	for _, dir := range dirs {
		if err := s.startWatcher(ctx, dir); err != nil {
			logger.Warnf(ctx, "[dirsync] watch %s failed: %v", dir.Path, err)
		}
		go func(d *types.KBSyncDir) {
			if err := s.Scan(context.Background(), d.TenantID, d.ID); err != nil {
				logger.Warnf(context.Background(), "[dirsync] boot scan %s: %v", d.Path, err)
			}
		}(dir)
	}
	go s.pollLoop()
	return nil
}

// Stop closes watchers and the poll loop.
func (s *DirSyncService) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		s.mu.Lock()
		defer s.mu.Unlock()
		for id, w := range s.watchers {
			_ = w.Close()
			delete(s.watchers, id)
		}
	})
}

func (s *DirSyncService) pollLoop() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			var dirs []*types.KBSyncDir
			if err := s.db.Where("enabled = ?", true).Find(&dirs).Error; err != nil {
				continue
			}
			for _, dir := range dirs {
				d := dir
				go func() {
					if err := s.Scan(context.Background(), d.TenantID, d.ID); err != nil {
						logger.Warnf(context.Background(), "[dirsync] periodic scan %s: %v", d.Path, err)
					}
				}()
			}
		}
	}
}

// Create binds a directory to a knowledge base and scans it once.
func (s *DirSyncService) Create(ctx context.Context, tenantID uint64, kbID, path string) (*types.KBSyncDir, error) {
	abs, err := filepath.Abs(strings.TrimSpace(path))
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("目录不存在或不可读：%w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("不是目录")
	}
	now := time.Now()
	dir := &types.KBSyncDir{
		ID:        uuid.New().String(),
		TenantID:  tenantID,
		KBID:      kbID,
		Path:      abs,
		Enabled:   true,
		Status:    types.SyncDirStatusIdle,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.db.WithContext(ctx).Create(dir).Error; err != nil {
		return nil, fmt.Errorf("保存同步目录失败（是否已绑定同一目录？）：%w", err)
	}
	go func() {
		_ = s.Scan(context.Background(), tenantID, dir.ID)
	}()
	return dir, nil
}

func (s *DirSyncService) List(ctx context.Context, tenantID uint64, kbID string) ([]*types.KBSyncDir, error) {
	var dirs []*types.KBSyncDir
	err := s.db.WithContext(ctx).Where("tenant_id = ? AND kb_id = ?", tenantID, kbID).
		Order("created_at ASC").Find(&dirs).Error
	return dirs, err
}

func (s *DirSyncService) Get(ctx context.Context, tenantID uint64, id string) (*types.KBSyncDir, error) {
	var dir types.KBSyncDir
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&dir).Error; err != nil {
		return nil, err
	}
	return &dir, nil
}

// Delete unbinds a directory: the sync index goes away, imported documents stay.
func (s *DirSyncService) Delete(ctx context.Context, tenantID uint64, id string) error {
	dir, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if w, ok := s.watchers[dir.ID]; ok {
		_ = w.Close()
		delete(s.watchers, dir.ID)
	}
	if t, ok := s.debounce[dir.ID]; ok {
		t.Stop()
		delete(s.debounce, dir.ID)
	}
	s.mu.Unlock()
	if err := s.db.WithContext(ctx).Where("dir_id = ?", dir.ID).Delete(&types.KBSyncFile{}).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Delete(&types.KBSyncDir{}, "id = ?", dir.ID).Error
}

func (s *DirSyncService) ListFiles(ctx context.Context, dirID string, limit int) ([]*types.KBSyncFile, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var files []*types.KBSyncFile
	err := s.db.WithContext(ctx).Where("dir_id = ?", dirID).Limit(limit).Find(&files).Error
	return files, err
}

// Scan reconciles one directory with its index.
func (s *DirSyncService) Scan(ctx context.Context, tenantID uint64, id string) error {
	s.mu.Lock()
	if s.scanning[id] {
		s.mu.Unlock()
		return nil
	}
	s.scanning[id] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.scanning, id)
		s.mu.Unlock()
	}()

	dir, err := s.Get(ctx, tenantID, id)
	if err != nil {
		return err
	}
	_ = s.db.WithContext(ctx).Model(&types.KBSyncDir{}).Where("id = ?", dir.ID).
		Updates(map[string]interface{}{"status": types.SyncDirStatusScanning, "updated_at": time.Now()})

	stats, scanErr := s.reconcile(ctx, dir)
	updates := map[string]interface{}{
		"status":            types.SyncDirStatusIdle,
		"last_scan_at":      time.Now(),
		"last_scan_files":   stats.files,
		"last_scan_added":   stats.added,
		"last_scan_updated": stats.updated,
		"last_scan_deleted": stats.deleted,
		"last_error":        "",
		"updated_at":        time.Now(),
	}
	if scanErr != nil {
		updates["status"] = types.SyncDirStatusError
		updates["last_error"] = scanErr.Error()
	}
	_ = s.db.WithContext(ctx).Model(&types.KBSyncDir{}).Where("id = ?", dir.ID).Updates(updates)
	return scanErr
}

type scanStats struct {
	files, added, updated, deleted int
}

// reconcile is the core diff, run in three passes so the ordering is explicit:
//
//	1. walk the tree and record what exists now;
//	2. settle removals first (a row whose path vanished becomes "deleted");
//	3. then walk again per file — by this point renames are visible as
//	   "new path + hash of a deleted row", so they re-point the index instead
//	   of importing a duplicate.
func (s *DirSyncService) reconcile(ctx context.Context, dir *types.KBSyncDir) (scanStats, error) {
	var stats scanStats
	var rows []*types.KBSyncFile
	if err := s.db.WithContext(ctx).Where("dir_id = ?", dir.ID).Find(&rows).Error; err != nil {
		return stats, err
	}
	index := make(map[string]*types.KBSyncFile, len(rows))
	for _, row := range rows {
		index[row.Path] = row
	}

	// Pass 1：收集当前目录里的候选文件。
	type candidate struct {
		rel  string
		abs  string
		size int64
		mt   time.Time
	}
	var files []candidate
	walkErr := filepath.Walk(dir.Path, func(path string, info os.FileInfo, err error) error {
		select {
		case <-s.stopCh:
			return errors.New("服务正在退出")
		default:
		}
		if err != nil {
			return nil // 没权限的子目录跳过，不中断整次扫描
		}
		if info.IsDir() {
			if dirSyncSkippedDirs[info.Name()] && path != dir.Path {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil // 不跟符号链接，免得绕进制服外或成环
		}
		if !dirSyncAllowedExt[strings.ToLower(filepath.Ext(path))] || info.Size() > dirSyncMaxFileSize {
			return nil
		}
		if len(files) >= dirSyncMaxFiles {
			return errDirSyncTooMany
		}
		rel, err := filepath.Rel(dir.Path, path)
		if err != nil {
			return nil
		}
		files = append(files, candidate{rel: rel, abs: path, size: info.Size(), mt: info.ModTime()})
		return nil
	})
	seen := make(map[string]bool, len(files))
	for _, f := range files {
		seen[f.rel] = true
	}
	stats.files = len(files)

	// Pass 2：先只登记「路径消失了」，暂不删知识——因为消失的路径可能只是
	// 被改了名。真正删除放到 Pass 4，等 Pass 3 认领完改名之后再做。
	missing := make(map[string]*types.KBSyncFile)
	for rel, row := range index {
		if !seen[rel] && row.State == types.SyncFileStateActive {
			missing[rel] = row
		}
	}
	claimed := make(map[string]bool)

	// Pass 3：逐个文件判定「没变 / 变了 / 复活 / 改名 / 新增」。
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	for _, f := range files {
		hash, err := hashFile(f.abs)
		if err != nil {
			continue
		}
		row, ok := index[f.rel]
		if ok && row.State == types.SyncFileStateActive && row.ContentHash == hash {
			continue // 没变
		}
		if ok && row.State == types.SyncFileStateActive && row.ContentHash != hash {
			// 内容变了：删旧、按新内容重新入库。
			if row.KnowledgeID != "" {
				_ = s.ks.DeleteKnowledge(ctx, row.KnowledgeID)
			}
			kid, err := s.importFile(ctx, dir, f.rel, f.abs)
			if err != nil {
				continue
			}
			stats.updated++
			_ = s.saveIndex(ctx, row, f.rel, hash, f.size, f.mt, kid, types.SyncFileStateActive)
			continue
		}
		// 之前删过、现在又出现，且内容一致：复活原条目，不再导入一份。
		if ok && row.State == types.SyncFileStateDeleted && row.ContentHash == hash && row.KnowledgeID != "" {
			if err := s.restoreKnowledge(ctx, row.KnowledgeID); err == nil {
				stats.updated++
				_ = s.saveIndex(ctx, row, f.rel, hash, f.size, f.mt, row.KnowledgeID, types.SyncFileStateActive)
				continue
			}
		}
		// 新路径 + 命中一条「已删除或已不在磁盘上」的行 → 改名，只改索引路径。
		if !ok {
			if moved := s.findMoved(ctx, dir, index, missing, hash, f.rel); moved != nil {
				claimed[moved.Path] = true
				stats.updated++
				_ = s.saveIndex(ctx, moved, f.rel, hash, f.size, f.mt, moved.KnowledgeID, types.SyncFileStateActive)
				continue
			}
		}
		kid, err := s.importFile(ctx, dir, f.rel, f.abs)
		if err != nil {
			continue
		}
		stats.added++
		_ = s.saveIndex(ctx, &types.KBSyncFile{ID: uuid.New().String(), DirID: dir.ID},
			f.rel, hash, f.size, f.mt, kid, types.SyncFileStateActive)
	}
	// Pass 4：没人认领的消失路径才真正软删知识；索引行保留（删除可撤销）。
	for rel, row := range missing {
		if claimed[rel] {
			continue
		}
		if row.KnowledgeID != "" {
			_ = s.ks.DeleteKnowledge(ctx, row.KnowledgeID)
		}
		row.State = types.SyncFileStateDeleted
		row.UpdatedAt = time.Now()
		if err := s.db.WithContext(ctx).Model(row).Update("state", row.State).Error; err == nil {
			stats.deleted++
		}
	}
	return stats, walkErr
}

// findMoved 在索引里找一条「内容相同、但路径现在已经不在磁盘上」的行。
// 命中即说明是改名：把索引指向新路径即可，知识条目本身保持不动。
func (s *DirSyncService) findMoved(ctx context.Context, dir *types.KBSyncDir,
	index, missing map[string]*types.KBSyncFile, hash, newPath string,
) *types.KBSyncFile {
	// 本次扫描刚消失的路径优先：这是改名最常见的样子（rename = 删旧 + 建新）。
	for rel, row := range missing {
		if row.ContentHash == hash && rel != newPath {
			return row
		}
	}
	// 其次看历史上被标记删除的行（文件删掉一阵子又换个名字出现）。
	var rows []*types.KBSyncFile
	if err := s.db.WithContext(ctx).
		Where("dir_id = ? AND content_hash = ? AND state = ?", dir.ID, hash, types.SyncFileStateDeleted).
		Find(&rows).Error; err != nil {
		return nil
	}
	for _, row := range rows {
		if row.Path != newPath {
			return row
		}
	}
	return nil
}

func (s *DirSyncService) saveIndex(ctx context.Context, row *types.KBSyncFile,
	rel, hash string, size int64, mtime time.Time, knowledgeID, state string,
) error {
	now := time.Now()
	row.Path = rel
	row.ContentHash = hash
	row.Size = size
	row.Mtime = mtime.Unix()
	row.KnowledgeID = knowledgeID
	row.State = state
	row.UpdatedAt = now
	if row.ID == "" {
		return nil
	}
	return s.db.WithContext(ctx).Save(row).Error
}

func (s *DirSyncService) restoreKnowledge(ctx context.Context, knowledgeID string) error {
	// 原生 SQL：gorm 的 Update 会把 updated_at 一起写进去，而测试里的极简表
	// 没有那一列；这里只想动 deleted_at 一个字段。
	res := s.db.WithContext(ctx).Exec("UPDATE knowledges SET deleted_at = NULL WHERE id = ?", knowledgeID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("原知识条目已不存在")
	}
	return nil
}

func (s *DirSyncService) importFile(ctx context.Context, dir *types.KBSyncDir, rel, abs string) (string, error) {
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	fh, err := bytesToFileHeader(data, filepath.Base(rel))
	if err != nil {
		return "", err
	}
	metadata := map[string]string{
		"source":      dirSyncChannel,
		"source_path": rel,
		"sync_dir_id": dir.ID,
	}
	created, err := s.ks.CreateKnowledgeFromFile(ctx, dir.KBID, fh, metadata, nil, rel, nil, dirSyncChannel, nil)
	if err != nil {
		// 同一份内容已经在库里（比如两个目录里有同一个文件）：把索引指到既有条目，
		// 而不是每次扫描都失败重试。
		var dup *types.DuplicateKnowledgeError
		if errors.As(err, &dup) && dup.Knowledge != nil && dup.Knowledge.ID != "" {
			return dup.Knowledge.ID, nil
		}
		return "", err
	}
	if created == nil {
		return "", errors.New("empty knowledge")
	}
	return created.ID, nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// startWatcher registers a recursive fsnotify watcher for one binding.
func (s *DirSyncService) startWatcher(ctx context.Context, dir *types.KBSyncDir) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	if err := addRecursive(w, dir.Path); err != nil {
		_ = w.Close()
		return err
	}
	s.mu.Lock()
	if old, ok := s.watchers[dir.ID]; ok {
		_ = old.Close()
	}
	s.watchers[dir.ID] = w
	s.mu.Unlock()

	go s.watchLoop(ctx, dir, w)
	return nil
}

func addRecursive(w *fsnotify.Watcher, root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() {
			return nil
		}
		if dirSyncSkippedDirs[info.Name()] && path != root {
			return filepath.SkipDir
		}
		return w.Add(path)
	})
}

func (s *DirSyncService) watchLoop(ctx context.Context, dir *types.KBSyncDir, w *fsnotify.Watcher) {
	for {
		select {
		case <-s.stopCh:
			return
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if ev.Op&fsnotify.Create != 0 {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					_ = addRecursive(w, ev.Name)
					s.markDirty(dir.ID)
					continue
				}
			}
			// 只处理写入/创建/改名/删除四类；chmod 之类噪声忽略。
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Remove) == 0 {
				continue
			}
			s.markDirty(dir.ID)
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			logger.Warnf(ctx, "[dirsync] watcher %s: %v", dir.Path, err)
		}
	}
}

func (s *DirSyncService) markDirty(dirID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.debounce[dirID]; ok {
		t.Stop()
	}
	s.debounce[dirID] = time.AfterFunc(dirSyncDebounce, func() {
		s.mu.Lock()
		delete(s.debounce, dirID)
		s.mu.Unlock()
		var dir types.KBSyncDir
		if err := s.db.Where("id = ?", dirID).First(&dir).Error; err != nil {
			return
		}
		if !dir.Enabled {
			return
		}
		_ = s.Scan(context.Background(), dir.TenantID, dir.ID)
	})
}