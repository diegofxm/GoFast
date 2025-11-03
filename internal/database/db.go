package database

import (
	"fmt"
	"log"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/diegofxm/gofast/internal/config"
)

// DB holds the database connection
var DB *gorm.DB

// Connect establishes database connection using the appropriate driver
func Connect(cfg config.DatabaseConfig) error {
	// Get the appropriate driver using factory pattern
	driver, err := GetDriver(cfg)
	if err != nil {
		return fmt.Errorf("failed to get database driver: %w", err)
	}

	// Get the dialector from the driver
	dialector := driver.GetDialector(cfg)

	// Open database connection
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	DB = db
	
	// Log connection info based on driver type
	if driver.RequiresServer() {
		log.Printf("Connected to %s database: %s@%s:%d/%s", 
			driver.GetDriverName(), cfg.User, cfg.Host, cfg.Port, cfg.Name)
	} else {
		log.Printf("Connected to %s database: %s", 
			driver.GetDriverName(), cfg.Connection.File)
	}
	
	return nil
}

// GetDB returns the database connection
func GetDB() *gorm.DB {
	return DB
}
