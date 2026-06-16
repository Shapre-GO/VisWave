# ВАЖНОЕ ЧТО НУЖНО НА ФРОНТЕ
```bash
"1 -" Необходимо добавить на клиенте возможность сжатия и маппинга изображения, на сервере этого делать не будем.


```

# ПО ЖЕЛАНИЮ ДОБАВИТЬ:
```bash
"1 -" Возможность задать "градиент" у контента, допустим " цвет от , цвет до ". Градиент: "Линейно убывающий"


```


# ДЕРЕВО РЕАЛИЗАЦИИ 
> ⚙️ Статусы:
- > ✅ Выполнено (Реализовано)
- > 📌 Выполняется (Реализуется)
- > 📍 Не реализовано (Необходимо реализовать)


```go
    🗂️USER CONTENT

        🔴REPOSITORY (user_content_repo):
            [✅] CreateBlog - создание блога
            [✅] CreatePost - создание поста
            [✅] CreateTopic - создание топиков
            [✅] CreatePhotoPost - создание фото постов

        🟣SERVICE (user_content_service):
        >> ⚙️ ПЕРЕДЕЛАТЬ ВСЕ ЗАПРОСЫ НА БОЛЕЕ ЧИТАЕМЫЕ. РАЗДЕЛИТЬ НА 2 ЗАПРОСА.
            [✅] CreateUserBlog 
            [✅] CreateUserPost
            [✅] CreateUserTopic
            [✅] CreateUserPhotoPost

        🔵HANDLER (user_content_handler):
            [✅] CreateBlog - создание блога
            [✅] CreatePost - создание поста
            [✅] CreateTopic - создание топиков
            [✅] CreatePhotoPost - создание фото постов
            
    🗂️USER PROFILE

        🔴REPOSITORY (user_profile_repo.go):
            // - Получение профиля пользователя по айди
            [✅] GetUserProfile (ctx context.Context, userId int64) (model.GetUserProfile, error):
            // - Обновление текстового поля профиля
            [✅] UpdateProfileFields(ctx context.Context, userID int64, params *model.ReqUpdateUserProfileField) error
            // - Обновление аватара профиля
            [✅] UpdateProfileAvatar(ctx context.Context, userID int64, avatarURL string) error
            // - Получение блогов В ПРОФИЛЕ! 
            [✅] GetProfileBlogs(ctx context.Context, authorID, limitGet, lastGet int64) ([]model.UserBlog, error)
            // - Получение постов В ПРОФИЛЕ! 
            [✅] GetProfilePosts(ctx context.Context, authorID, limitGet, lastGet int64) ([]model.UserPost, error)
            // - Получение топиков В ПРОФИЛЕ! 
            [✅] GetProfileTopics(ctx context.Context, authorID, limitGet, lastGet int64) ([]model.UserTopic, error)
            // - Получение фото постов В ПРОФИЛЕ! 
            [✅] GetProfilePhotoPosts(ctx context.Context, authorID, limitGet, lastGet int64) ([]model.UserPhotoPost, error)

        🟣SERVICE (user_profile_service.go):
            // - 
            [✅] UserProfile(ctx context.Context, userID int64) (model.GetUserProfile, error)

            // - 
            >> ⚙️ МЕНЯТЬ В СРОЧНОМ ПОРЯДКЕ, ЮЗАЕТ %s
            [✅] UpdateProfileField(ctx context.Context, userID int64, params *model.ReqUpdateUserProfileField) error
            // -
            [✅] UpdateProfileAvatar(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error)
            // -
            [✅] GetUserProfileBlogs(ctx context.Context, userID, lastPostID int64) ([]model.UserBlog, error)
            // -
            [✅] GetUserProfilePosts(ctx context.Context, userID, lastPostID int64) ([]model.UserPost, error)
            // -
            [✅] GetUserProfileTopics(ctx context.Context, userID, lastPostID int64) ([]model.UserTopic, error)
            // -
            [✅] GetUserProfilePhotoPosts(ctx context.Context, userID, lastPostID int64) ([]model.UserPhotoPost, error)

        🔵HANDLER (user_profile_handler.go):

            [✅] parseUserIdAndLastContentId(r *http.Request) (int64, int64, error)
            // -
            [✅] MyProfile(w http.ResponseWriter, r *http.Request)
            // -
            [✅] UpdateProfileField(w http.ResponseWriter, r *http.Request)
            // -
            [✅] UpdateAvatar(w http.ResponseWriter, r *http.Request)
            // -
            [✅] Profile(w http.ResponseWriter, r *http.Request)
            // -
            [✅] ProfileBlogs(w http.ResponseWriter, r *http.Request)
            // -
            [✅] ProfilePosts(w http.ResponseWriter, r *http.Request)
            // -
            [✅] ProfileTopics(w http.ResponseWriter, r *http.Request)
            // -
            [✅] ProfilePhotoPosts(w http.ResponseWriter, r *http.Request)

    🗂️REACTION
        MODELS:
            type Like struct {
                ID         int64     `json:"id"`          // PRIMARY KEY
                FanID      int64     `json:"fan_id"`      // Тот кто лайкнул
                AuthorID   int64     `json:"author_id"`   // КОМУ ЛАЙКНУЛИ. Отслеживаем только ради того чтобы сделать статистику в профе
                ObjectID   int64     `json:"object_id"`   // На какой объект лайк
                ObjectType string    `json:"object_type"` // Тип объекта blog/post/topic/photo_post
                CreatedAt  time.Time `json:"created_at"`
                // UNIQUE(fan_id, object_type, object_id)  -- один лайк на сущность
            }

            type Comment struct {
                ID         int64     `json:"id"`          // PRIMARY KEY
                FanID      int64     `json:"fan_id"`      // Тот кто лайкнул
                AuthorID   int64     `json:"author_id"`   // КОМУ ЛАЙКНУЛИ. Отслеживаем только ради того чтобы сделать статистику в профе
                ObjectID   int64     `json:"object_id"`   // На какой объект лайк
                ObjectType string    `json:"object_type"` // Тип объекта blog/post/topic/photo_post
                Content    string    `json:"content"`     // Сам комментарий. Ограничить до 100 символов.
                CreatedAt  time.Time `json:"created_at"`
            }

            type Following struct {
                FollowerID  int64     `json:"follower_id"`  // кто подписался
                FollowingID int64     `json:"following_id"` // на кого подписался
                CreatedAt   time.Time `json:"created_at"`
                // PRIMARY KEY (follower_id, following_id)
            }

            type ReqDeleteLike struct {
                FanID      int64  `json:"-"`
                ObjectID   int64  `json:"object_id"`   // На какой объект был лайк
                ObjectType string `json:"object_type"` // Тип объекта blog/post/topic/photo_post
            }

            type ReqDeleteComment struct {
                FanID      int64  `json:"-"`
                ObjectID   int64  `json:"object_id"`   // На какой объект был лайк
                ObjectType string `json:"object_type"` // Тип объекта blog/post/topic/photo_post
            }

            type ReqDeleteFollowing struct {
                FollowerID  int64 `json:"-"`            // Айди текущего пользователя
                FollowingID int64 `json:"following_id"` // От кого отписаться
            }

        🔴REPOSITORY (user_reaction_repo.go):
            
            // - 
            [✅] CreateLike(ctx context.Context, params *model.Like) error

            // - 
            [✅] DeleteLike(ctx context.Context, params *model.ReqDeleteLike) error

            // - 
            [✅] CreateComment(ctx context.Context, params *model.Comment) error

            // - 
            >> ⚙️ МЕНЯТЬ УДАЛЕНИЕ ПО АЙДИ ПОЛЬЗОВАТЕЛЯ + АЙДИ КОММЕНТА
            [✅] DeleteComment(ctx context.Context, params *model.ReqDeleteComment) error

            // - 
            [✅] CreateFollowing(ctx context.Context, params *model.Following) error

            // - 
            [✅] DeleteFollowing(ctx context.Context, params *model.ReqDeleteFollowing) error
            
        🟣SERVICE (user_reaction_repo.go): ✅📌📍
            // - 
            [✅] 

            // - 
            [✅] 

            // - 
            [✅] 
}
```