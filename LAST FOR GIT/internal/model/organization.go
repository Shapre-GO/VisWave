package model

// Просто кружочек с аватаркой и названием организации для выбора
type GetMiniOrganization struct {
	ID      int64   `json:"id"`
	Title   *string `json:"title"`
	LogoUrl *string `json:"logo_url"`
}

// Для обновления полей организации
type UpdateOrganizationFields struct {
	Title   *string `json:"title,omitempty"`
	LogoURL *string `json:"logo_url,omitempty"`
}

type CreateOrganizationChannel struct {
	Title     *string `json:"title"`
	AvatarURL *string `json:"-"`
}

type GetOrganizationMembers struct {
	Members []GetOrgMember `json:"members"`
}
