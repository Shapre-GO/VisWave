
-- ----------------------------------------------------------------------------
-- СЕКЦИЯ A: РЕАКЦИИ В РАМКАХ ПОЛЬЗОВАТЕЛЬСКОГО КОНТЕНТА
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users_content_comments (
    id BIGSERIAL PRIMARY KEY,
    content_id BIGINT NOT NULL REFERENCES users_content(id),
    commentator_id BIGINT DEFAULT NULL REFERENCES users(id) ON DELETE SET DEFAULT,
    parent_id BIGINT DEFAULT NULL REFERENCES users_content_comments(id),

    author_liked BOOLEAN DEFAULT FALSE,
    count_likes BIGINT DEFAULT 0 CHECK (count_likes >= 0),
    count_response BIGINT DEFAULT 0 CHECK (count_response >= 0),

    text_content VARCHAR(300) NULL,
    is_deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT content_cheker CHECK (
        (text_content IS NOT NULL AND is_deleted = FALSE) OR
        (text_content IS NULL AND is_deleted = TRUE)
    )
);
-- Индекс чтобы искать коментарии сразу к контенту и ответы на коментарии
CREATE INDEX idx_users_content_comments_search ON users_content_comments(content_id, parent_id);

CREATE TABLE IF NOT EXISTS users_content_comments_likes(
    comment_id BIGINT NOT NULL REFERENCES users_content_comments(id),
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(comment_id, user_id)
)


CREATE TABLE IF NOT EXISTS users_content_likes(
    content_id BIGINT NOT NULL REFERENCES users_content(id),
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(content_id, user_id)
)
-- Сюда потом можно добавить индекс чтобы смотреть статистику по времени лайков 