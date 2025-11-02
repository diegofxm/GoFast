package auth

import (
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
)

// SuperUser represents the admin user in database
type SuperUser struct {
	ID           string    `gorm:"primaryKey;type:char(36)" json:"id"`
	Email        string    `gorm:"unique;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"default:admin" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName returns the table name for SuperUser
func (SuperUser) TableName() string {
	return "_superusers"
}

// CreateSuperUserTable creates the superuser table
func CreateSuperUserTable() error {
	db := database.GetDB()
	if err := db.AutoMigrate(&SuperUser{}); err != nil {
		return err
	}
	log.Println("Superuser table created/updated")
	return nil
}

// EnsureSuperUser creates the default superuser if it doesn't exist
func EnsureSuperUser(cfg config.AuthConfig) error {
	db := database.GetDB()

	// Check if any superuser exists
	var count int64
	db.Model(&SuperUser{}).Count(&count)

	if count == 0 {
		// Create default superuser
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.SuperUser.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		superuser := SuperUser{
			ID:           uuid.New().String(),
			Email:        cfg.SuperUser.Email,
			PasswordHash: string(hashedPassword),
			Role:         "admin",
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

// ValidateCredentials validates user credentials
func ValidateCredentials(email, password string) (*SuperUser, error) {
	db := database.GetDB()

	var user SuperUser
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, err
	}

	return &user, nil
}

// GenerateJWT generates a JWT token for the user
func GenerateJWT(user *SuperUser, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateJWT validates a JWT token
func ValidateJWT(tokenString, secret string) (*jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, jwt.ErrInvalidKey
	}

	return &claims, nil
}
