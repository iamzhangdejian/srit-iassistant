-- 首启埋点（v3.44）：安装维度的事件流，用于回答「新装用户多久能问出第一句」。
CREATE TABLE IF NOT EXISTS first_run_events (
    id VARCHAR(36) PRIMARY KEY,
    install_id VARCHAR(64) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    event VARCHAR(64) NOT NULL,
    step VARCHAR(32) NOT NULL DEFAULT '',
    detail TEXT NOT NULL DEFAULT '',
    occurred_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_first_run_events_install
    ON first_run_events(install_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_first_run_events_event
    ON first_run_events(event, occurred_at);
