package entity

import "time"

type UploadStatus string

const (
	UploadStatusPending   UploadStatus = "pending"
	UploadStatusCompleted UploadStatus = "completed"
)

type Upload struct {
	ID                string       `json:"id"`
	UserID            string       `json:"user_id"`
	Bucket            string       `json:"bucket"`
	ObjectKey         string       `json:"object_key"`
	ContentType       string       `json:"content_type"`
	SizeBytes         int64        `json:"size_bytes"`
	Width             int          `json:"width"`
	Height            int          `json:"height"`
	OriginalName      string       `json:"original_name"`
	OriginalSizeBytes int64        `json:"original_size_bytes"`
	Status            UploadStatus `json:"status"`
	CreatedAt         time.Time    `json:"created_at"`
	CompletedAt       *time.Time   `json:"completed_at,omitempty"`
}

type PresignedUpload struct {
	Upload    Upload    `json:"upload"`
	UploadURL string    `json:"upload_url"`
	ExpiresAt time.Time `json:"expires_at"`
}
