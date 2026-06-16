package handler

import (
	"errors"
	"net/http"
	"strconv"
	"viswaveru/internal/middleware"
	"viswaveru/internal/model"
	"viswaveru/internal/service"
	"viswaveru/internal/webutil"
)

type ChatP2PHandler struct {
	chatP2PService *service.ChatP2PService
	chatService    *service.ChatService
}

func NewChatP2PHandler(
	chatP2PService *service.ChatP2PService,
	chatService *service.ChatService,
) *ChatP2PHandler {
	return &ChatP2PHandler{
		chatP2PService: chatP2PService,
		chatService:    chatService,
	}
}

func (h *ChatP2PHandler) CreateChat(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	var input model.CreateChatP2P

	if err := webutil.LittleReadJson(w, r, &input); err != nil {
		webutil.RespondWithError(w, err)
		return
	}

	chat, err := h.chatP2PService.CreateChat(ctx, userID, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusCreated, chat)
}

func (h *ChatP2PHandler) AddMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	chatID := parseChatID(r)
	textContent := r.FormValue("text")

	// 1 - Обращаемся в сервис чтобы проверить в редисе право
	err := h.chatP2PService.GetAccessToChatForRedis(ctx, userID, chatID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 2 - Грузим массив файлов в облако чтобы закрепить ключи к сервису
	filesKeys, err := webutil.UploadWebPGalleryToS3(w, r, "files")
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	input := model.SendMessage{
		ChatID:      chatID,
		TextContent: textContent,
		FilesKey:    filesKeys,
	}
	// 3 - Обращаемся к сервису-бд для загрузки сообщения
	message, err := h.chatP2PService.AddMessage(ctx, userID, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusCreated, message)
}

func parseChatID(r *http.Request) int64 {
	// Достаем значение переменной {id} из пути (возвращает строку, например "142")
	idStr := r.PathValue("id")

	// Конвертируем строку в число int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0 // Если вместо числа прислали мусор (например, "/api/chats/abc"), вернем 0
	}

	return id
}
func parseMessageID(r *http.Request) int64 {
	// Достаем значение переменной {id} из пути (возвращает строку, например "142")
	idStr := r.PathValue("message_id")

	// Конвертируем строку в число int64
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0 // Если вместо числа прислали мусор (например, "/api/chats/abc"), вернем 0
	}

	return id
}

func (h *ChatP2PHandler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	messageID := parseMessageID(r)

	// Joined to Service for getting @ChatID & @DeleteMessageID
	delChatWithMessage, err := h.chatP2PService.DeleteMessage(ctx, userID, messageID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, delChatWithMessage)
}

func (h *ChatP2PHandler) GetChatP2P(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	chatID := parseChatID(r)

	chat, err := h.chatP2PService.GetP2PChat(ctx, userID, chatID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, chat)
}

func (h *ChatP2PHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	chatID := parseChatID(r)
	lastGet, err := parseLastGet(r)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 1 - проверка права в редисе
	err = h.chatP2PService.GetAccessToChatForRedis(ctx, userID, chatID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	// 2 - получение сообщений
	msgs, err := h.chatService.GetMessages(ctx, userID, chatID, lastGet)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"messages": msgs,
	})
}
