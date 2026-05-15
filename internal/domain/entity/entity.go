package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	EnvLocal = "local"
	EnvDev   = "dev"
	EnvProd  = "prod"
)

const (
	Light = iota
	Dark
	System
)

type User struct {
	ID uuid.UUID `json:"id"`
	Email string `json:"email"`
	Username string `json:"username"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
	Settings *Settings `json:"settings"`
}

type Settings struct {
	Theme int `json:"theme"`
	TimeZone string `json:"timezone"`
	Language string `json:"lang"`
}

type UpdateUser struct {
	Email *string `json:"email"`
	UserName *string `json:"username"`
}

type UpdateSettings struct {
	Theme *int `json:"theme"`
	TimeZone *string `json:"timezone"`
	Language *string `json:"lang"`
}