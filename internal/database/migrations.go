package database

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/models"
	"github.com/diegofxm/gofast/internal/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// createMigrationsTable creates the migrations table using database-agnostic approach
func createMigrationsTable(db *gorm.DB, cfg config.DatabaseConfig) error {
	// Check if table already exists
	if db.Migrator().HasTable("_migrations") {
		return nil // Table already exists
	}

	// Get driver for database-specific SQL
	driver, err := GetDriver(cfg)
	if err != nil {
		return err
	}

	var createSQL string
	switch driver.GetDriverName() {
	case "postgres":
		createSQL = `
		CREATE TABLE _migrations (
			id VARCHAR(36) PRIMARY KEY,
			version VARCHAR(255) NOT NULL,
			description VARCHAR(255) NOT NULL,
			schema TEXT,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`
	case "sqlite":
		createSQL = `
		CREATE TABLE _migrations (
			id TEXT PRIMARY KEY,
			version TEXT NOT NULL,
			description TEXT NOT NULL,
			schema TEXT,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`
	default: // MySQL
		createSQL = `
		CREATE TABLE _migrations (
			id VARCHAR(36) PRIMARY KEY,
			version VARCHAR(255) NOT NULL,
			description VARCHAR(255) NOT NULL,` +
			" `schema` TEXT," + `
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`
	}

	return db.Exec(createSQL).Error
}

// createSuperUsersTable function removed - superusers are now unified in _users table

// createMediaTable creates the media table for library system (on-demand)
func createMediaTable(db *gorm.DB, cfg config.DatabaseConfig) error {
	// Check if table already exists
	if db.Migrator().HasTable("media") {
		return nil // Table already exists
	}

	// Get driver for database-specific SQL
	driver, err := GetDriver(cfg)
	if err != nil {
		return err
	}

	var createSQL string
	switch driver.GetDriverName() {
	case "postgres":
		createSQL = `
		CREATE TABLE media (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			filename VARCHAR(255) NOT NULL,
			title VARCHAR(255),
			description TEXT,
			file_size BIGINT NOT NULL,
			mime_type VARCHAR(100) NOT NULL,
			file_path VARCHAR(500) NOT NULL,
			metadata TEXT,
			related_to VARCHAR(255),
			has_thumbnails BOOLEAN DEFAULT FALSE,
			thumbnail_path VARCHAR(500),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`
	case "sqlite":
		createSQL = `
		CREATE TABLE media (
			id TEXT PRIMARY KEY,
			filename TEXT NOT NULL,
			title TEXT,
			description TEXT,
			file_size INTEGER NOT NULL,
			mime_type TEXT NOT NULL,
			file_path TEXT NOT NULL,
			metadata TEXT,
			related_to TEXT,
			has_thumbnails INTEGER DEFAULT 0,
			thumbnail_path TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`
	default: // MySQL
		createSQL = `
		CREATE TABLE media (
			id VARCHAR(36) PRIMARY KEY,
			filename VARCHAR(255) NOT NULL,
			title VARCHAR(255),
			description TEXT,
			file_size BIGINT NOT NULL,
			mime_type VARCHAR(100) NOT NULL,
			file_path VARCHAR(500) NOT NULL,
			metadata TEXT,
			related_to VARCHAR(255),
			has_thumbnails BOOLEAN DEFAULT FALSE,
			thumbnail_path VARCHAR(500),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`
	}

	return db.Exec(createSQL).Error
}

// EnsureMediaTable creates the media table if it doesn't exist (on-demand)
func EnsureMediaTable() error {
	db := GetDB()
	
	// Simple check: if table exists, assume it's correct
	if db.Migrator().HasTable("media") {
		return nil // Table already exists
	}

	// Get config for database type
	cfg := config.DatabaseConfig{
		Driver: os.Getenv("DB_DRIVER"),
	}

	log.Println("Creating media table on first upload...")
	return createMediaTable(db, cfg)
}

// createSuperUsersTable creates the _superusers table using database-agnostic approach
func createSuperUsersTable(db *gorm.DB, cfg config.DatabaseConfig) error {
	// Check if table already exists
	if db.Migrator().HasTable("_superusers") {
		return nil // Table already exists
	}

	// Get driver for database-specific SQL
	driver, err := GetDriver(cfg)
	if err != nil {
		return err
	}

	var createSQL string
	switch driver.GetDriverName() {
	case "postgres":
		createSQL = `
		CREATE TABLE _superusers (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			avatar VARCHAR(255),
			verified BOOLEAN DEFAULT FALSE,
			email_verified BOOLEAN DEFAULT FALSE,
			verification_token VARCHAR(255),
			reset_token VARCHAR(255),
			role VARCHAR(50) DEFAULT 'user',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`
	case "sqlite":
		createSQL = `
		CREATE TABLE _superusers (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			name TEXT,
			avatar TEXT,
			verified INTEGER DEFAULT 0,
			email_verified INTEGER DEFAULT 0,
			verification_token TEXT,
			reset_token TEXT,
			role TEXT DEFAULT 'user',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`
	default: // MySQL
		createSQL = `
		CREATE TABLE _superusers (
			id VARCHAR(36) PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			avatar VARCHAR(255),
			verified BOOLEAN DEFAULT FALSE,
			email_verified BOOLEAN DEFAULT FALSE,
			verification_token VARCHAR(255),
			reset_token VARCHAR(255),
			role VARCHAR(50) DEFAULT 'user',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)`
	}

	return db.Exec(createSQL).Error
}

