-- 知识库检索质量评测（v3.44）：
-- questions 是人工维护的黄金问题；runs/items 是一条运行轨迹与逐题结果。
CREATE TABLE IF NOT EXISTS knowledge_eval_questions (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    kb_id VARCHAR(36) NOT NULL,
    question TEXT NOT NULL,
    gold_answer TEXT NOT NULL DEFAULT '',
    gold_chunk_ids TEXT NOT NULL DEFAULT '[]',
    gold_knowledge_ids TEXT NOT NULL DEFAULT '[]',
    note TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_knowledge_eval_questions_kb
    ON knowledge_eval_questions(tenant_id, kb_id);

CREATE TABLE IF NOT EXISTS knowledge_eval_runs (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    kb_id VARCHAR(36) NOT NULL,
    status VARCHAR(16) NOT NULL,
    top_k INTEGER NOT NULL DEFAULT 5,
    total INTEGER NOT NULL DEFAULT 0,
    hits INTEGER NOT NULL DEFAULT 0,
    mrr REAL NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT '',
    started_at DATETIME NOT NULL,
    finished_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_knowledge_eval_runs_kb
    ON knowledge_eval_runs(tenant_id, kb_id, started_at);

CREATE TABLE IF NOT EXISTS knowledge_eval_items (
    id VARCHAR(36) PRIMARY KEY,
    run_id VARCHAR(36) NOT NULL,
    question_id VARCHAR(36) NOT NULL DEFAULT '',
    question TEXT NOT NULL,
    hit INTEGER NOT NULL DEFAULT 0,
    rank INTEGER NOT NULL DEFAULT 0,
    matched_chunk_id VARCHAR(64) NOT NULL DEFAULT '',
    matched_title TEXT NOT NULL DEFAULT '',
    top_titles TEXT NOT NULL DEFAULT '[]',
    error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_knowledge_eval_items_run
    ON knowledge_eval_items(run_id);
