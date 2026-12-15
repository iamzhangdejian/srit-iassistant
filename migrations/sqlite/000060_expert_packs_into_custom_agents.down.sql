-- 只删副本，不动 expert_packs：原表是事实来源，删掉副本后系统仍可从它重建。
DROP INDEX IF EXISTS idx_custom_agents_agent_type;
DELETE FROM custom_agents WHERE json_extract(config, '$.agent_type') = 'expert-pack';
