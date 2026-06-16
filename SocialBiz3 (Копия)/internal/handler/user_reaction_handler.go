package handler

import (
	"net/http"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
)

type UserReactionHandler struct {
	service *service.UserReactionService
}

func NewUserReactionHandler(service *service.UserReactionService) *UserReactionHandler {
	return &UserReactionHandler{service: service}
}

// ========================= // ======================= //==========================//
// =====================// PUBLIC FUNCS POST /like/create //========================//
//
//	| >> CreateLike - поставить лайк на контент
func (h *UserReactionHandler) CreateLike(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.Like

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	req.FanID = ctx.Value("user_id").(int64)
	if err := h.service.Like(ctx, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success like"})
}

// ========================= // ======================= //==========================//
// =====================// PUBLIC FUNCS POST /like/delete //========================//
//
//	| >> DeleteLike - удалить лайк с контента
func (h *UserReactionHandler) DeleteLike(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.ReqDeleteLike

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	req.FanID = ctx.Value("user_id").(int64)
	if err := h.service.DeleteLike(ctx, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success delete like"})
}

// ========================= // ======================= //==========================//
// ===================// PUBLIC FUNCS POST /comment/create //=======================//
//
//	| >> CreateComment - создать комментарий на контент
func (h *UserReactionHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.Comment

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	req.FanID = ctx.Value("user_id").(int64)
	if err := h.service.Comment(ctx, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success create comment"})
}

// ---------------------------------------------------------------------------------------------------

// РЕАЛИЗОВАТЬ ПОТОМ, ТАК КАК СЕЙЧАС ПРОБЛЕМА В ТОМ, ЧТО РЕПО НЕПРАВИЛЬНО РЕАЛИЗОВАН

// POST api/like/delete
// func (h *UserReactionHandler) DeleteComment(w http.ResponseWriter, r *http.Request)

// --------------------------------------------------------------------------------------------------/

// ========================= // ======================= //==========================//
// ====================// PUBLIC FUNCS POST /follow/create //=======================//
//
//	| >> CreateFollow - подписаться на конкретного пользователя
func (h *UserReactionHandler) CreateFollow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.Following

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	req.FollowerID = ctx.Value("user_id").(int64)
	if err := h.service.Follow(ctx, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success follow"})
}

// ========================= // ======================= //==========================//
// ====================// PUBLIC FUNCS POST /follow/delete //=======================//
//
//	| >> DeleteFollow - отписаться на конкретного пользователя
func (h *UserReactionHandler) DeleteFollow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req model.ReqDeleteFollowing

	if err := decodeJSONBody(w, r, 30, &req); err != nil {
		return
	}

	req.FollowerID = ctx.Value("user_id").(int64)
	if err := h.service.DeleteFollow(ctx, &req); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSONResponse(w, http.StatusCreated, map[string]string{"message": "success delete follow"})
}
