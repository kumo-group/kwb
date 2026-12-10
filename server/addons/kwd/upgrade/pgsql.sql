-- ============================================================
-- 扩展: kwd 增量升级 - PostgreSQL
-- ============================================================
-- 重要：此文件使用幂等写法，所有语句必须可重复执行。
-- 升级时 installer 会直接执行此文件，覆盖所有历史版本变更。
-- ============================================================

-- 示例：新增字段（IF NOT EXISTS 保证幂等）
-- ALTER TABLE xy_kwd_xxx ADD COLUMN IF NOT EXISTS new_field varchar(255) DEFAULT '';

-- 示例：新增索引
-- CREATE INDEX IF NOT EXISTS idx_kwd_xxx_field ON xy_kwd_xxx(field_name);

-- 示例：新增表（CREATE TABLE IF NOT EXISTS 保证幂等）
-- CREATE TABLE IF NOT EXISTS xy_kwd_yyy (
--     id bigserial PRIMARY KEY,
--     name varchar(100) NOT NULL DEFAULT ''
-- );

-- 示例：更新配置（使用 ON CONFLICT 保证幂等）
-- INSERT INTO xy_sys_config (group, key, value)
-- VALUES ('kwd', 'new_key', 'default_value')
-- ON CONFLICT (group, key) DO NOTHING;
