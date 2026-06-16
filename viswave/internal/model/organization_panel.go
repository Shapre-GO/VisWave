package model

import (
	"encoding/json"
	"time"
)

type GetOrganizationPanel struct {
	Organization GetOrganization   `json:"organization"`
	Structures   []GetOrgStructure `json:"structures"`
}

type GetOrganization struct {
	ID              int64     `json:"id"`
	UnofficialTitle string    `json:"unofficial_title"`
	LogoURL         *string   `json:"logo_url"`
	CountMember     int64     `json:"count_member"`
	ChatID          *int64    `json:"chat_id"`
	OfficialTitle   *string   `json:"official_title"`
	Status          string    `json:"status"`
	CreatorID       int64     `json:"creator_id"`
	CreatedAt       time.Time `json:"created_at"`

	// Права из org_roles
	UserRole        string          `json:"user_role"`
	UserPermissions json.RawMessage `json:"user_permissions"`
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
	CanJoin bool `json:"can_join"` // Кнопка для админа, на случай если он не стоит в структуре
}
type GetOrgSection struct {
	ID          int64     `json:"id"`
	StructureID int64     `json:"structure_id"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	// Наличие чата
	ChatID *int64 `json:"chat_id"`
	// Права из org_sections_members
	UserRole        string          `json:"user_role"`
	UserPermissions json.RawMessage `json:"user_permissions"`
	// Отобразить кнопки
	IsMember bool `json:"is_member"` // Кнопка заявки показывается тем кто не состоит, в ином случае кнопка чата
	CanJoin  bool `json:"can_join"`  // Кнопка для админа структуры, на случай если он не стоит в секции
}
