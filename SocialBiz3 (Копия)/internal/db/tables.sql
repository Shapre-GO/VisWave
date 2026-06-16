-- sudo -u postgres psql -d socialbiz -f internal/db/tables.sql

-- Даём права на все таблицы
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO socialbiz_admin;

-- Даём права на последовательности (для автоинкремента id)
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO socialbiz_admin;

-- На будущее: чтобы новые таблицы тоже были доступны
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO socialbiz_admin;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO socialbiz_admin;
ALTER SCHEMA public OWNER TO socialbiz_admin;

-- ============================================================================
-- ПОЛЬЗОВАТЕЛЬСКОЕ 
-- ============================================================================

-- Таблица пользователей
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(200) NOT NULL,
    login VARCHAR(40) UNIQUE NOT NULL,
    role VARCHAR(24) DEFAULT 'user',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_login ON users(login);

-- Таблица профилей пользователей
CREATE TABLE IF NOT EXISTS users_profile (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    username VARCHAR(100) DEFAULT 'Anonym',
    avatar_url VARCHAR(500) DEFAULT 'none',
    bio VARCHAR(300) DEFAULT 'Its empty so far',
    -- Счётчики (Обновлять по операциям)
    count_follower BIGINT DEFAULT 0,
    count_following BIGINT DEFAULT 0,
    count_blogs BIGINT DEFAULT 0,
    count_posts BIGINT DEFAULT 0,
    count_topics BIGINT DEFAULT 0,
    count_photo_posts BIGINT DEFAULT 0
);

CREATE INDEX idx_users_profile_user_id ON users_profile(user_id);


-- Таблица подписок
CREATE TABLE IF NOT EXISTS following (
    follower_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    following_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    PRIMARY KEY (follower_id, following_id)
);

CREATE INDEX idx_following_follower ON following(follower_id);
CREATE INDEX idx_following_following ON following(following_id);

-- рефрешка
CREATE TABLE refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(640) NOT NULL UNIQUE,
    device_info VARCHAR(255) DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);


