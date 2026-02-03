-- Миграция: Создание начальной схемы БД ShareInfo
-- Версия: 1.0
-- Дата: 2026-02-03

CREATE TABLE IF NOT EXISTS "Profile" (
    id SERIAL PRIMARY KEY,
    login VARCHAR(50) NOT NULL UNIQUE,
    hash_password VARCHAR(255) NOT NULL,
    phone_number VARCHAR(30),
    email VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(50) NOT NULL,
    surname VARCHAR(50) NOT NULL,
    photo_link VARCHAR(255),
    birthdate DATE,
    description varchar(255),
    city VARCHAR(100),
    workplace VARCHAR(200),
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);


CREATE INDEX idx_profile_login ON "Profile"(login);
CREATE INDEX idx_profile_email ON "Profile"(email);
CREATE INDEX idx_profile_phone ON "Profile"(phone_number);


CREATE TABLE IF NOT EXISTS "Post" (
    id SERIAL PRIMARY KEY,
    id_user INTEGER REFERENCES "Profile"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    guest_name VARCHAR(100),
    title VARCHAR(200),
    photo1_link VARCHAR(255),
    photo2_link VARCHAR(255),
    photo3_link VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,
    life_period INTEGER,
    content TEXT NOT NULL,
    link VARCHAR(16) NOT NULL UNIQUE,
    is_private BOOLEAN NOT NULL DEFAULT FALSE
);


CREATE INDEX idx_post_link ON "Post"(link);
CREATE INDEX idx_post_user ON "Post"(id_user);
CREATE INDEX idx_post_created_at ON "Post"(created_at DESC);
CREATE INDEX idx_post_deleted_at ON "Post"(deleted_at);
CREATE INDEX idx_post_is_private ON "Post"(is_private);


CREATE TABLE IF NOT EXISTS "Comment" (
    id_comment SERIAL PRIMARY KEY,
    id_post INTEGER NOT NULL REFERENCES "Post"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    id_profile INTEGER REFERENCES "Profile"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    guest_name VARCHAR(100),
    content VARCHAR(500) NOT NULL,
    photo_link VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP
);


CREATE INDEX idx_comment_post ON "Comment"(id_post);
CREATE INDEX idx_comment_profile ON "Comment"(id_profile);
CREATE INDEX idx_comment_created_at ON "Comment"(created_at DESC);
CREATE INDEX idx_comment_expires_at ON "Comment"(expires_at);


CREATE TABLE IF NOT EXISTS "Post_token" (
    id SERIAL PRIMARY KEY,
    id_post INTEGER NOT NULL REFERENCES "Post"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,
    life_period INTEGER NOT NULL
);


CREATE INDEX idx_post_token_post ON "Post_token"(id_post);
CREATE INDEX idx_post_token_hash ON "Post_token"(token_hash);
CREATE INDEX idx_post_token_deleted_at ON "Post_token"(deleted_at);


CREATE TABLE IF NOT EXISTS "Comment_token" (
    id SERIAL PRIMARY KEY,
    id_comment INTEGER NOT NULL REFERENCES "Comment"(id_comment) ON UPDATE RESTRICT ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP,
    life_period INTEGER NOT NULL
);


CREATE INDEX idx_comment_token_comment ON "Comment_token"(id_comment);
CREATE INDEX idx_comment_token_hash ON "Comment_token"(token_hash);
CREATE INDEX idx_comment_token_deleted_at ON "Comment_token"(deleted_at);


CREATE TABLE IF NOT EXISTS "Notification" (
    id SERIAL PRIMARY KEY,
    id_profile INTEGER NOT NULL REFERENCES "Profile"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    post_id INTEGER REFERENCES "Post"(id) ON DELETE CASCADE,
    comment_preview TEXT,
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);


CREATE INDEX idx_notification_profile ON "Notification"(id_profile);
CREATE INDEX idx_notification_is_read ON "Notification"(is_read);
CREATE INDEX idx_notification_created_at ON "Notification"(created_at DESC);
CREATE INDEX idx_notification_type ON "Notification"(type);


CREATE TABLE IF NOT EXISTS "Folder" (
    id SERIAL PRIMARY KEY,
    id_user INTEGER NOT NULL REFERENCES "Profile"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL DEFAULT 'Новая папка',
    is_private BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX idx_folder_user ON "Folder"(id_user);
CREATE INDEX idx_folder_is_private ON "Folder"(is_private);


CREATE TABLE IF NOT EXISTS "Post_in_folder" (
    id_post INTEGER NOT NULL REFERENCES "Post"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    id_folder INTEGER NOT NULL REFERENCES "Folder"(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    PRIMARY KEY (id_post, id_folder)
);

CREATE INDEX idx_post_in_folder_post ON "Post_in_folder"(id_post);
CREATE INDEX idx_post_in_folder_folder ON "Post_in_folder"(id_folder);

INSERT INTO "Profile" (login, hash_password, email, name, surname, is_admin, created_at)
VALUES (
    'admin',
    '$2a$10$p9Ov/ahzm9W3Ef3bmhhfJufqwiIz1oaY6zUCV7vxXn6g/.uTtDC9C',
    'admin@shareinfo.ru',
    'Администратор',
    'Системы',
    TRUE,
    NOW()
) ON CONFLICT (login) DO NOTHING;

COMMENT ON TABLE "Profile" IS 'Таблица пользователей системы';
COMMENT ON TABLE "Post" IS 'Таблица постов (публичных и приватных)';
COMMENT ON TABLE "Comment" IS 'Таблица комментариев к постам';
COMMENT ON TABLE "Post_token" IS 'Токены доступа для редактирования/удаления постов';
COMMENT ON TABLE "Comment_token" IS 'Токены доступа для редактирования/удаления комментариев';
COMMENT ON TABLE "Notification" IS 'Уведомления пользователей';
COMMENT ON TABLE "Folder" IS 'Папки для организации постов';
COMMENT ON TABLE "Post_in_folder" IS 'Связь между постами и папками (многие-ко-многим)';
