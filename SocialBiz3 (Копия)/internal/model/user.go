package model

import (
	"time"
)

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ ОСНОВЫ ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// Table users
type User struct {
	ID        int64     `json:"user_id"` // PRIMARY KEY
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Login     string    `json:"login"` // UNIQUE
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ REQUEST METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПОЛУЧИТЬ С FRONTEND //==============//
type ReqUserLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ReqUserRegister struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

///‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾ GET METHODS ‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾‾/
//_______________________________________________________________________________________/

// ==============// ИСПОЛЬЗУЮ ЧТОБЫ ПЕРЕДАТЬ НА FRONTEND //==============//

type GetUserDataForLogin struct {
	ID           int64  `json:"id"`
	Login        string `json:"username"`
	Role         string `json:"role"`
	AvatarUrl    string `json:"avatar_url"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"-"`
}
