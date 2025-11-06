package models

import (
	"time"
)

// Asset represents a file in the library system
type Asset struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	Filename    string    `gorm:"not null" json:"filename"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	
	// Technical metadata
	FileSize int64  `gorm:"not null" json:"file_size"`
	MimeType string `gorm:"not null" json:"mime_type"`
	FilePath string `gorm:"not null" json:"file_path"`
	
	// Flexible metadata (JSON)
	Metadata string `json:"metadata"` // {"width": 1920, "height": 1080, "tags": ["hero"]}
	
	// Relations (optional)
	RelatedTo string `json:"related_to"` // "products:123" or null
	
	// Thumbnails (only for images)
	HasThumbnails bool   `gorm:"default:false" json:"has_thumbnails"`
	ThumbnailPath string `json:"thumbnail_path"`
	
	// System fields
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName returns the table name for Asset model
func (Asset) TableName() string {
	return "media"
}

// IsImage checks if the asset is an image
func (a *Asset) IsImage() bool {
	switch a.MimeType {
	case "image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp", "image/svg+xml":
		return true
	default:
		return false
	}
}

// IsDocument checks if the asset is a document
func (a *Asset) IsDocument() bool {
	switch a.MimeType {
	case "application/pdf", "application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"text/plain", "text/csv", "application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return true
	default:
		return false
	}
}

// IsVideo checks if the asset is a video
func (a *Asset) IsVideo() bool {
	switch a.MimeType {
	case "video/mp4", "video/mpeg", "video/quicktime", "video/x-msvideo", "video/webm":
		return true
	default:
		return false
	}
}

// GetFileExtension returns the file extension based on mime type
func (a *Asset) GetFileExtension() string {
	switch a.MimeType {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	case "text/plain":
		return ".txt"
	case "video/mp4":
		return ".mp4"
	default:
		return ""
	}
}
