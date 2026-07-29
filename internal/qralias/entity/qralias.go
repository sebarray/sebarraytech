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

type Receipt struct {
	ID           string     `json:"id"`
	PageID       string     `json:"page_id"`
	PagePublicID string     `json:"page_public_id"`
	PageTitle    string     `json:"page_title"`
	UserID       string     `json:"user_id"`
	UploadID     string     `json:"upload_id"`
	Bucket       string     `json:"bucket"`
	ObjectKey    string     `json:"object_key"`
	ContentType  string     `json:"content_type"`
	SizeBytes    int64      `json:"size_bytes"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	OriginalName string     `json:"original_name"`
	PublicURL    string     `json:"public_url,omitempty"`
	ImageURL     string     `json:"image_url,omitempty"`
	DownloadURL  string     `json:"download_url,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}
