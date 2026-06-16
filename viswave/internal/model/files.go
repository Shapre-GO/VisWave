package model

import "time"

type CreatePublicFile struct {
	Title     *string
	URL       string
	Size      *int64
	Extension *string // .png , .webp , .sql
}

type PublicFile struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	URL       string  `json:"url"`
	Size      *int64  `json:"size"`
	Extension *string `json:"extension"`

	AuthorID  int64     `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
}

type ParsingContentFile struct {
	ContentID int64
	URL       string
}

// =========== ПРИВАТКИ ===========

type CreatePrivateFile struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	Size      int64  `json:"size"`
	Extension string `json:"extension"`
}
type ParsingPrivateFile struct {
	MessageID int64
	ID        int64
	Key       string
	Title     string
	Size      int64
	Extension string
	AuthorID  int64
	CreatedAt time.Time
}

type GetPrivateFile struct {
	ID        int64     `json:"int64"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Size      int64     `json:"size"`
	Extension string    `json:"extension"`
	AuthorID  int64     `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
}
