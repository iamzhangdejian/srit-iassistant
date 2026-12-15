-- 岗位专家包并入统一实体（v3.74，合并第二步之一）
--
-- 之前专家包存在 expert_packs、自建智能体存在 custom_agents，两套表各有一套
-- 服务和编辑器。运行时两者其实是同一个 CustomAgent（由 BuildExpertPackAgent
-- 转换而来），所以只要记录自己知道「我是哪一类」，就不需要第二套表。
--
-- 这里先让 expert_packs 记录带上分类标记；写入路径统一走一个服务，
-- 后续再把存储迁到 custom_agents。

ALTER TABLE expert_packs ADD COLUMN scope VARCHAR(32) NOT NULL DEFAULT 'workspace';
ALTER TABLE expert_packs ADD COLUMN seed_source VARCHAR(32) NOT NULL DEFAULT '';

-- seed_source 记录这条记录的来源：
--   builtin  → id 在 YAML 里，本行是它的覆盖内容，删除后回落 YAML
--   custom   → 运营在界面上新建，没有 YAML 底子
--
-- 不能用 id 前缀推断：运营新建的包同样以 builtin-expert- 开头
-- （expert_pack_service.go 生成 id 时统一加这个前缀），前缀区分不了两者。
-- 老数据先留空，由 ExpertPackService 读取时按 YAML 是否存在补写。

CREATE INDEX IF NOT EXISTS idx_expert_packs_scope ON expert_packs (tenant_id, scope, position);
