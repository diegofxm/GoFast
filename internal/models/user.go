package models

import "time"

// User represents a regular user in the system
type User struct {
	ID                string    `gorm:"primaryKey" json:"id"`
	Email             string    `gorm:"unique;not null" json:"email"`
	Password          string    `gorm:"not null" json:"-"` // Password hash, hidden from JSON
	Name              string    `json:"name"`
	Avatar            string    `json:"avatar"`
	Verified          bool      `gorm:"default:false" json:"verified"`
	EmailVerified     bool      `gorm:"default:false" json:"email_verified"`
	VerificationToken string    `json:"-"` // Hidden from JSON
	ResetToken        string    `json:"-"` // Hidden from JSON
	Role              string    `gorm:"default:user" json:"role"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// TableName returns the table name for User
func (User) TableName() string {
	return "users"
}

// IsAdmin checks if user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

// IsUser checks if user has regular user role
func (u *User) IsUser() bool {
	return u.Role == "user"
}
