package types

import "time"

// 目录同步（v3.45，P1「知识进不来、更新不了」）。
//
// 两张表的分工：
//   - kb_sync_dirs  一条 = 知识库绑定的一个本机目录，带状态与上次扫描统计；
//   - kb_sync_files 一条 = 目录里的一个文件，path 是稳定键，content_hash 用来
//     识别「内容变没变」和「同一个文件被改名」。
//
// 之所以不把同步信息塞进 knowledge.metadata：改名判定需要按 hash 反查，
// JSON 列上做这件事等于全表扫；独立表可以先走 (dir_id, hash, state) 索引。

// SyncDirStatus 是同步目录的运行状态。
const (
	SyncDirStatusIdle    = "idle"
	SyncDirStatusScanning = "scanning"
	SyncDirStatusError   = "error"
)

// KBSyncFileState 是文件在同步索引里的状态。
const (
	SyncFileStateActive  = "active"
	SyncFileStateDeleted = "deleted"
)

// KBSyncDir 是知识库绑定的一个本机目录。
type KBSyncDir struct {
	ID              string     `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	TenantID        uint64     `gorm:"column:tenant_id;not null;index" json:"tenant_id"`
	KBID            string     `gorm:"column:kb_id;not null;type:varchar(36)" json:"kb_id"`
	Path            string     `gorm:"column:path;not null;type:varchar(1024)" json:"path"`
	Enabled         bool       `gorm:"column:enabled;not null;default:true" json:"enabled"`
	Status          string     `gorm:"column:status;not null;default:'idle';type:varchar(16)" json:"status"`
	LastScanAt      *time.Time `gorm:"column:last_scan_at" json:"last_scan_at"`
	LastScanFiles   int        `gorm:"column:last_scan_files;not null;default:0" json:"last_scan_files"`
	LastScanAdded   int        `gorm:"column:last_scan_added;not null;default:0" json:"last_scan_added"`
	LastScanUpdated int        `gorm:"column:last_scan_updated;not null;default:0" json:"last_scan_updated"`
	LastScanDeleted int        `gorm:"column:last_scan_deleted;not null;default:0" json:"last_scan_deleted"`
	LastError       string     `gorm:"column:last_error;not null;default:'';type:text" json:"last_error"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (KBSyncDir) TableName() string { return "kb_sync_dirs" }

// KBSyncFile 是目录里一个文件的同步索引行。
type KBSyncFile struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	DirID       string    `gorm:"column:dir_id;not null;type:varchar(36)" json:"dir_id"`
	Path        string    `gorm:"column:path;not null;type:varchar(1024)" json:"path"`
	ContentHash string    `gorm:"column:content_hash;not null;type:varchar(64)" json:"content_hash"`
	Size        int64     `gorm:"column:size;not null;default:0" json:"size"`
	Mtime       int64     `gorm:"column:mtime;not null;default:0" json:"mtime"`
	KnowledgeID string    `gorm:"column:knowledge_id;not null;default:'';type:varchar(36)" json:"knowledge_id"`
	State       string    `gorm:"column:state;not null;default:'active';type:varchar(16)" json:"state"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (KBSyncFile) TableName() string { return "kb_sync_files" }