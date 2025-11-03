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

	// Check if any superuser exists
	var count int64
	db.Model(&models.SuperUser{}).Count(&count)

	if count == 0 {
		// Create default superuser
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.SuperUser.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		superuser := models.SuperUser{
			ID:           uuid.New().String(),
			Email:        cfg.SuperUser.Email,
			PasswordHash: string(hashedPassword),
			Role:         "admin",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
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

