-- 2026-12-14 v3.57：自动化可以指定「用哪个智能体跑、检索哪些知识库」。
-- 此前每次运行都固定交给内置 WeKnora 助手、检索范围由助手默认决定，
-- 于是「让合同审阅 agent 每周一审投标文件」这类需求只能写进指令里碰运气。
ALTER TABLE automations ADD COLUMN agent_id varchar(36) NOT NULL DEFAULT '';
ALTER TABLE automations ADD COLUMN knowledge_base_ids text NOT NULL DEFAULT '[]';
