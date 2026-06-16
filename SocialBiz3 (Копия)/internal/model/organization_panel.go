package model

import "time"

// ==================================== ОБЩИЕ ТИПЫ ДЛЯ ВИДИМОСТИ ===================================
type OrgChatID int64

// =================================== КАРТОЧКА ИНФЫ ОРГАНИЗАЦИИ ===================================

// Для передачи клиенту.
type OrganizationPanel struct {
	OrgInfo    OrganizationInfo `json:"org_info"`
	Structures StructuresOnType `json:"structures"`
	// Если права текущего пользователя Админские, то отображение как админ панели
}
type OrganizationInfo struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	LogoUrl   string    `json:"logo_url"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	ChatID    *int64    `json:"chat_id"`
	IsAdmin   bool      `json:"is_admin"`
	// Только чтобы достать из бд и обработать в сервисе для определения флага IsAdmin
	ActiveRole string `json:"-"`
}

// ============================ ВСЕ СТРУКТУРЫ И КАКАЯ У ЮЗЕРА ТАМ РОЛЬ =============================

// ----- ДЛЯ БД

// Для создания в бд
type CreateOrgStructure struct {
	OrgID int64  `json:"org_id"`
	Name  string `json:"name"`
	Type  string `json:"type"` // Public | Private
}

// Для парсинга с бд
type StructuresWithAllRole struct {
	OrgStructure
	StructureRole string
	ChatID        *int64
}

// ----- ДЛЯ ФРОНТА

// Единичная структура и что за инфу содержит для фронта
type PanelStructure struct {
	OrgStructure
	IsAdmin  bool           `json:"is_admin"`
	ChatID   *int64         `json:"chat_id"`
	Sections SectionsOnType `json:"sections"`
}

type StructuresOnType struct {
	PrivateStructures []PanelStructure `json:"private_structures"`
	PublicStructures  []PanelStructure `json:"public_structures"`
}

// ============================== ВСЕ СЕКЦИИ И КАКАЯ У ЮЗЕРА ТАМ РОЛЬ ==============================

// ----- ДЛЯ БД

// Для создания в бд
type CreateOrgSection struct {
	OrgID       int64  `json:"org_id"`
	StructureID int64  `json:"stucture_id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // Public | Private | Limited
}

// Для парсинга с бд
type SectionWithAllRole struct {
	ID            *int64     `json:"id"`
	StructureID   *int64     `json:"structure_id"`
	Name          *string    `json:"name"`
	Type          *string    `json:"type"` // Public | Private | Limited
	CreatedAt     *time.Time `json:"created_at,omitempty"`
	OrgRole       string
	StructureRole string
	SectionRole   string
	ChatID        *int64
}

// ----- ДЛЯ ФРОНТА

// Единичная секция и что за инфу содержит
type PanelSection struct {
	OrgSection
	IsAdmin bool   `json:"is_admin"`
	ChatID  *int64 `json:"chat_id"`
}

// Секции уже распределенные по типам для правильного отображения
type SectionsOnType struct {
	PrivateSections []PanelSection `json:"private_sections"`
	LimitedSections []PanelSection `json:"limited_sections"`
	PublicSections  []PanelSection `json:"public_sections"`
	IsAdmin         bool           `json:"is_admin"`
}

// ============================ СТРУКТУРЫ ДЛЯ УПРАВЛЕНИЯ ПОЛЬЗОВАТЕЛЯМИ ============================

