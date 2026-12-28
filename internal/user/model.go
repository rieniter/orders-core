package user

import (
	"time"
	"uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	PasswordHash string    `json:"password_hash"`
	AvatarKey    *string   `json:"avatar_key"`
	CreatedAt    time.Time `json:"created_at"`
}
