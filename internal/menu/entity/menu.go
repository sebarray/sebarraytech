package entity

import "time"

type Store struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	PublicID      string    `json:"public_id"`
	Name          string    `json:"name"`
	WhatsappPhone string    `json:"whatsapp_phone"`
	PaymentAlias  string    `json:"payment_alias"`
	CoverImageID  string    `json:"cover_image_upload_id,omitempty"`
	CoverImageURL string    `json:"cover_image_url,omitempty"`
	ThemePreset   string    `json:"theme_preset"`
	AccentColor   string    `json:"accent_color"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Category struct {
	ID        string    `json:"id"`
	StoreID   string    `json:"store_id"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type Item struct {
	ID            string    `json:"id"`
	StoreID       string    `json:"store_id"`
	CategoryID    string    `json:"category_id,omitempty"`
	CategoryName  string    `json:"category_name,omitempty"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	PriceCents    int       `json:"price_cents"`
	PromoLabel    string    `json:"promo_label,omitempty"`
	ImageUploadID string    `json:"image_upload_id,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	Active        bool      `json:"active"`
	SortOrder     int       `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Employee struct {
	ID           string    `json:"id"`
	OwnerUserID  string    `json:"owner_user_id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type EmployeeSession struct {
	ID         string    `json:"id"`
	EmployeeID string    `json:"employee_id"`
	TokenHash  string    `json:"-"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type ActorKind string

const (
	ActorOwner    ActorKind = "owner"
	ActorEmployee ActorKind = "employee"
)

type Actor struct {
	Kind        ActorKind `json:"kind"`
	ID          string    `json:"id"`
	OwnerUserID string    `json:"owner_user_id"`
	Email       string    `json:"email,omitempty"`
	Username    string    `json:"username,omitempty"`
	Permissions []string  `json:"permissions"`
}

type EmployeeAuthToken struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Employee  Employee  `json:"employee"`
}

type PublicMenu struct {
	Store            Store             `json:"store"`
	Categories       []Category        `json:"categories"`
	Items            []Item            `json:"items"`
	CategorySections []CategorySection `json:"category_sections"`
}

type CategorySection struct {
	Category Category `json:"category"`
	Items    []Item   `json:"items"`
}
