package handler

import (
	"errors"
	"net/http"
	"strconv"
	domain "viswaveru/domain/error"
	"viswaveru/internal/middleware"
	"viswaveru/internal/model"
	"viswaveru/internal/service"
	"viswaveru/internal/webutil"
)

type ChatChannelHandler struct {
	channelService *service.ChatChannelService
	chatService    *service.ChatService
}

func NewChatChannelHandler(
	channelService *service.ChatChannelService,
	chatService *service.ChatService,
) *ChatChannelHandler {
	return &ChatChannelHandler{
		channelService: channelService,
		chatService:    chatService,
	}
}

func (h *ChatChannelHandler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	file, header, err := webutil.ReadSingleWebPAvatar(w, r, "avatar")
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	if file != nil {
		defer file.Close()
	}
	input := model.CreateChatChannel{
		Title:      r.FormValue("title"),
		TypeAccess: r.FormValue("type_access"),
	}
	// Joined to service for get NewChannel
	channel, err := h.channelService.CreateChannel(ctx, userID, &input, file, header)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusCreated, channel)
}

func (h *ChatChannelHandler) AddMessage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	chatID := parseChatID(r)
	textContent := r.FormValue("text")

	// 1 - Обращаемся в сервис чтобы проверить в редисе право
	err := h.channelService.GetAccessToChatForRedis(ctx, userID, chatID, "write")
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
	message, err := h.channelService.AddMessage(ctx, userID, &input)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusCreated, message)
}

func (h *ChatChannelHandler) GetChatChannel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		webutil.RespondWithError(w, errors.New("unauthorized"))
		return
	}
	chatID := parseChatID(r)

	chat, err := h.channelService.GetChatChannel(ctx, userID, chatID)
	if err != nil {
		webutil.RespondWithError(w, err)
		return
	}
	webutil.RespondWithJSON(w, http.StatusOK, chat)
}

func (h *ChatChannelHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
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
	err = h.channelService.GetAccessToChatForRedis(ctx, userID, chatID, "read")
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

// parseLastGet достает параметр last_get из URL.
// Если параметра нет, он возвращает 0. Если там не число или значение отрицательное — возвращает ошибку.
func parseLastGet(r *http.Request) (int64, error) {
	lastGetStr := r.URL.Query().Get("last_get")
	if lastGetStr == "" {
		return 0, nil // Если фронтенд не прислал параметр, это первый запрос чата
	}

	lastGet, err := strconv.ParseInt(lastGetStr, 10, 64)
	if err != nil || lastGet < 0 {
		return 0, domain.ErrNotValidID // Или твоя любая ошибка для 400 Bad Request
	}

	return lastGet, nil
}
