package auth

import (
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"

	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/models"
)



// EnsureSuperUser creates the default superuser if it doesn't exist
func EnsureSuperUser(cfg config.AuthConfig) error {
	db := database.GetDB()

	// Debug: Print configuration values
	log.Printf("DEBUG: SuperUser Email: '%s'", cfg.SuperUser.Email)
	log.Printf("DEBUG: SuperUser Password: '%s'", cfg.SuperUser.Password)

	// Check if any superuser exists (using unified User model)
	var count int64
	db.Model(&models.User{}).Where("role = ?", "superuser").Count(&count)

	if count == 0 {
		// Create default superuser using unified User model
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.SuperUser.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		superuser := models.User{
			ID:        uuid.New().String(),
			Email:     cfg.SuperUser.Email,
			Password:  string(hashedPassword), // Note: Password field, not PasswordHash
			Role:      "superuser",           // Note: "superuser" role, not "admin"
			Verified:  true,                  // Superuser is pre-verified
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := db.Create(&superuser).Error; err != nil {
			return err
		}

		log.Printf("Superuser created: %s", cfg.SuperUser.Email)
		log.Printf("Password: %s", cfg.SuperUser.Password)
		log.Println("Please change the default password!")
	} else {
		log.Println("Superuser already exists")
	}

	return nil
}

