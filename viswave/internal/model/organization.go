package model

import (
	"encoding/json"
	"time"
)

type CreateOrganization struct {
	UnofficialTitle string `json:"unofficial_title"`
}
type UpdateOrganizationTextFields struct {
	OrgID           int64   `json:"org_id"`
	UnofficialTitle *string `json:"unofficial_title"`
}
type UpdateOrganizationLogo struct{ CreatePublicFile }
type UpdatedOrganizationLogo struct {
	OrgID   int64  `json:"org_id"`
	LogoURL string `json:"logo_url"`
}

// STRUCTURES

type CreateOrgStructure struct {
	OrgID int64   `json:"org_id"`
	Title *string `json:"title,,omitempty"`
	Type  string  `json:"type"`
}

type GetOrgStructure struct {
	ID        int64     `json:"id"`
	OrgID     int64     `json:"org_id"`
	Title     string    `json:"title"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	// Наличие чата
	ChatID *int64 `json:"chat_id"`
	// Права из org_roles
	UserRole        *string          `json:"user_role"`
	UserPermissions *json.RawMessage `json:"user_permissions"`
	// Отобразить кнопки
	canJoin bool
	// ВАЖНАЯ ИНФА: если UserRole NIL & Type != 'public', то перед нами админ,
	// ему надо показать кнопку с возможностью вступления в структуру если тип паблик то пофик
}

// SECTIONS

type CreateSection struct {
	OrgID       int64  `json:"org_id"`
	StructureID int64  `json:"structure_id"`
	Title       string `json:"title"`
	Type        string `json:"type"`
}
type GetSection struct {
	ID          int64     `json:"id"`
	StructureID int64     `json:"structure_id"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	// Наличие чата
	ChatID *int64 `json:"chat_id"`
	// Права из org_roles
	UserRole        string          `json:"user_role"`
	UserPermissions json.RawMessage `json:"user_permissions"`
}

// RULES

// Для парсинга с бд в случае если пока права неизвестны

type ParsingPermissions struct {
	UserRole        *string
	UserPermissions *json.RawMessage
}
type OrgRights struct{ ParsingPermissions }
type StructRights struct{ ParsingPermissions }
type SectionRights struct{ ParsingPermissions }

// INVITE

type CreateOrganizationInviteLink struct {
	OrgID      int64     `json:"org_id"`
	TargetType int64     `json:"target_type"` // ПОКА НЕ ИСПОЛЬЗУЕТСЯ
	TargetID   int64     `json:"target_id"`   // ПОКА НЕ ИСПОЛЬЗУЕТСЯ
	ExpiresAt  time.Time `json:"expires_at"`
	UsageLimit int64     `json:"usage_limit"`
}

// TRANSIT

type CreateTransitMember struct {
	TargetType   string `json:"target_type"`
	TargetID     int64  `json:"target_id"`
	PinnedUserID int64  `json:"pinned_user_id"`
}
