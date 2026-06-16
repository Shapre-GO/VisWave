


-- ================= TABLES ==================

-- ==== ПОЛЬЗОВАТЕЛИ ====
CREATE TABLE IF NOT EXISTS users (
    id         BIGSERIAL PRIMARY KEY,
    login      VARCHAR(80) UNIQUE NOT NULL,
    email      VARCHAR(100) UNIQUE NOT NULL,
    password   VARCHAR(200) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ==== ПРОФИЛЬ ПОЛЬЗОВАТЕЛЯ ====
CREATE TABLE IF NOT EXISTS users_profile (
    user_id   BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    username  VARCHAR(100),
    avatar_id BIGINT REFERENCES public_files(id) ON DELETE SET NULL,
    bio       VARCHAR(300),

    count_follower  BIGINT DEFAULT 0 CHECK (count_follower >= 0),
    count_following BIGINT DEFAULT 0 CHECK(count_following >= 0),

    count_blog  BIGINT DEFAULT 0 CHECK (count_blog >= 0),
    count_post  BIGINT DEFAULT 0 CHECK (count_post >= 0),
    count_topic BIGINT DEFAULT 0 CHECK (count_topic >= 0),
    count_pin   BIGINT DEFAULT 0 CHECK (count_pin >= 0)
);

-- ==== КОНТЕНТ ПОЛЬЗОВАТЕЛЯ ====
CREATE TABLE IF NOT EXISTS users_content (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT REFERENCES users(id) ON DELETE CASCADE,
    target_type VARCHAR(20) NOT NULL 
        CHECK (target_type IN('blog', 'post', 'topic', 'pin')),

    title        VARCHAR(200) NOT NULL,
    description  VARCHAR(300) DEFAULT NULL, -- Обязателен для: Пина
    text_content VARCHAR(2000) DEFAULT NULL, -- Обязатателен для: Поста, топика

    count_like BIGINT DEFAULT 0 CHECK (count_like >= 0),
    count_comment BIGINT DEFAULT 0 CHECK (count_comment >= 0),

    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_users_content_author_id ON users_content(author_id);

-- ============ ТАБЛИЦ ДЛЯ РАБОТЫ С ПУБЛИЧНЫМИ ФАЙЛАМИ ============

CREATE TABLE IF NOT EXISTS user_content_files (
    -- В случае удаления контента ставит нулл чтобы проще было найти потом пустышки
    content_id BIGINT REFERENCES users_content(id) ON DELETE CASCADE,
    file_id    BIGINT REFERENCES public_files(id) ON DELETE CASCADE,

    PRIMARY KEY(content_id, file_id)
);

-- ============ ТАБЛИЦЫ ТЕГОВ ДЛЯ КОНТЕНТА ============

-- child : таблица связки контента пользователя и тега
CREATE TABLE IF NOT EXISTS user_content_hashtags (
    content_id BIGINT REFERENCES users_content(id) ON DELETE CASCADE,
    hashtag_tag VARCHAR(40) REFERENCES hashtags(tag) ON DELETE CASCADE,

    PRIMARY KEY (content_id, hashtag_tag)
);
CREATE INDEX IF NOT EXISTS idx_user_content_hashtags_tag ON user_content_hashtags(hashtag_tag);


