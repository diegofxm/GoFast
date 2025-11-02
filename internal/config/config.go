package config

import (
	"encoding/json"
	"os"
)

// Config represents the complete GoFast configuration
type Config struct {
	Database    DatabaseConfig `json:"database"`
	Auth        AuthConfig     `json:"auth"`
	Collections []Collection   `json:"collections"`
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	SuperUser SuperUser `json:"superuser"`
	JWTSecret string    `json:"jwt_secret"`
}

// SuperUser represents the default admin user
type SuperUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Collection represents a database table/collection
type Collection struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

// Field represents a table field/column
type Field struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Primary  bool   `json:"primary,omitempty"`
	Unique   bool   `json:"unique,omitempty"`
	Required bool   `json:"required,omitempty"`
	Relation string `json:"relation,omitempty"` // e.g., "users.id"
}

// LoadConfig loads configuration from JSON file
func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// GetDefaultConfig returns a default configuration
func GetDefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     3306,
			Name:     "gofast_db",
			User:     "root",
			Password: "",
		},
		Auth: AuthConfig{
			SuperUser: SuperUser{
				Email:    "admin@gofast.dev",
				Password: "admin123",
			},
			JWTSecret: "your-super-secret-jwt-key-change-this",
		},
		Collections: []Collection{
			{
				Name: "users",
				Fields: []Field{
					{Name: "id", Type: "uuid", Primary: true},
					{Name: "email", Type: "string", Unique: true, Required: true},
					{Name: "password", Type: "string", Required: true},
					{Name: "name", Type: "string"},
					{Name: "avatar", Type: "string"},
					{Name: "verified", Type: "bool"},
				},
			},
		},
	}
}

// CreateDefaultConfig creates a default collections.json file
func CreateDefaultConfig(filename string) error {
	config := GetDefaultConfig()
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
