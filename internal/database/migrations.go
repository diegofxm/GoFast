package database

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/diegofxm/gofast/internal/config"
)

// MigrationRecord tracks applied migrations
type MigrationRecord struct {
	ID          string    `gorm:"primaryKey;type:char(36)" json:"id"`
	Version     string    `gorm:"not null" json:"version"`
	Description string    `gorm:"not null" json:"description"`
	Schema      string    `gorm:"type:text" json:"schema"` // JSON of the schema at this version
	AppliedAt   time.Time `json:"applied_at"`
}

// TableName returns the table name for MigrationRecord
func (MigrationRecord) TableName() string {
	return "_migrations"
}

// SmartMigrate performs intelligent migrations preserving data
func SmartMigrate(collections []config.Collection) error {
	db := GetDB()

	// Create migrations table if not exists
	if err := db.AutoMigrate(&MigrationRecord{}); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get current schema version
	currentSchema := generateSchemaHash(collections)
	
	// Check if this schema is already applied
	var existingMigration MigrationRecord
	result := db.Where("version = ?", currentSchema).First(&existingMigration)
	if result.Error == nil {
		log.Println("Schema is up to date")
		return nil
	}

	log.Println("Applying smart migrations...")

	// Process each collection
	for _, collection := range collections {
		if err := migrateCollection(db, collection); err != nil {
			return fmt.Errorf("failed to migrate collection %s: %w", collection.Name, err)
		}
		log.Printf("Collection migrated: %s", collection.Name)
	}

	// Record this migration
	schemaJSON, _ := json.Marshal(collections)
	migration := MigrationRecord{
		ID:          uuid.New().String(),
		Version:     currentSchema,
		Description: fmt.Sprintf("Schema update with %d collections", len(collections)),
		Schema:      string(schemaJSON),
		AppliedAt:   time.Now(),
	}

	if err := db.Create(&migration).Error; err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	log.Println("Smart migrations completed successfully!")
	return nil
}

// migrateCollection migrates a single collection preserving data
func migrateCollection(db *gorm.DB, collection config.Collection) error {
	tableName := collection.Name

	// Check if table exists
	exists, err := TableExists(db, tableName)
	if err != nil {
		return err
	}

	if !exists {
		// Create new table with all constraints
		return CreateTable(db, collection)
	} else {
		// Update existing table preserving data
		return updateExistingTable(db, collection)
	}
}

// updateExistingTable updates existing table preserving data
func updateExistingTable(db *gorm.DB, collection config.Collection) error {
	tableName := collection.Name

	// Get existing columns
	existingColumns, err := GetTableColumns(db, tableName)
	if err != nil {
		return err
	}

	// Process each field in the new schema
	for _, field := range collection.Fields {
		if _, exists := existingColumns[field.Name]; !exists {
			// Add new column
			if err := AddColumn(db, tableName, field); err != nil {
				return fmt.Errorf("failed to add column %s: %w", field.Name, err)
			}
			log.Printf("Added column: %s.%s", tableName, field.Name)

			// Add foreign key constraint if relation exists
			if field.Relation != "" {
				if err := AddForeignKey(db, tableName, field); err != nil {
					log.Printf("Warning: Failed to add foreign key for %s.%s: %v", tableName, field.Name, err)
				} else {
					log.Printf("Added foreign key: %s.%s -> %s", tableName, field.Name, field.Relation)
				}
			}
		} else {
			// Column exists, check if type needs updating
			existing := existingColumns[field.Name]
			newType := getSQLType(field.Type)
			
			// Log type changes but don't auto-change to prevent data loss
			if existing.Type != newType {
				log.Printf("Column type change detected for %s.%s: %s -> %s (manual migration required)", 
					tableName, field.Name, existing.Type, newType)
			}
		}
	}

	// Note: We don't automatically drop columns to preserve data
	// This would require explicit migration scripts for column removal

	return nil
}


// generateSchemaHash generates a hash for the current schema
func generateSchemaHash(collections []config.Collection) string {
	data, _ := json.Marshal(collections)
	return fmt.Sprintf("v%d", len(string(data))%10000) // Simple hash for demo
}

// GetMigrationHistory returns the migration history
func GetMigrationHistory() ([]MigrationRecord, error) {
	db := GetDB()
	var migrations []MigrationRecord
	
	err := db.Order("applied_at DESC").Find(&migrations).Error
	return migrations, err
}

// RollbackToVersion rolls back to a specific schema version (advanced feature)
func RollbackToVersion(version string) error {
	// This would require storing reverse migrations
	// For now, just log the intent
	log.Printf("Rollback to version %s requested (not implemented)", version)
	return fmt.Errorf("rollback functionality not implemented yet")
}
