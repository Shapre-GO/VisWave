package main

import (
	"log"
	"net/http"

	"socialbiz3/internal/config"
	"socialbiz3/internal/db"
	"socialbiz3/internal/handler"
	"socialbiz3/internal/repository"
	"socialbiz3/internal/service"
	"socialbiz3/internal/service/storage"
)

func main() {
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ INITIALIZATE ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//	| >> cfg - загружаем кфг с важными констами для проекта
	cfg := config.LoadConfig()

	//	| >> db.InitDB() - подключаемся к PostgreSQL
	db.InitDB()
	defer db.CloseDB()

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ CLOUDE STORAGES ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//	| >> cloudePublic - инициализация Yandex ObjectStorage
	cloudePublic := storage.NewStorage(cfg)
	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REPOSITORY ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//	| >> Инициализация необходимых репозиториев проекта
	userRepo := repository.NewUserRepo()
	tokenRepo := repository.NewRefreshTokenRepo()
	userProfileRepo := repository.NewUserProfileRepo()
	userContentRepo := repository.NewUserContentRepo()
	userReactionRepo := repository.NewUserReactionRepo()
	organizationRepo := repository.NewOrganizationRepo()
	organizationPanelRepo := repository.NewOrganizationPanelRepo()
	organizationChatRepo := repository.NewOrganizationChatRepo()

	///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ SERVICES ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
	//_______________________________________________________________________________________/

	//	| >> Инициализация необходимых сервисов проекта
	authService := service.NewAuthService(
		userRepo,
		tokenRepo,
		cfg.JWTAccessSecret, // секрет для подписи Access Token
	)
	userProfileService := service.NewUserProfileService(userProfileRepo, cloudePublic)
	userContentService := service.NewUserContentService(userContentRepo, cloudePublic)
	userReactionService := service.NewUserReactionService(userReactionRepo)

	organizationService := service.NewOrganizationService(organizationRepo)
	organizationPanelService := service.NewOrganizationPanelService(organizationPanelRepo)
	organizationChatService := service.NewOrganizationChatService(organizationChatRepo, organizationPanelRepo)

	//	| >> Инициализация необходимых хендлеров проекта
	authHandler := handler.NewAuthHandler(authService)
	userProfileHandler := handler.NewUserProfileHandler(userProfileService)
	userContentHandler := handler.NewUserContentHandler(userContentService)
	userReactionHandler := handler.NewUserReactionHandler(userReactionService)

	organizationHandler := handler.NewOrganizationHandler(organizationService)
	organizationPanelHandler := handler.NewOrganizationPanelHandler(organizationPanelService)
	organizationChatHandler := handler.NewOrganizationChatHandler(organizationChatService)

	//	| >> Инициализация необходимых маршрутов проекта
	mux := http.NewServeMux()

	// ===== Публичные эндпоинты (без middleware) =====
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("POST /refresh", authHandler.Refresh)
	mux.HandleFunc("POST /logout", authHandler.Logout)

	mux.HandleFunc("GET /profile/me", authHandler.AuthMiddleware(userProfileHandler.MyProfile))
	mux.HandleFunc("GET /profile/{id}", userProfileHandler.Profile)
	// api/profile/{id}/blogs?last_id={blog_id}
	mux.HandleFunc("GET /profile/{id}/blogs", authHandler.AuthMiddleware(userProfileHandler.ProfileBlogs))
	mux.HandleFunc("GET /profile/{id}/posts", authHandler.AuthMiddleware(userProfileHandler.ProfilePosts))
	mux.HandleFunc("GET /profile/{id}/topics", authHandler.AuthMiddleware(userProfileHandler.ProfileTopics))
	mux.HandleFunc("GET /profile/{id}/photo_posts", authHandler.AuthMiddleware(userProfileHandler.ProfilePhotoPosts))

	mux.HandleFunc("POST /profile/avatar", authHandler.AuthMiddleware(userProfileHandler.UpdateAvatar))
	mux.HandleFunc("POST /profile/field", authHandler.AuthMiddleware(userProfileHandler.UpdateProfileField))

	mux.HandleFunc("POST /content/blog", authHandler.AuthMiddleware(userContentHandler.CreateBlog))
	mux.HandleFunc("POST /content/post", authHandler.AuthMiddleware(userContentHandler.CreatePost))
	mux.HandleFunc("POST /content/topic", authHandler.AuthMiddleware(userContentHandler.CreateTopic))
	mux.HandleFunc("POST /content/photo_post", authHandler.AuthMiddleware(userContentHandler.CreatePhotoPost))

	mux.HandleFunc("POST /like/create", authHandler.AuthMiddleware(userReactionHandler.CreateLike))
	mux.HandleFunc("POST /like/delete", authHandler.AuthMiddleware(userReactionHandler.DeleteLike))
	mux.HandleFunc("POST /comment/create", authHandler.AuthMiddleware(userReactionHandler.CreateComment))
	// НЕ ЗАБЫТЬ РЕАЛИЗОВАТЬ УДАЛЕНИЕ КОМЕНТАРИЯ ПО ЕГО АЙДИ!
	// mux.HandleFunc("POST /comment/delete", authHandler.AuthMiddleware(userReactionHandler.DeleteComment))
	mux.HandleFunc("POST /follow/create", authHandler.AuthMiddleware(userReactionHandler.CreateFollow))
	mux.HandleFunc("POST /follow/delete", authHandler.AuthMiddleware(userReactionHandler.DeleteFollow))

	mux.HandleFunc("POST /organization/create", authHandler.AuthMiddleware(organizationHandler.CreateOrganization))
	mux.HandleFunc("GET /organization/{org_id}/panel", authHandler.AuthMiddleware(organizationPanelHandler.GetOrganizationPanel))
	mux.HandleFunc("GET /organization/{org_id}/panel/structure/{structure_id}", authHandler.AuthMiddleware(organizationPanelHandler.GetStructureSections))
	mux.HandleFunc("POST /organization/add/member", authHandler.AuthMiddleware(organizationPanelHandler.AddMember))
	mux.HandleFunc("GET /organization/{org_id}/chat", authHandler.AuthMiddleware(organizationChatHandler.GetChatPanel))
	mux.HandleFunc("POST /organization/create/channel", authHandler.AuthMiddleware(organizationChatHandler.CreateChannel))
	mux.HandleFunc("POST /organization/create/room", authHandler.AuthMiddleware(organizationChatHandler.CreateRoom))
	mux.HandleFunc("GET /organization/{org_id}/chat/{room_id}/{last_message_id}", authHandler.AuthMiddleware(organizationChatHandler.GetRoomMessages))
	mux.HandleFunc("POST /organization/create/message", authHandler.AuthMiddleware(organizationChatHandler.CreateMessage))
	mux.HandleFunc("GET /organization/memberships", authHandler.AuthMiddleware(organizationHandler.GetOrgMembership))
	mux.HandleFunc("POST /organization/create/structure", authHandler.AuthMiddleware(organizationPanelHandler.CreateStructure))
	mux.HandleFunc("POST /organization/create/section", authHandler.AuthMiddleware(organizationPanelHandler.CreateSection))

	// Создаём файловый сервер для папки static
	fileServer := http.FileServer(http.Dir("./static"))

	// Корневой путь — отдаёт index.html
	mux.Handle("/", fileServer)

	//	| >> Запуск сервака
	port := ":8080"
	log.Printf("🚀 Сервер запущен на http://localhost%s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
