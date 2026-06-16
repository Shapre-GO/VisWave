
CREATE TABLE IF NOT EXISTS deleted_public_files (
    url VARCHAR(500) NOT NULL,
);
CREATE TABLE IF NOT EXISTS deleted_private_files (
    keys VARCHAR(500) NOT NULL,
);
-- ================= TABLES ==================

-- ==== ТАБЛИЦА ДЛЯ ХРАНЕНИЯ ССЫЛОК НА ПУБЛИЧНЫЕ ФАЙЛЫ ====
CREATE TABLE IF NOT EXISTS public_files (
    id        BIGSERIAL PRIMARY KEY,
    title     VARCHAR(100) NOT NULL DEFAULT 'file',
    url       TEXT NOT NULL,
    size      BIGINT DEFAULT NULL,
    extension VARCHAR(40) DEFAULT NULL,

    author_id  BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
-- Хранение только приватных файлов
CREATE TABLE IF NOT EXISTS private_files (
    id BIGSERIAL PRIMARY KEY,
    file_key VARCHAR(500) NOT NULL,
    title VARCHAR(100) NOT NULL DEFAULT 'file',
    size BIGINT DEFAULT NOT NULL,
    extension VARCHAR(40) DEFAULT NOT NULL,

    author_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ==== ТАБЛИЦА ДЛЯ ХРАНЕНИЯ ТЕГОВ ====
CREATE TABLE IF NOT EXISTS hashtags (
    tag VARCHAR(40) PRIMARY KEY,
    count_used BIGINT DEFAULT 1 CHECK (count_used >= 0),
    created_at TIMESTAMPTZ DEFAULT NOW()
);


