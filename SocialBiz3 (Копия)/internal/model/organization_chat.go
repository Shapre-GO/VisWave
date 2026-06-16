package model

import "time"

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CHAT PANEL ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ============== ДЛЯ ПАРСИНГА С БД ==============

type ChannelsWithRoomsParsing struct {
	// БАЗА
	ID            int64
	Name          string
	Type          string
	AvatarUrl     string
	LastMessageID int64
	CreatedAt     time.Time
	// ДЛЯ КОМНАТ
	ParentID        *int64 // Комната какого канала
	IsMainRoom      bool
	PrivateMemberID *int64 // Является ли участником чата
	// КАНАЛОМ ЧЕГО ЯВЛЯЕТСЯ
	OrganizationID *int64
	StructureID    *int64
	SectionID      *int64
	// РОЛИ
	OrganizationRole   string
	StructureRole      *string
	SectionRole        *string
	UnreadMessageCount *int64
	LastMessageTime    *time.Time
}

// ============== ДЛЯ ПАРСИНГА В СЕРВИСЕ ==============

// -- Парсим каналы
type ChannelsForPanel struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	AvatarUrl          string     `json:"avatar_url"`
	UnreadMessageCount *int64     `json:"unread_message_count"`
	LastMessageID      int64      `json:"last_message_id"`
	LastMessageTime    *time.Time `json:"last_message_time"`
	CreatedAt          time.Time  `json:"created_at"`
}

// -- Парсим комнаты каналов
type RoomsForPanel struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	ParentID           int64      `json:"parent_id"`
	IsMain             bool       `json:"is_main"`
	Type               string     `json:"type"`
	UnreadMessageCount *int64     `json:"unread_message_count"`
	LastMessageID      int64      `json:"last_message_id"`
	LastMessageTime    *time.Time `json:"last_message_time"`
	CreatedAt          time.Time  `json:"created_at"`
}

// ========== ИТОГОВАЯ СТРУКТУРА CHAT PANEL ===========
// -- Данную модель передаём на фронт для отображения всех чатов
type OrgChatPanel struct {
	Channel ChannelsForPanel `json:"channel"`
	Rooms   []RoomsForPanel  `json:"rooms"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CHAT CREATED METHOD ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ============== СОЗДАНИЕ КОМНАТ КАНАЛА ==============
// -- ...
type CreateOrgChatRoom struct {
	OrgID    int64  `json:"org_id"`
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	// Берем в хендлере
	CurrentUserID int64 `json:"-"`
}

// Сканируем с бд
type OrgUserAccessRightsAndTarget struct {
	OrgUserAccessRights
	TargetType string
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CHAT MESSAGE METHOD ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// =========== ПОЛУЧЕНИЕ ПРАВ ДЛЯ ПРОСМОТРА ===========
//
//	>> Получаем права (Проверяем можем ли создать)
type OrgAccessRightsForCreateMessage struct {
	OrgUserAccessRights        // Права в организации - структуре - секции
	IsChatMember        string // Состоит ли юзер в данном чате
	RoomType            string // Тип комнаты (Приват или паблик)
	TargetType          string // К какому таргету по итогу относиться комната
	// >> Тип таргета напрямую влияет на логику,
	// ибо если организация или структура то нужно проверить наличие админ прав
	// если секция, то без разницы на права, но вот быть участником секции надо
	// или в случае привата - нужно быть уже обязательно участником чата.

}

// ============= СОЗДАНИЕ СООБЩЕНИЯ В БД ==============
type CreateOrgMessage struct {
	RoomID      int64    `json:"room_id"`
	TextContent *string  `json:"text_content"`
	UserID      int64    `json:"-"`
	FileUrl     []string `json:"-"` // ПОКА БЕЗ РЕАЛИЗАЦИИ
}

// ============= ВЫДАЧА СООБЩЕНИЯ КЛИЕНТУ =============
type OrgMessage struct {
	ID          int64            `json:"id"`
	RoomID      int64            `json:"room_id"`
	UserID      int64            `json:"user_id"`
	TextContent *string          `json:"text_content"`
	UserName    string           `json:"username"`
	UserAvatar  string           `json:"user_avatar"`
	Files       []OrgMessageFile `json:"files"`
	CreatedAt   time.Time        `json:"created_at"`
}

type OrgMessageFile struct {
	ID        int64     `json:"id"`
	MessageID int64     `json:"message_id"`
	FileName  string    `json:"file_name"`
	FilePath  string    `json:"file_path"`
	FileSize  int64     `json:"file_size"`
	FileType  string    `json:"file_type"`
	CreatedAt time.Time `json:"created_at"`
}

// =========== ПОЛУЧЕНИЕ СООБЩЕНИЙ КОМНАТЫ ============
type GetOrgRoomMessages struct {
	RoomID   int64        `json:"room_id"`
	Messages []OrgMessage `json:"messages"`
}

type OrgChatMember struct {
	ChatID     int64
	UserID     int64
	LastReadID int64
}
