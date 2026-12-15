-- 岗位专家包并入 custom_agents（v3.75，合并第二步之三）
--
-- 经过前两步：编辑器只剩一套，expert_packs 记录已带 scope/seed_source。
-- 这一步把存储也合并：两类资产统一存在 custom_agents，用 scope 区分
-- 「工作区预置（岗位专家包）」与「个人自建（智能体）」，用 seed_source
-- 区分「YAML 内置包的覆盖行」与「运营新建」。
--
-- 为什么不删 expert_packs：迁移不可逆——回滚脚本无法把已经 UPDATE 过的
-- 行还原回扁平结构。保留原表作为事实来源，custom_agents 里的副本可以随时
-- 从它重建（Down 只删副本，不动原表）。
--
-- 编码约定：专家包在 custom_agents 里的 config.agent_type 写 'expert-pack'，
-- 这是「这是专家包」的唯一标记。它不会与智能体预设（rag-qa/wiki-qa/
-- hybrid-rag-wiki/data-analysis/custom）冲突。

INSERT OR REPLACE INTO custom_agents (
    id, name, description, avatar, is_builtin, tenant_id, created_by,
    runnable_by_viewer, config, created_at, updated_at, deleted_at
)
SELECT
    e.id,
    e.name,
    e.description,
    e.avatar,
    -- 专家包一律视为「内置资产」：它们由管理员维护、全员可见，
    -- 前端据此把它排进「岗位专家包」分组而不是「我的智能体」。
    1,
    e.tenant_id,
    '',
    1,
    json_object(
        'agent_mode', 'smart-reasoning',
        'agent_type', 'expert-pack',
        'system_prompt', e.system_prompt,
        'allowed_tools', json(e.allowed_tools),
        'kb_selection_mode', e.kb_selection_mode,
        'knowledge_bases', json('[]'),
        'temperature', e.temperature,
        'embedding_top_k', e.embedding_top_k,
        'keyword_threshold', e.keyword_threshold,
        'vector_threshold', e.vector_threshold,
        'rerank_top_k', e.rerank_top_k,
        'rerank_threshold', e.rerank_threshold,
        'mcp_selection_mode', 'none',
        'skills_selection_mode', 'none'
    ),
    e.created_at,
    e.updated_at,
    -- 停用的包保留记录但从列表隐藏，与 expert_packs 的 enabled 语义对齐。
    CASE WHEN e.enabled = 1 THEN NULL ELSE CURRENT_TIMESTAMP END
FROM expert_packs e
-- 不覆盖已存在的同 id 行：正常不会发生（两类资产 id 空间不重叠），
-- 但宁可让迁移跳过也不要把用户的智能体覆盖掉。
WHERE NOT EXISTS (
    SELECT 1 FROM custom_agents c
    WHERE c.id = e.id AND c.tenant_id = e.tenant_id
);

CREATE INDEX IF NOT EXISTS idx_custom_agents_agent_type
    ON custom_agents (json_extract(config, '$.agent_type'));
