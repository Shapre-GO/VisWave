package model

type CreateUser struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginUser struct {
	LoginOrEmail string `json:"login_or_email"`
	Password     string `json:"password"`
}
type GetLoginedUser struct {
	ID        int64   `json:"id"`
	Login     string  `json:"login"`
	AvatarURL *string `json:"avatar_url"`
}
