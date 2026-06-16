package model

import "time"

type UserCreate struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type GetUser struct {
	ID        int64     `json:"id"`
	AvatarURL *string   `json:"avatar_url"`
	Login     int64     `json:"login"`
	Email     int64     `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type UserLogin struct {
	LoginOrEmail string `json:"login_or_email"`
	Password     string `json:"password"`
}
