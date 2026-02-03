-- Откат миграции: Удаление начальной схемы БД ShareInfo
-- Версия: 1.0
-- Дата: 2026-02-03

DROP TABLE IF EXISTS "Post_in_folder" CASCADE;
DROP TABLE IF EXISTS "Folder" CASCADE;
DROP TABLE IF EXISTS "Notification" CASCADE;
DROP TABLE IF EXISTS "Comment_token" CASCADE;
DROP TABLE IF EXISTS "Post_token" CASCADE;
DROP TABLE IF EXISTS "Comment" CASCADE;
DROP TABLE IF EXISTS "Post" CASCADE;
DROP TABLE IF EXISTS "Profile" CASCADE;