// SmartMigrate performs intelligent migrations preserving data
func SmartMigrate(collections []types.Collection, cfg config.DatabaseConfig) error {
	db := GetDB()

	// Create migrations table using raw SQL to avoid PostgreSQL issues
	if err := createMigrationsTable(db, cfg); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Note: _superusers table contains system users (superusers, admins)

	// Create superusers table using raw SQL to avoid PostgreSQL issues
	if err := createSuperUsersTable(db, cfg); err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Create media table for library system
	if err := createMediaTable(db, cfg); err != nil {
		return fmt.Errorf("failed to create media table: %w", err)
	}

	log.Println("System tables created/updated")

	// Get current schema version
	currentSchema := generateSchemaHash(collections)

	// Check if this schema is already applied
	var existingMigration models.MigrationRecord
	result := db.Where("version = ?", currentSchema).First(&existingMigration)
	if result.Error == nil {
		log.Println("Schema is up to date")
		return nil
	}

	log.Println("Applying smart migrations...")

	// Collections are already sorted by LoadCollections() in numerical order
	// Process each collection in migration order
	for _, collection := range collections {
		if err := migrateCollection(db, collection, cfg); err != nil {
			return fmt.Errorf("failed to migrate collection %s: %w", collection.Name, err)
		}
		log.Printf("Collection migrated: %s", collection.Name)
	}

	// Record this migration
	schemaJSON, _ := json.Marshal(collections)
	migration := models.MigrationRecord{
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
func migrateCollection(db *gorm.DB, collection types.Collection, cfg config.DatabaseConfig) error {
	tableName := collection.Name
	log.Printf("Migrating collection: %s", tableName)

	// Check if table exists
	log.Printf("Checking if table exists: %s", tableName)
	exists, err := TableExists(db, tableName)
	if err != nil {
		log.Printf("TableExists failed for %s: %v", tableName, err)
		return err
	}
	log.Printf("Table %s exists: %v", tableName, exists)

	if !exists {
		// Create new table with all constraints
		return CreateTable(db, collection, cfg)
	} else {
		// Update existing table preserving data
		return updateExistingTable(db, collection, cfg)
	}
}

// updateExistingTable updates existing table preserving data
func updateExistingTable(db *gorm.DB, collection types.Collection, cfg config.DatabaseConfig) error {
	tableName := collection.Name
	log.Printf("Updating existing table: %s", tableName)

	// Get existing columns
	log.Printf("Getting existing columns for table: %s", tableName)
	existingColumns, err := GetTableColumns(db, tableName)
	if err != nil {
		log.Printf("GetTableColumns failed for %s: %v", tableName, err)
		return err
	}
	log.Printf("Found %d existing columns in table %s", len(existingColumns), tableName)

	// Process each field in the new schema
	for _, field := range collection.Fields {
		if _, exists := existingColumns[field.Name]; !exists {
			// Add new column
			if err := AddColumn(db, tableName, field, cfg); err != nil {
				return fmt.Errorf("failed to add column %s: %w", field.Name, err)
			}
			log.Printf("Added column: %s.%s", tableName, field.Name)

			// Add foreign key constraint if relation exists
			if field.Relation != nil {
				if err := AddForeignKey(db, tableName, field); err != nil {
					log.Printf("Warning: Failed to add foreign key for %s.%s: %v", tableName, field.Name, err)
				} else {
					log.Printf("Added foreign key: %s.%s -> %s", tableName, field.Name, field.Relation.Target)
				}
			}
		} else {
			// Column exists, check if type needs updating
			existing := existingColumns[field.Name]
			driver, _ := GetDriver(cfg)
			newType := driver.GetSQLType(string(field.Type))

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
func generateSchemaHash(collections []types.Collection) string {
	data, _ := json.Marshal(collections)
	return fmt.Sprintf("v%d", len(string(data))%10000) // Simple hash for demo
}

// GetMigrationHistory returns the migration history
func GetMigrationHistory() ([]models.MigrationRecord, error) {
	db := GetDB()
	var migrations []models.MigrationRecord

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
