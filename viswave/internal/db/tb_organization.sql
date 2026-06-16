-- ============================================================================
-- СЛОЙ 1: ГЛОБАЛЬНЫЙ СПРАВОЧНИК РОЛЕЙ (Ролевая модель для изоляции прав)
-- ============================================================================

-- [Таблица 1]: Роли пользователей на уровне всей организации
CREATE TABLE IF NOT EXISTS org_roles (
    active_role   VARCHAR(20) PRIMARY KEY,
    role_rank   INT NOT NULL DEFAULT 1 CHECK(role_rank >= 1),
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- [Таблица 2]: Роли пользователей на уровне департаментов/структур
CREATE TABLE IF NOT EXISTS structure_roles (
    active_role   VARCHAR(20) PRIMARY KEY,
    role_rank   INT NOT NULL DEFAULT 1 CHECK(role_rank >= 1),
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- [Таблица 3]: Роли пользователей на уровне конкретных комнат/секций
CREATE TABLE IF NOT EXISTS section_roles (
    active_role   VARCHAR(20) PRIMARY KEY,
    role_rank   INT NOT NULL DEFAULT 1 CHECK(role_rank >= 1),
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);


-- ============================================================================
-- СЛОЙ 2: ВНУТРЕННЯЯ ИЕРАРХИЯ ОРГАНИЗАЦИЙ (Компания -> Структура -> Секция)
-- ============================================================================

-- [Таблица 4]: Основные и юридические данные компании
CREATE TABLE IF NOT EXISTS organizations (
    id               BIGSERIAL PRIMARY KEY,
    unofficial_title VARCHAR(100) NULL, -- Название до проверки
    logo_id          BIGINT REFERENCES public_files(id) ON DELETE SET NULL,
    count_member     BIGINT DEFAULT 1 CHECK (count_member >= 0),

    channel_id BIGINT,

    official_title   VARCHAR(300) NULL UNIQUE, -- Официальное название
    inn              VARCHAR(200) NULL UNIQUE,
    kpp              VARCHAR(200) NULL UNIQUE,
    orgn_orgnip      VARCHAR(20) NULL UNIQUE,
    legal_address    VARCHAR(300) NULL,

    status           VARCHAR(20) NOT NULL 
        CHECK (status IN('active', 'closed', 'banned', 'verified')) DEFAULT 'active',
    creator_id       BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS org_invite_links (
    link_hash    VARCHAR(100) PRIMARY KEY,
    org_id       BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    --target_type  VARCHAR(20) NOT NULL CHECK (target_type IN ('organization', 'structure', 'section')),
    --target_id    BIGINT NOT NULL,        -- ID компании, структуры или секции
    creator_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at   TIMESTAMPTZ NOT NULL,   -- Конкретное время, когда ссылка умрет
    usage_limit  INT NULL,               -- Макс. кол-во использований (NULL — бесконечно)
    usage_count  INT NOT NULL DEFAULT 0, -- Сколько раз уже перешли
    created_at   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_invite_links_expires_at ON invite_links(expires_at);

-- [Таблица 5]: Список сотрудников организации и их глобальные роли
CREATE TABLE IF NOT EXISTS org_members (
    org_id      BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_role   VARCHAR(20) NOT NULL DEFAULT 'member' REFERENCES org_roles(active_role) ON DELETE SET DEFAULT,
    user_name   VARCHAR(100) NULL,
    invaitor_id BIGINT NULL, -- Айди пригласившего 
    created_at  TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(org_id, user_id)
);
CREATE INDEX idx_org_members_user_id ON org_members(user_id);


-- [Таблица 6]: Департаменты / структуры внутри компании
CREATE TABLE IF NOT EXISTS org_structures (
    id         BIGSERIAL PRIMARY KEY,
    org_id     BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    channel_id BIGINT DEFAULT NULL REFERENCES org_channels(id) ON DELETE SET DEFAULT,
    title      VARCHAR(60) NOT NULL DEFAULT 'New Structure',
    types       VARCHAR(20) NOT NULL CHECK (type IN ('public', 'private')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_org_structures_org_id ON org_structures(org_id);

-- [Таблица 7]: Членство сотрудников в конкретных департаментах
CREATE TABLE IF NOT EXISTS org_structures_members (
    structure_id BIGINT NOT NULL REFERENCES org_structures(id) ON DELETE CASCADE,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_role    VARCHAR(20) NOT NULL DEFAULT 'member' REFERENCES structure_roles(active_role) ON DELETE SET DEFAULT,
    created_at   TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(structure_id, user_id)
);


-- [Таблица 8]: Конкретные рабочие группы / секции внутри департаментов
CREATE TABLE IF NOT EXISTS org_sections (
    id           BIGSERIAL PRIMARY KEY,
    org_id     BIGINT NOT NULL, 
    channel_id BIGINT DEFAULT NULL REFERENCES org_channels(id) ON DELETE SET DEFAULT,
    structure_id BIGINT NOT NULL REFERENCES org_structures(id) ON DELETE CASCADE,
    title        VARCHAR(60) NOT NULL DEFAULT 'New Section',
    types       VARCHAR(20) NOT NULL CHECK (type IN ('public', 'private', 'limited')),
    created_at   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_org_sections_structure_id ON org_sections(org_id, structure_id);

-- [Таблица 9]: Доступы сотрудников к конкретным закрытым секциям
CREATE TABLE IF NOT EXISTS org_sections_members (
    section_id BIGINT NOT NULL REFERENCES org_sections(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_role  VARCHAR(20) NOT NULL DEFAULT 'member' REFERENCES section_roles(active_role) ON DELETE SET DEFAULT,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE (section_id, user_id)
);

-- ============================================================================
-- СЛОЙ 3: ДИСТРИБУЦИЯ КАНАЛОВ ЧАТА ПО ИЕРАРХИИ СТРУКТУРЫ
-- ============================================================================

CREATE TABLE IF NOT EXISTS org_channels (
    id              BIGSERIAL PRIMARY KEY,
    org_id          BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    title           VARCHAR(60) NOT NULL DEFAULT 'New Channel',
    description     VARCHAR(300),
    avatar_url      VARCHAR(500),
    last_message_id BIGINT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_org_channel_org_id ON org_channels(org_id);

CREATE TABLE IF NOT EXISTS org_room(
    id              BIGSERIAL PRIMARY KEY,
    channel_id      BIGINT NOT NULL REFERENCES org_channels(id) ON DELETE CASCADE,
    is_main         BOOLEAN NOT NULL DEFAULT FALSE,
    title           VARCHAR(30) NOT NULL DEFAULT 'New Room',
    type_access     VARCHAR(20) NOT NULL CHECK (type_access IN('public', 'private')),
    last_message_id BIGINT NOT NULL DEFAULT 0
);
CREATE INDEX idx_org_room_channel_id ON org_room(channel_id);
CREATE INDEX idx_org_room_is_main ON org_room(channel_id) WHERE is_main = TRUE;

CREATE TABLE IF NOT EXISTS org_messages(
    id           BIGSERIAL PRIMARY KEY,
    room_id      BIGINT NOT NULL REFERENCES org_room(id) ON DELETE CASCADE,
    text_content VARCHAR(1000),
    sender_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    updated_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_org_messages ON org_messages(room_id, id);

CREATE TABLE IF NOT EXISTS org_message_files (
    message_id BIGINT NOT NULL REFERENCES org_messages(id) ON DELETE CASCADE,
    file_id BIGINT NOT NULL REFERENCES private_files(id) ON DELETE CASCADE,

    PRIMARY KEY(message_id, file_id)
);

CREATE TABLE IF NOT EXISTS org_channel_members(
    channel_id BIGINT NOT NULL REFERENCES org_channels(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    last_read_id BIGINT DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN('active', 'invisible', 'kicked')),
    -- rights
    can_write BOOLEAN NOT NULL DEFAULT TRUE,
    can_moderate BOOLEAN NOT NULL DEFAULT FALSE,

    PRIMARY KEY (channel_id, user_id)
);
CREATE INDEX idx_org_channel_members_status 
    ON org_channel_members(status) 
    WHERE status = 'active';

CREATE TABLE IF NOT EXISTS org_room_members(
    room_id BIGINT NOT NULL REFERENCES org_room(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    last_read_id BIGINT DEFAULT 0,
    
    PRIMARY KEY (room_id, user_id)
);


-- ============================================================================
-- СЛОЙ 4: МЕЖОРГАНИЗАЦИОННЫЕ КОЛЛАБОРАЦИИ (B2B Взаимодействие)
-- ============================================================================

-- [Таблица 10]: Сущность связи между двумя компаниями (Запрос / Коллаб)
CREATE TABLE IF NOT EXISTS org_collabs (
    id          BIGSERIAL PRIMARY KEY,
    a_org       BIGINT REFERENCES organizations(id) ON DELETE CASCADE,
    b_org       BIGINT REFERENCES organizations(id) ON DELETE CASCADE,
    invited_org BIGINT NOT NULL,
    status      VARCHAR(20) NOT NULL DEFAULT 'waiting' 
        CHECK (status IN ('accepted', 'waiting', 'denied', 'banned')),
    created_at  TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT check_unique_collab CHECK (a_org < b_org),
    UNIQUE (a_org, b_org)
);
CREATE INDEX idx_org_collabs_invited_org ON org_collabs(invited_org);


-- [Таблица 11]: Папки-разделы, создаваемые в рамках коллаба для совместной работы
CREATE TABLE IF NOT EXISTS collabs_structures(
    id             BIGSERIAL PRIMARY KEY,
    collab_id      BIGINT REFERENCES org_collabs(id) ON DELETE CASCADE,
    title          VARCHAR(60) NOT NULL,
    creator_org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE
);
CREATE INDEX idx_collabs_structures_collab_id ON collabs_structures(collab_id);


-- [Таблица 12]: Секции, которые Организация А расшарила в общую папку для Б
CREATE TABLE IF NOT EXISTS collabs_shared_sections(
    id            BIGSERIAL PRIMARY KEY,
    structures_id BIGINT NOT NULL REFERENCES collabs_structures(id) ON DELETE CASCADE,
    shared_org_id BIGINT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    section_id    BIGINT NOT NULL REFERENCES org_sections(id) ON DELETE CASCADE,

    UNIQUE (structures_id, section_id)
);


-- [Таблица 13]: Секции Организации Б, прикрепленные к общей папке А для получения доступа
CREATE TABLE IF NOT EXISTS collabs_attached_sections(
    structures_id BIGINT NOT NULL REFERENCES collabs_structures(id) ON DELETE CASCADE,
    section_id    BIGINT NOT NULL REFERENCES org_sections(id) ON DELETE CASCADE,
    
    UNIQUE(structures_id, section_id)
);





