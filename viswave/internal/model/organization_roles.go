package model

// 1. На уровне управления организацией
type OrgPermissions struct {
	// == ORGANIZATION ACCESS RIGHTS
	// ---- Organization
	CanEditOrgInfo   bool `json:"can_edit_org_info"`  // Изменение карточки организации
	CanDeleteOrg     bool `json:"can_delete_org"`     // Удаление организации
	CanManageProfile bool `json:"can_manage_profile"` // Настройки личных профилей сотрудников
	CanManageCollab  bool `json:"can_manage_collab"`  // Интеграции, внешние связи, B2B
	CanManageVenue   bool `json:"can_manage_venue"`   // Управление пространствами/офисами
	CanManageRoles   bool `json:"can_manage_roles"`   // Создание и изменение глобальных ролей/рангов
	// ---- Organization Chat
	CanManageOrgChat bool `json:"can_manage_org_chat"`
	// ---- MemberControle
	CanInviteOrgMember bool `json:"can_invite_org_member"` // Приглашение участников в организацию
	CanKickOrgMember   bool `json:"can_kick_org_member"`   // Удаление участников из организации
	// == STRUCTURES ACCESS RIGHTS
	// ---- Structure Body
	CanCreateStructure bool `json:"can_create_structure"` // Создание структур
	CanEditStructure   bool `json:"can_edit_structure"`   // Изменение структур
	CanDeleteStructure bool `json:"can_delete_structure"` // Удаление структур
	// ---- Structure Controle
	FreeJoinToStructures bool `json:"free_join_to_structures"` // Можно входить в структуры без приглашения
	// ---- MemberControle
	CanManageStructureRoles  bool `json:"can_manage_structure_roles"`   // Создание и изменение глобальных ролей/рангов
	CanAddMembersToStructure bool `json:"can_add_members_to_structure"` // Добавление пользователей в структуру транзитом (из организации в структуру)
	CanKickStructureMember   bool `json:"can_kick_structure_member"`    // Удаление пользователей из структуры
}

// 2. Права уровня структуры
type StructurePermissions struct {
	// == STRUCTURES ACCESS RIGHTS
	// ---- Structure Body
	CanEditStructure   bool `json:"can_edit_structure"`
	CanDeleteStructure bool `json:"can_delete_structure"`
	// ---- Structure Chat
	CanManageStructureChats bool `json:"can_manage_structure_chats"` // Создание, удаление, редактирование чатов/комнат
	// ---- MemberControle
	CanManageStructureRoles  bool `json:"can_manage_structure_roles"` // Создание и изменение глобальных ролей/рангов
	CanAddMembersToStructure bool `json:"can_add_members_to_structure"`
	CanKickStructureMember   bool `json:"can_kick_structure_member"`
	// == SECTIONS  ACCESS RIGHTS
	// ---- Section Body
	CanCreateSection bool `json:"can_create_section"`
	CanEditSection   bool `json:"can_edit_section"`
	CanDeleteSection bool `json:"can_delete_section"`
	// ---- Section Controle
	FreeJoinToSections bool `json:"free_join_to_sections"` // Можно входить в секции без приглашения
	// ---- MemberControle
	CanManageSectionRoles  bool `json:"can_manage_section_roles"` // Создание и изменение глобальных ролей/рангов
	CanAddMembersToSection bool `json:"can_add_members_to_section"`
	CanKickSectionMember   bool `json:"can_kick_section_member"`
}

// 3. Права уровня секции
type SectionPermissions struct {
	// ---- Section Body
	CanEditSection   bool `json:"can_edit_section"`
	CanDeleteSection bool `json:"can_delete_section"`
	// ---- Section Chat
	CanManageSectionChats bool `json:"can_manage_section_chats"` // Управление чатами/комнатами внутри секций
	// ---- MemberControle
	CanManageSectionRoles  bool `json:"can_manage_section_roles"` // Создание и изменение глобальных ролей/рангов
	CanAddMembersToSection bool `json:"can_add_members_to_section"`
	CanKickSectionMember   bool `json:"can_kick_section_member"`
}

// Изменение прав
type EditOrgTargetRole struct {
	Type         string `json:"type"` // organization , structure, section
	TargetID     int64  `json:"target_id"`
	PinnedUserID int64  `json:"pinned_user_id"`
	NewUserRole  string `json:"new_user_role"`
}
type GetUserWithRole struct {
	TargetID      int64   `json:"target_id"`
	UserID        int64   `json:"user_id"`
	UserRole      string  `json:"user_role"`
	UserName      *string `json:"user_name"`
	UserLogin     string  `json:"user_login"`
	UserAvatarURL *string `json:"user_avatar_url"`
}
