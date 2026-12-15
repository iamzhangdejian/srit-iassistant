-- 移除岗位专家包功能（v3.76）
--
-- 000058 建了 expert_packs，000059/000060 又把它并入 custom_agents。
-- 功能整体下线后这两步都是死代码：留着表只会让后接手的人以为还有人在用它。
--
-- 顺序：先删 custom_agents 里的副本（000060 写入的 agent_type='expert-pack'），
-- 再删老表。

DELETE FROM custom_agents WHERE json_extract(config, '$.agent_type') = 'expert-pack';

DROP INDEX IF EXISTS idx_custom_agents_agent_type;
DROP INDEX IF EXISTS idx_expert_packs_scope;
DROP INDEX IF EXISTS idx_expert_packs_tenant;
DROP TABLE IF EXISTS expert_packs;
