-- ============================================================
-- 扩展: kwd 增量升级 - MySQL
-- ============================================================
-- 重要：此文件使用幂等写法，所有语句必须可重复执行。
-- 升级时 installer 会直接执行此文件，覆盖所有历史版本变更。
-- ============================================================

-- 示例：新增字段（MySQL 不支持 IF NOT EXISTS，需用存储过程或忽略错误）
-- ALTER TABLE xy_kwd_xxx ADD COLUMN new_field varchar(255) DEFAULT '';
-- 注意：如果字段已存在 MySQL 会报错，建议用以下方式：
-- SET @sql = (SELECT IF(
--     (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME='xy_kwd_xxx' AND COLUMN_NAME='new_field') = 0,
--     'ALTER TABLE xy_kwd_xxx ADD COLUMN new_field varchar(255) DEFAULT ""',
--     'SELECT 1'));
-- PREPARE stmt FROM @sql; EXECUTE stmt; DEALLOCATE PREPARE stmt;

-- 示例：新增表
-- CREATE TABLE IF NOT EXISTS `xy_kwd_yyy` (
--     `id` bigint unsigned NOT NULL AUTO_INCREMENT PRIMARY KEY,
--     `name` varchar(100) NOT NULL DEFAULT ''
-- ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 示例：更新配置（使用 INSERT IGNORE 保证幂等）
-- INSERT IGNORE INTO xy_sys_config (`group`, `key`, `value`)
-- VALUES ('kwd', 'new_key', 'default_value');
