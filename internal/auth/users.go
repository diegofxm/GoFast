package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
	"github.com/google/uuid"

	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/models"
)

// RegisterUser creates a new regular user
func RegisterUser(email, password, name string) (*models.User, error) {
	db := database.GetDB()

	// Check if user already exists
	var existingUser models.User
	if err := db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Generate verification token
	verificationToken, err := generateToken()
	if err != nil {
		return nil, err
	}

	// Create user
	user := models.User{
		ID:                uuid.New().String(),
		Email:             email,
		Password:          string(hashedPassword),
		Name:              name,
		Role:              "user",
		Verified:          false,
		EmailVerified:     false,
		VerificationToken: verificationToken,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	if err := db.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// AuthenticateUser validates user credentials (users + superusers)
func AuthenticateUser(email, password string) (interface{}, string, error) {
	db := database.GetDB()

	// Try regular user first
	var user models.User
	if err := db.Where("email = ?", email).First(&user).Error; err == nil {
		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err == nil {
			return &user, "user", nil
		}
	}

	// Try superuser
	var superuser models.SuperUser
	if err := db.Where("email = ?", email).First(&superuser).Error; err == nil {
		// Check password
		if err := bcrypt.CompareHashAndPassword([]byte(superuser.PasswordHash), []byte(password)); err == nil {
			return &superuser, "superuser", nil
		}
	}

	return nil, "", errors.New("invalid credentials")
}


// generateToken generates a random token for verification/reset
func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// RequestPasswordReset creates a password reset token
func RequestPasswordReset(email string) (*models.User, error) {
	db := database.GetDB()

	var user models.User
	if err := db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, errors.New("user not found")
	}

	// Generate reset token
	resetToken, err := generateToken()
	if err != nil {
		return nil, err
	}

	// Update user with reset token
	user.ResetToken = resetToken
	user.UpdatedAt = time.Now()

	if err := db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// ResetPassword resets user password with token
func ResetPassword(token, newPassword string) (*models.User, error) {
	db := database.GetDB()

	var user models.User
	if err := db.Where("reset_token = ? AND reset_token != ''", token).First(&user).Error; err != nil {
		return nil, errors.New("invalid or expired reset token")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Update user
	user.Password = string(hashedPassword)
	user.ResetToken = "" // Clear reset token
	user.UpdatedAt = time.Now()

	if err := db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
