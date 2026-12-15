DROP INDEX IF EXISTS idx_expert_packs_scope;
-- SQLite 3.35+ 支持 DROP COLUMN；更老的版本执行这条会失败，
-- 但回到旧结构只影响新加的这两个标记字段，不影响既有数据。
ALTER TABLE expert_packs DROP COLUMN seed_source;
ALTER TABLE expert_packs DROP COLUMN scope;
