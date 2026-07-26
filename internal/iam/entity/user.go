package entity

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserProduct struct {
	UserID    string    `json:"user_id"`
	Product   Product   `json:"product"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Product   Product   `json:"product"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthenticatedUser struct {
	ID      string  `json:"id"`
	Email   string  `json:"email"`
	Product Product `json:"product"`
	Role    Role    `json:"role"`
}

type AuthToken struct {
	Token     string            `json:"token"`
	ExpiresAt time.Time         `json:"expires_at"`
	User      AuthenticatedUser `json:"user"`
}
