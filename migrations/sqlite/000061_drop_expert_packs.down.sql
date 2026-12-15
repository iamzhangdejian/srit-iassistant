-- 不可逆：专家包数据已在 Up 里删除，这里只还原表结构，让 schema 版本对得上。
CREATE TABLE IF NOT EXISTS expert_packs (
    id              VARCHAR(128) PRIMARY KEY,
    tenant_id       INTEGER NOT NULL,
    name            VARCHAR(255) NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    avatar          VARCHAR(64) NOT NULL DEFAULT '',
    system_prompt   TEXT NOT NULL DEFAULT '',
    allowed_tools   TEXT NOT NULL DEFAULT '[]',
    kb_selection_mode VARCHAR(32) NOT NULL DEFAULT '',
    temperature     REAL NOT NULL DEFAULT 0,
    embedding_top_k INTEGER NOT NULL DEFAULT 0,
    keyword_threshold REAL NOT NULL DEFAULT 0,
    vector_threshold  REAL NOT NULL DEFAULT 0,
    rerank_top_k    INTEGER NOT NULL DEFAULT 0,
    rerank_threshold  REAL NOT NULL DEFAULT 0,
    enabled         INTEGER NOT NULL DEFAULT 1,
    position        INTEGER NOT NULL DEFAULT 0,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_expert_packs_tenant ON expert_packs (tenant_id, position);
