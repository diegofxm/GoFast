package models

import "time"

// MigrationRecord tracks applied migrations
type MigrationRecord struct {
	ID          string    `gorm:"primaryKey" json:"id"`
	Version     string    `gorm:"not null" json:"version"`
	Description string    `gorm:"not null" json:"description"`
	Schema      string    `json:"schema"` // JSON of the schema at this version
	AppliedAt   time.Time `json:"applied_at"`
}

// TableName returns the table name for MigrationRecord
func (MigrationRecord) TableName() string {
	return "_migrations"
}