// Общая структура для добавления в (Организацию, структуру, секцию)
type OrgAddMember struct {
	TargetID   int64  `json:"target_id"`   // Сюда пишем айди (орги, структуры, секции)
	TargetType string `json:"target_type"` // А тут то, что перед нами (Орга, структура, секция)
	OrgID      int64  `json:"org_id"`
	UserID     int64  `json:"user_id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
}

type OrgUserAccessRights struct {
	OrgRole       string
	StructureRole *string
	SectionRole   *string
}

// ============================= СТРУКТУРЫ ДЛЯ СОЗДАНИЯ ЧАТА ПО ТАРГЕТУ ============================

// Структура мелкая чтобы просто нажать на кнопку и чат создавался сразу
type CreateOrgTargetChatChannel struct {
	// То, что получаем от клиента
	OrgID      int64  `json:"org_id"`
	Name       string `json:"name"`
	TargetType string `json:"target_type"` // Только organization, structure, section
	TargetID   int64  `json:"target_id"` // айди самого таргета из которой обращаемся
	// Ставим в хендлере
	CurrentUserID int64 `json:"-"`
	// Определяем тип и заполняем уже на сервисе
	OrganizationID *int64 `json:"-"`
	StructureID    *int64 `json:"-"`
	SectionID      *int64 `json:"-"`
}

// ------------------------------------------------/
// ------------------------------------------------/
// ---- ВСЁ СТАРОЕ МБ ПРИГОДИТЬСЯ, ПОКА НЕ ТРОГАЮ
// ------------------------------------------------/
// ------------------------------------------------/

type BusinessTimeWork struct {
	PlaceID   int64  `json:"-"`
	Day       int    `json:"day"`
	OpenTime  string `json:"open_time"`
	CloseTime string `json:"close_time"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОСНОВЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =======// МОДЕЛИ НИЖЕ ДЛЯ СОЗДАНИЯ В РЕПО //=======//

// -- Получение заведений бизнеса (Ресторан ...)
type BusinessPoint struct {
	OrgID int64 `json:"org_id"`
	BusinessPlaceMeta
	TimeWork []BusinessTimeWork `json:"time_work"`
}

// -- Получение мероприятий в заведении бизнеса (Живая музыка ...)
type BusinessPointEvent struct {
	PointID int64 `json:"point_id"`
	OrgID   int64 `json:"org_id"`
	BusinessPlaceMeta
	EventDate time.Time `json:"event_date"`
	EventEnd  time.Time `json:"event_end"`
}

// -- Получение событий бизнеса (Уличное выступление ...)
type BusinessEvent struct {
	OrgID int64 `json:"org_id"`
	BusinessPlaceMeta
	EventDate time.Time `json:"event_date"`
	EventEnd  time.Time `json:"event_end"`
}

// -- Получение общедоступного места (Парк, памятник ...)
type BusinessVenue struct {
	OrgID int64 `json:"org_id"`
	BusinessPlaceMeta
	TimeWork []BusinessTimeWork `json:"time_work"`
}

// Сделано чтобы юзать в панеле
type BusinessPlaceMeta struct {
	Name          string `json:"name"`
	ShortDesc     string `json:"short_desc"`
	BackgroundUrl string `json:"background_url"` // 16:5

	LikeRating  int64  `json:"like_raiting"` // Кол-во лайков у заведения (звездочек)
	PointType   string `json:"point_type"`   // Значки
	BestProduct string `json:"best_product"`
	AgeRating   string `json:"age_rating"`

	// Coordinates отдельно для PostGis
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПЕРЕДАТЬ НА FRONTEND //==============//

// =======// MODELS FOR BUSINESS PANEL //=======//

// -- Получение бизнес панели
type GetBusinessPanel struct {
	// point_event вложен в GetBusinessPoint
	AvatarUrl    string                 `json:"avatar_url"`
	OrgName      string                 `json:"org_name"`
	Points       []GetBusinessPoint     `json:"points,omitempty"`
	Events       []BusinessEvent        `json:"events,omitempty"`
	Venues       []BusinessVenue        `json:"venues,omitempty"`
	Employees    GetBusinessEmployees   `json:"employees"`
	AccessRights `json:"access_rights"` // То какие права у текущего участника
}

// -- Получение заведений бизнеса (Ресторан ...)
type GetBusinessPoint struct {
	ID     int64                `json:"point_id"`
	Events []BusinessPointEvent `json:"events,omitempty"`
	BusinessPoint
}

// -- Получение мероприятий в заведении бизнеса (Живая музыка ...)
type GetBusinessPointEvent struct {
	ID int64 `json:"id"`
	BusinessPointEvent
}

// -- Получение событий бизнеса (Уличное выступление ...)
type GetBusinessEvent struct {
	ID int64 `json:"point_event_id"`
	BusinessEvent
}

// -- Получение общедоступного места (Парк, памятник ...)
type GetBusinessVenue struct {
	ID int64 `json:"point_event_id"`
	BusinessVenue
}

// -- I Получение списка сотрудников бизнеса
type GetBusinessEmployees struct {
	Employees []BusinessEmployee `json:"employess"`
}

// ---- II Какие данные содержит сотрудник
type BusinessEmployee struct {
	UserID     int64     `json:"user_id"`     // Table users(id)
	UserLogin  int64     `json:"user_login"`  // Table users(login)
	UserAvatar string    `json:"user_avatar"` // Table users_profile(avatar_url)
	Role       string    `json:"role"`        // Table business_members(role)
	DateAdded  time.Time `json:"date_added"`  // Table business_members(created_at)
}

// Права пользователя в бизнес панели
type AccessRights struct {
	CanEditRights     bool `json:"can_edit_rights"`     // 1 - Возможность изменять права других сотрудников (Пока только у Owner)
	CanEditContent    bool `json:"can_edit_content"`    // 2 - Возможность изменять весь контент (панель, профиль). Потом желательно заменить на CanEditContent и CanEditPoints
	CanInviteEmployee bool `json:"can_invite_empolyee"` // 3 - Возможность приглашать новых сотрудников
}

// Для получения в каких организациях состоит именно ПОЛЬЗОВАТЕЛЬ
type GetUserBusinessMemberships struct {
	Membership []UserBusinessMembership `json:"membership"`
}
type UserBusinessMembership struct {
	OrgID        int64  `json:"org_id"`         // Table business_members(org_id)
	OrgName      string `json:"org_name"`       // Table businesses(org_name)
	OrgAvatarURL string `json:"org_avatar_url"` // Table business_profiles(avatar_url)
}

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПОЛУЧИТЬ С FRONTEND //==============//
