-- ============================================================================
-- СЛОЙ 1: ЯДРО: БАЗОВЫЕ ТАБЛИЦЫ
-- ============================================================================

-- [Таблица 1]: Глобальный справочник ролей пользователей в чатах
CREATE TABLE IF NOT EXISTS chat_roles (
    user_role   VARCHAR(20) PRIMARY KEY,
    role_rank   INT NOT NULL DEFAULT 1 CHECK(role_rank >= 1),
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- [Таблица 2]: Единый сквозной генератор идентификаторов для абсолютно всех чатов
CREATE TABLE IF NOT EXISTS chats (
    id              BIGSERIAL PRIMARY KEY,
    last_message_id BIGINT NOT NULL DEFAULT 0 CHECK(last_message_id >= 0),
    creator_id      BIGINT NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_chats_last_message ON chats(last_message_id DESC);
-- ============================================================================
-- СЛОЙ 2: БАЗОВЫЙ СЛОЙ КОММУНИКАЦИИ (Сообщения и Участники)
-- ============================================================================

-- [Таблица 3]: Связующая таблица для сквозного поиска чатов пользователя и счетчиков прочитанного
CREATE TABLE IF NOT EXISTS chat_participants (
    chat_id      BIGINT REFERENCES chats(id) ON DELETE CASCADE,
    target_type  VARCHAR(20) NOT NULL 
        CHECK (target_type IN ('p2p', 'group_chat', 'channel', 'org_channel', 'room')),
    member_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    member_role  VARCHAR(20) DEFAULT NULL REFERENCES chat_roles(role) ON DELETE SET DEFAULT,
    last_read_id BIGINT NOT NULL DEFAULT 0 CHECK (last_read_id >= 0),
    
    UNIQUE(member_id, chat_id) 
);

-- Индекс для оптимизации поиска активных чатов (исключая гостей/заявки)
CREATE INDEX IF NOT EXISTS idx_chat_participants_search_chats
    ON chat_participants(member_role)
    WHERE member_role != 'guest';


-- [Таблица 4]: Универсальная таблица хранения сообщений для всех типов сущностей
CREATE TABLE IF NOT EXISTS messages (
    id           BIGSERIAL PRIMARY KEY,
    chat_id      BIGINT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    text_content VARCHAR(1000),
    sender_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    updated_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

-- Составной индекс для моментальной выгрузки и пагинации истории переписки
CREATE INDEX IF NOT EXISTS idx_chat_messages 
    ON messages(chat_id, id);


CREATE TABLE IF NOT EXISTS message_files (
    message_id BIGINT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    file_id BIGINT NOT NULL REFERENCES private_files(id) ON DELETE CASCADE,

    PRIMARY KEY(message_id, file_id)
);

-- ============================================================================
-- СЛОЙ 3: РЕАЛИЗАЦИЯ ВИДОВ ЧАТОВ (Личные переписки, Группы, Каналы)
-- ============================================================================

-- ----------------------------------------------------------------------------
-- СЕКЦИЯ А: Личные сообщения (P2P)
-- ----------------------------------------------------------------------------

-- [Таблица 5]: Сателлит для связи двух пользователей в приватный диалог
CREATE TABLE IF NOT EXISTS chat_p2p (
    id       BIGINT PRIMARY KEY REFERENCES chats(id) ON DELETE CASCADE,
    a_member BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    b_member BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    CONSTRAINT check_unique_p2p CHECK (a_member < b_member),
    UNIQUE (a_member, b_member)
);



-- ----------------------------------------------------------------------------
-- СЕКЦИЯ Б: Групповые чаты (Разделение метаданных и заявок)
-- ----------------------------------------------------------------------------

-- [Таблица 6]: Профиль группового чата (название, аватарка, настройки приватности)
CREATE TABLE IF NOT EXISTS chat_groups_meta (
    chat_id        BIGINT NOT NULL UNIQUE REFERENCES chats(id) ON DELETE CASCADE,
    title          VARCHAR(60) NOT NULL DEFAULT 'New Group',
    avatar_file_id BIGINT NULL REFERENCES public_files(id) ON DELETE SET NULL,
    description    VARCHAR(300) NULL,
    type_access    VARCHAR(20) NOT NULL CHECK (type_access IN('public', 'private'))
);

-- [Таблица 7]: Очередь заявок на вступление в приватные группы
CREATE TABLE IF NOT EXISTS chat_groups_applications (
    group_id  BIGINT REFERENCES chat_groups_meta(chat_id) ON DELETE CASCADE,
    member_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    
    UNIQUE (group_id, member_id)
);


-- ----------------------------------------------------------------------------
-- СЕКЦИЯ В: Каналы и Вложенные комнаты (Многоуровневая структура)
-- ----------------------------------------------------------------------------

-- [Таблица 8]: Глобальный профиль информационного канала / пространства
CREATE TABLE IF NOT EXISTS chat_channels_meta (
    --id             BIGSERIAL PRIMARY KEY,
    chat_id        BIGINT NOT NULL UNIQUE REFERENCES chats(id) ON DELETE CASCADE,
    title          VARCHAR(60) NOT NULL DEFAULT 'New Channel',
    avatar_file_id BIGINT NULL REFERENCES public_files(id) ON DELETE SET NULL,
    description    VARCHAR(300) NULL,
    type_access    VARCHAR(20) NOT NULL CHECK (type_access IN('public', 'private', 'organization'))
);

-- [Таблица 9]: Очередь заявок на вступление / подписку на закрытые каналы
CREATE TABLE IF NOT EXISTS channels_applications (
    --channel_id BIGINT REFERENCES chat_channels_meta(id) ON DELETE CASCADE,
    channel_id BIGINT REFERENCES chat_channels_meta(chat_id) ON DELETE CASCADE,
    member_id  BIGINT REFERENCES users(id) ON DELETE CASCADE,
    
    UNIQUE (channel_id, member_id)
);

-- [Таблица 10]: Конкретные комнаты/подканалы внутри общего пространства канала
CREATE TABLE IF NOT EXISTS chat_channels_rooms (
    --id                 BIGSERIAL PRIMARY KEY,
    --channel_id         BIGINT NOT NULL REFERENCES chat_channels_meta(id) ON DELETE CASCADE,
    chat_id            BIGINT PRIMARY KEY REFERENCES chats(id) ON DELETE CASCADE, -- Уникальный chat_id для изоляции истории
    channel_id         BIGINT NOT NULL REFERENCES chat_channels_meta(chat_id) ON DELETE CASCADE,
    is_main            BOOLEAN NOT NULL DEFAULT FALSE,
    title              VARCHAR(30) NOT NULL DEFAULT 'New Room',
    type_access        VARCHAR(20) NOT NULL CHECK (type_access IN('public', 'private')),
    type_communication VARCHAR(20) NOT NULL CHECK (type_communication IN ('freedom', 'rights')),
    --creator_id         BIGINT NOT NULL,
    --last_message_id    BIGINT DEFAULT 0 CHECK(last_message_id >= 0),
    --created_at         TIMESTAMPTZ DEFAULT NOW(),
);
CREATE INDEX IF NOT EXISTS idx_rooms_channel_id ON chat_channels_rooms(channel_id);