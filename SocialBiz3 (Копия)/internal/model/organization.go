package model

import "time"

type OrgID int64

type CreateOrganization struct {
	OrgName string `json:"org_name"`
	UserID  int64  `json:"-"`
}

type GetOrgMembership struct {
	OrgID   int64  `json:"org_id"`
	OrgName string `json:"org_name"`
	LogoUrl string `json:"logo_url"`
}

// Table organizations
type Organization struct {
	ID             int64     `json:"id"`
	OrgName        string    `json:"org_name"`
	LogoUrl        string    `json:"logo_url"`
	INN            string    `json:"inn"`
	KPP            string    `json:"kpp"`
	ORGN_ORGNIP    int64     `json:"orgn_ornip"`
	LegalAddress   string    `json:"legal_address"`
	AccessToPlaces string    `json:"access_to_places"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
}

// === PRIVATE SECTION ===

// Table org_structures |
// Грубо говоря это раздел в бизнес панели.
type OrgStructure struct {
	ID        int64     `json:"id"`
	OrgID     int64     `json:"org_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // Public | Private
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// Table org_section | Отделы структуры
//
//	1 - Public - Доступ у всех кто состоит в данной структуре.
//		> Учатники раздела имеют доступ к чату данного раздела.
//		> Не участники могут только создавать обращения к участникам данного раздела.
//	2 - Private - Доступ имеют только участники раздела
//	3 - Limited - Доступ имеют только внесённые приватные группы их айди
type OrgSection struct {
	ID          int64     `json:"id"`
	StructureID int64     `json:"structure_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // Public | Private | Limited
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

// Table business_members (тут храняться в целом все сотрудники)
type OrgTargetMember struct {
	TargetID  int64     `json:"target_id"` // Organization / Structure / Section
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// ДЕЛАТЬ ПОТОМ, А НЕ СРАЗУ В ОДИН МОМЕНТ ВСЁ!

// === PUBLIC SECTION ===

// Table org_points | Заведение
type OrgPoint struct {
	ID              int64 `json:"id"`
	OrgID           int64 `json:"org_id"`
	Name            string
	ImageBackground string
}

// Table org_point_event
type OrgPointEvent struct {
	ID    int64 `json:"id"`
	OrgID int64 `json:"org_id"`
}

// Table org_event
type OrgEvent struct {
	ID    int64 `json:"id"`
	OrgID int64 `json:"org_id"`
}

// Table org_venue
type OrgVenue struct {
	ID    int64 `json:"id"`
	OrgID int64 `json:"org_id"`
}

// Table org_place_member
type OrgPlaceMember struct {
}
