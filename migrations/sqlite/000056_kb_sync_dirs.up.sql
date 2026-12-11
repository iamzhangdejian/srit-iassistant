-- 目录增量同步（v3.45）：知识库绑定本机目录，按内容哈希去重、改动用事件驱动。
CREATE TABLE IF NOT EXISTS kb_sync_dirs (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    kb_id VARCHAR(36) NOT NULL,
    path VARCHAR(1024) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT 1,
    status VARCHAR(16) NOT NULL DEFAULT 'idle',
    last_scan_at DATETIME,
    last_scan_files INTEGER NOT NULL DEFAULT 0,
    last_scan_added INTEGER NOT NULL DEFAULT 0,
    last_scan_updated INTEGER NOT NULL DEFAULT 0,
    last_scan_deleted INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_kb_sync_dirs_kb ON kb_sync_dirs(tenant_id, kb_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_kb_sync_dirs_path ON kb_sync_dirs(tenant_id, kb_id, path);

-- 每个被同步的文件一行：path 是稳定键，hash 用来识别「改名」与「内容变没变」。
CREATE TABLE IF NOT EXISTS kb_sync_files (
    id VARCHAR(36) PRIMARY KEY,
    dir_id VARCHAR(36) NOT NULL,
    path VARCHAR(1024) NOT NULL,
    content_hash VARCHAR(64) NOT NULL,
    size BIGINT NOT NULL DEFAULT 0,
    mtime INTEGER NOT NULL DEFAULT 0,
    knowledge_id VARCHAR(36) NOT NULL DEFAULT '',
    state VARCHAR(16) NOT NULL DEFAULT 'active',
    updated_at DATETIME NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_kb_sync_files_path ON kb_sync_files(dir_id, path);
CREATE INDEX IF NOT EXISTS idx_kb_sync_files_hash ON kb_sync_files(dir_id, content_hash, state);
