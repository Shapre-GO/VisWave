
-- sudo -u postgres psql -d socialbiz -f internal/db/deleteTable.sql

-- 1. Сначала удаляем таблицы (CASCADE удалит и зависимости, индексы и внешние ключи)
DROP TABLE IF EXISTS refresh_tokens CASCADE;
DROP TABLE IF EXISTS following CASCADE;
DROP TABLE IF EXISTS users_profile CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- 2. Удаляем индексы (на всякий случай, если остались после CASCADE)
DROP INDEX IF EXISTS idx_refresh_tokens_user_id;
DROP INDEX IF EXISTS idx_following_following;
DROP INDEX IF EXISTS idx_following_follower;
DROP INDEX IF EXISTS idx_users_profile_user_id;
DROP INDEX IF EXISTS idx_users_login;
DROP INDEX IF EXISTS idx_users_email;