-- Блоги
CREATE TABLE IF NOT EXISTS users_blog (
    id            BIGSERIAL PRIMARY KEY,
    author_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    image_url     VARCHAR(500) DEFAULT '',
    title         VARCHAR(200) NOT NULL,
    content       TEXT NOT NULL,
    likes_value   BIGINT DEFAULT 0,
    comment_value BIGINT DEFAULT 0,
    views_value   BIGINT DEFAULT 0,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_blog_author  ON users_blog(author_id);
CREATE INDEX IF NOT EXISTS idx_blog_created ON users_blog(created_at DESC);

-- Посты
CREATE TABLE IF NOT EXISTS users_post (
    id            BIGSERIAL PRIMARY KEY,
    author_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    image_url     VARCHAR(500) NOT NULL,
    title         VARCHAR(200) NOT NULL,
    content       TEXT NOT NULL,
    short_desc    VARCHAR(300) DEFAULT '',
    category      TEXT[] DEFAULT '{}',
    likes_value   BIGINT DEFAULT 0,
    comment_value BIGINT DEFAULT 0,
    views_value   BIGINT DEFAULT 0,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_post_author  ON users_post(author_id);
CREATE INDEX IF NOT EXISTS idx_post_created ON users_post(created_at DESC);

-- Топики
CREATE TABLE IF NOT EXISTS users_topic (
    id            BIGSERIAL PRIMARY KEY,
    author_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title         VARCHAR(200) NOT NULL,
    content       TEXT NOT NULL,
    category      TEXT[] DEFAULT '{}',
    likes_value   BIGINT DEFAULT 0,
    comment_value BIGINT DEFAULT 0,
    views_value   BIGINT DEFAULT 0,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_topic_author  ON users_topic(author_id);
CREATE INDEX IF NOT EXISTS idx_topic_created ON users_topic(created_at DESC);

-- Фотопосты
CREATE TABLE IF NOT EXISTS users_photo_post (
    id            BIGSERIAL PRIMARY KEY,
    author_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    image_url     VARCHAR(500) NOT NULL,
    title         VARCHAR(200) NOT NULL,
    short_desc    VARCHAR(300) NOT NULL,
    category      TEXT[] DEFAULT '{}',
    likes_value   BIGINT DEFAULT 0,
    comment_value BIGINT DEFAULT 0,
    views_value   BIGINT DEFAULT 0,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_photo_author  ON users_photo_post(author_id);
CREATE INDEX IF NOT EXISTS idx_photo_created ON users_photo_post(created_at DESC);


-- Лайки
CREATE TABLE IF NOT EXISTS likes (
    id          BIGSERIAL PRIMARY KEY,
    fan_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    author_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    object_id   BIGINT NOT NULL,
    object_type VARCHAR(20) NOT NULL CHECK (object_type IN ('blog', 'post', 'topic', 'photo_post')),
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(fan_id, object_type, object_id)
);

CREATE INDEX IF NOT EXISTS idx_likes_target ON likes(object_type, object_id);
CREATE INDEX IF NOT EXISTS idx_likes_author ON likes(author_id);


-- Комментарии
CREATE TABLE IF NOT EXISTS comments (
    id          BIGSERIAL PRIMARY KEY,
    fan_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    author_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    object_id   BIGINT NOT NULL,
    object_type VARCHAR(20) NOT NULL CHECK (object_type IN ('blog', 'post', 'topic', 'photo_post')),
    content     VARCHAR(1000) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_comments_target ON comments(object_type, object_id);
CREATE INDEX IF NOT EXISTS idx_comments_author ON comments(author_id);


-- ============================================================================
-- БИЗНЕСЫ
-- ============================================================================

-- ==== Таблица для организаций 
CREATE TABLE IF NOT EXISTS organizations(
    id BIGSERIAL PRIMARY KEY,
    org_name VARCHAR(200) NULL UNIQUE,
    logo_url  VARCHAR(300) DEFAULT 'none',
    inn VARCHAR(200) NULL UNIQUE,
    kpp VARCHAR(200) NULL UNIQUE,
    orgn_orgnip BIGINT NULL UNIQUE,
    legal_address VARCHAR(300) NULL,
    access_to_places VARCHAR(20) DEFAULT 'none',
    status VARCHAR(20) NOT NULL CHECK (status IN ('active', 'closed', 'banned')) DEFAULT 'active',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_organizations_id ON organizations(id);

-- ======== Таблица для структур (разделов) организации
CREATE TABLE IF NOT EXISTS org_structures(
    id BIGSERIAL PRIMARY KEY,
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('public', 'private')),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_structures_org_id ON org_structures(org_id);

-- ======== Таблица для отделов (подразделов) организации  
CREATE TABLE IF NOT EXISTS org_sections(
    id BIGSERIAL PRIMARY KEY,
    structure_id BIGINT NOT NULL REFERENCES org_structures(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('public', 'private', 'limited')),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_section_structure_id ON org_sections(structure_id);

-- ==== Члены организации в целом, а также их роли в данной организации.
-- ==== Роли в данном случае распространяются на пределы всех организации.
CREATE TABLE IF NOT EXISTS org_members(
    org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL DEFAULT 'new user',
    role VARCHAR(20) NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    created_at  TIMESTAMPTZ DEFAULT NOW(),

    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_members_org_id ON org_members(org_id); -- Проверить используется ли и удалить
CREATE INDEX IF NOT EXISTS idx_members_user_id ON org_members(user_id); 

-- ======== ЧЛЕНЫ ПРИВАТНЫХ СТРУКТУР
CREATE TABLE IF NOT EXISTS org_structure_members(
    structure_id BIGINT NOT NULL REFERENCES org_structures(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL CHECK (role IN ('moderator', 'member')),
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (structure_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_structure_members_structure_id 
    ON org_structure_members(structure_id);

-- ======== ЧЛЕНЫ СЕКЦИИ
CREATE TABLE IF NOT EXISTS org_section_members(
    section_id BIGINT NOT NULL REFERENCES org_sections(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(20) NOT NULL CHECK (role IN ('tutor', 'editor', 'member')),
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (section_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_section_members_section_id 
    ON org_section_members(section_id);


-- ==== КАНАЛЫ 
CREATE TABLE IF NOT EXISTS org_chat_channels(
    id BIGSERIAL PRIMARY KEY,
    org_id BIGINT NOT NULL,
    -- Если NULL -> это Главный канал (папка). Если указан ID -> это комната (топик) внутри главного канала
    parent_id BIGINT NULL REFERENCES org_chat_channels(id) ON DELETE CASCADE, 
    is_main_room BOOLEAN NOT NULL DEFAULT false, 

    name VARCHAR(60) NOT NULL DEFAULT 'new',
    type VARCHAR(20) NOT NULL CHECK (type IN ('public', 'private')),
    avatar_url VARCHAR(300) DEFAULT 'none', -- Будет заполнен ТОЛЬКО у главных каналов
    
    -- Контекст (заполняется ТОЛЬКО у Главных каналов, у комнат тут будут NULL)
    organization_id BIGINT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    structure_id BIGINT NULL REFERENCES org_structures(id) ON DELETE CASCADE,
    section_id BIGINT NULL REFERENCES org_sections(id) ON DELETE CASCADE,
    
    last_message_id BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Проверка: у комнат (parent_id IS NOT NULL) не должно быть прямых привязок к сущностям, они наследуют их от родителя
    CONSTRAINT check_channel_logic CHECK (
        (parent_id IS NULL AND num_nonnulls(organization_id, structure_id, section_id) = 1) OR
        (parent_id IS NOT NULL AND organization_id IS NULL AND structure_id IS NULL AND section_id IS NULL)
    )

);
-- Чтобы избежать дублей главных каналов
CREATE UNIQUE INDEX IF NOT EXISTS idx_org_main_channel
    ON org_chat_channels (org_id, organization_id, structure_id, section_id)
    NULLS NOT DISTINCT -- Нулл тоже значение
    WHERE parent_id IS NULL;
-- Исключаем возможность создания нескольких главных комнат
CREATE UNIQUE INDEX IF NOT EXISTS idx_org_main_room
    ON org_chat_channels (parent_id)
    WHERE parent_id IS NOT NULL AND is_main_room = true;

CREATE INDEX IF NOT EXISTS idx_org_channels ON org_chat_channels(org_id) WHERE parent_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_org_room ON org_chat_channels(org_id) WHERE parent_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_channels_parent_id ON org_chat_channels(parent_id);

-- ======== MESSAGE
CREATE TABLE IF NOT EXISTS org_messages(
    id BIGSERIAL PRIMARY KEY,
    channel_id BIGINT NOT NULL REFERENCES org_chat_channels(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text_content VARCHAR(1000) DEFAULT 'none',
    --file_url VARCHAR(300) DEFAULT 'none', Выносим в отдельную таблицу файлов
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_org_messages_channel_id ON org_messages(channel_id, id);

-- ======== FILES FOR MESSAGE
CREATE TABLE org_message_files (
    id BIGSERIAL PRIMARY KEY ,
    message_id BIGINT NOT NULL REFERENCES org_messages(id),
    file_name VARCHAR(255),
    file_path VARCHAR(300),
    file_size BIGINT NOT NULL,
    file_type VARCHAR(20),

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_org_message_files_message_id ON org_message_files(message_id);

-- ======== CHAT MEMBER
CREATE TABLE IF NOT EXISTS org_chat_members(
    chat_id BIGINT NOT NULL REFERENCES org_chat_channels(id),
    user_id BIGINT NOT NULL REFERENCES users(id),
    last_message_id BIGINT NOT NULL DEFAULT 0,

    PRIMARY KEY (chat_id, user_id)
);
