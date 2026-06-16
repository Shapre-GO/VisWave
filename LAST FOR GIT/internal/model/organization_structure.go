package model

type CreateOrganizationStructure struct {
	Title *string `json:"title"`
	Type  string  `json:"type"`
}
type EditOrganizationStructure struct {
	Title string `json:"title"`
}
type GetOrganizationStructure struct {
	ID        int64  `json:"id"`
	OrgID     int64  `json:"org_id"`
	ChannelID *int64 `json:"channel_id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
}

type CreateStructureChannel struct {
	Title     *string `json:"title"`
	AvatarURL *string `json:"-"`
}

type GetStructureMembers struct {
	Members []GetOrgMember `json:"members"`
}
