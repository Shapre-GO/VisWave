package handler

import (
	"net/http"
	domain "socialbiz3/internal/domain/error"
	"socialbiz3/internal/model"
	"socialbiz3/internal/service"
	"socialbiz3/internal/webutil"
	"strconv"
)

type OrganizationChatHandler struct {
	s_chat *service.OrganizationChat
}

func NewOrganizationChatHandler(s_chat *service.OrganizationChat) *OrganizationChatHandler {
	return &OrganizationChatHandler{s_chat: s_chat}
}

func (h *OrganizationChatHandler) GetChatPanel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)
	orgIDStr := r.PathValue("org_id")

	// 1 - Парсим ID организации
	orgID, err := strconv.ParseInt(orgIDStr, 10, 64)
	if err != nil || orgID <= 0 {
		webutil.RespondWithError(w, domain.ErrNotCorrectOrgID)
		return
	}

	// 2 - Получаем все доступные пользователю каналы
	channels, err := h.s_chat.ChatPanel(ctx, userID, orgID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 3 - Тут решил сделать анонимную структуру чтобы не плодить излишек
	webutil.RespondWithJSON(w, 200, struct {
		Panel []model.OrgChatPanel `json:"panel"`
	}{
		Panel: channels,
	})
}

func (h *OrganizationChatHandler) CreateChannel(w http.ResponseWriter, r *http.Request) {

	var params model.CreateOrgTargetChatChannel
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	// 1 - Парсим запрос в структуру
	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	params.CurrentUserID = userID

	// 2 - Обращаемся к репозиторию
	newChatID, err := h.s_chat.CreateOrgTargetChannel(ctx, &params)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 201, newChatID)
}

func (h *OrganizationChatHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {

	var params model.CreateOrgChatRoom
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	// 1 - Парсим запрос в структуру
	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	params.CurrentUserID = userID

	// 2 - Обращаемся к репозиторию
	newRoom, err := h.s_chat.CreateOrgTargetRoom(ctx, &params)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 201, newRoom)
}

func (h *OrganizationChatHandler) GetRoomMessages(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)
	roomIDStr := r.PathValue("room_id")
	lastMessageIDStr := r.PathValue("last_message_id")

	// 1 - Парсинг ID ласт сообщения
	var lastMessageID *int64
	// 	>> Пустота тоже обрабатывается
	if lastMessageIDStr != "" {
		parsedID, err := strconv.ParseInt(lastMessageIDStr, 10, 64)
		// 1. Проверяем сначала системную ошибку конвертации
		if err != nil {
			webutil.RespondWithError(w, err) // тут улетит ошибка синтаксиса (400 Bad Request)
			return
		}
		// 2. Проверяем бизнес-логику (ID сообщения не может быть нулевым или отрицательным)
		if parsedID < 0 {
			webutil.RespondWithError(w, domain.ErrNotCorrectLastMessageID) // шлем твою четкую ошибку
			return
		}

		lastMessageID = &parsedID
	}

	// 2 - Парсинг ID комнаты
	roomID, err := strconv.ParseInt(roomIDStr, 10, 64)
	if err != nil || roomID <= 0 {
		webutil.RespondWithError(w, err)
		return
	}

	// 3 - Обращаемся к репозиторию
	roomMessages, err := h.s_chat.GetRoomMessages(
		ctx,
		userID,
		roomID,
		lastMessageID,
	)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 200, roomMessages)
}

func (h *OrganizationChatHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	var params model.CreateOrgMessage
	ctx := r.Context()
	userID := ctx.Value("user_id").(int64)

	// 1 - Парсим запрос клиента
	if err := webutil.LittleReadJson(w, r, &params); err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	params.UserID = userID

	// 2 - Обращаемся в репозиторий
	newMessage, err := h.s_chat.CreateMessage(ctx, &params)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	webutil.RespondWithJSON(w, 201, newMessage)
}
