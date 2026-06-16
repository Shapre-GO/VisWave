package handler

import (
	"net/http"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
	"socialbiz3/internal/webutil"
)

type OrganizationHandler struct {
	s_org *service.OrganizationService
}

func NewOrganizationHandler(s_org *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{s_org: s_org}
}

func (h *OrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {

	var orgCreate model.CreateOrganization

	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	// 1 - Парсим
	if err := webutil.LittleReadJson(w, r, &orgCreate); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 2 - Обращаемся в сервис
	orgCreate.UserID = userID

	orgID, err := h.s_org.CreateOrganization(ctx, &orgCreate)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 201, struct {
		ID model.OrgID `json:"id"`
	}{
		ID: orgID,
	})
}

func (h *OrganizationHandler) GetOrgMembership(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	orgList, err := h.s_org.GetOrgMembership(ctx, userID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 200, struct {
		OrgMemberships []model.GetOrgMembership `json:"org_memberships"`
	}{
		OrgMemberships: orgList,
	})
}
