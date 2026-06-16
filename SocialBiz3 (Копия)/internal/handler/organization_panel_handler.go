package handler

import (
	"net/http"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
	"socialbiz3/internal/webutil"
	"strconv"
)

type OrganizationPanelHandler struct {
	s_panel *service.OrganizationPanelService
}

func NewOrganizationPanelHandler(s_panel *service.OrganizationPanelService) *OrganizationPanelHandler {
	return &OrganizationPanelHandler{s_panel: s_panel}
}

func (h *OrganizationPanelHandler) GetOrganizationPanel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)
	orgIDStr := r.PathValue("org_id")

	// 1 - Извлекаем айди организации

	orgID, err := strconv.ParseInt(orgIDStr, 10, 64)
	if err != nil || orgID <= 0 {
		webutil.RespondWithError(w, domain.ErrNotCorrectOrgID)
		return
	}

	// 2 - Получаем панель с сервиса
	panel, err := h.s_panel.GetOrganizationPanel(ctx, orgID, userID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 200, panel)
}

func (h *OrganizationPanelHandler) GetStructureSections(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)
	orgIDStr := r.PathValue("org_id")
	stuctureIDStr := r.PathValue("structure_id")
	// 1 - Извлекаем ID организации
	orgID, err := strconv.ParseInt(orgIDStr, 10, 64)
	if err != nil || orgID <= 0 {
		webutil.RespondWithError(w, domain.ErrNotCorrectOrgID)
		return
	}
	// 2 - Извлекаем ID структуры
	structureID, err := strconv.ParseInt(stuctureIDStr, 10, 64)
	if err != nil || structureID <= 0 {
		webutil.RespondWithError(w, domain.ErrNotCorrectStructureID)
		return
	}

	// 3 - Обращение в сервис
	sections, err := h.s_panel.GetStructureSections(
		ctx,
		structureID,
		userID,
		orgID,
	)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 200, sections)
}

func (h *OrganizationPanelHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	// 1 - Парсим данные в модель
	var params model.OrgAddMember

	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 2 - Обращаемся в сервис
	newMember, err := h.s_panel.AddOrgMember(ctx, &params, userID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 201, newMember)
}

func (h *OrganizationPanelHandler) CreateStructure(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	var params model.CreateOrgStructure

	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	newStructure, err := h.s_panel.CreateOrgStructure(ctx, userID, &params)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, http.StatusCreated, newStructure)
}

func (h *OrganizationPanelHandler) CreateSection(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	var params model.CreateOrgSection

	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	newSection, err := h.s_panel.CreateOrgSection(ctx, userID, &params)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, http.StatusCreated, newSection)
}
