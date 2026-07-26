package entity

import "time"

type Page struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	PublicID      string    `json:"public_id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	WhatsappPhone string    `json:"whatsapp_phone"`
	LogoUploadID  string    `json:"logo_upload_id,omitempty"`
	LogoURL       string    `json:"logo_url,omitempty"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Alias struct {
	ID          string    `json:"id"`
	PageID      string    `json:"page_id"`
	Label       string    `json:"label"`
	CopyValue   string    `json:"copy_value"`
	DeepLinkURL string    `json:"deep_link_url"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

type PublicPage struct {
	Page    Page    `json:"page"`
	Aliases []Alias `json:"aliases"`
}
