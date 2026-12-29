package user

import (
	"time"
	"uuid"
)

// AvatarKey was optional
type User struct {
	ID           uuid.UUID `json:"id"`
	RoleID       int16     `json:"role_id"`
	Email        string    `json:"email"`
	FullName     string    `json:"full_name"`
	PasswordHash string    `json:"password_hash"`
	AvatarKey    *string   `json:"avatar_key"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
