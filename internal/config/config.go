package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Config represents the complete GoFast configuration
type Config struct {
	Database    DatabaseConfig `json:"database"`
	Auth        AuthConfig     `json:"auth"`
	Collections []Collection   `json:"-"` // Collections are loaded separately
}

// SystemConfig represents the core system configuration (DB + Auth)
type SystemConfig struct {
	Database DatabaseConfig `json:"database"`
	Auth     AuthConfig     `json:"auth"`
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Driver     string           `json:"driver"` // sqlite, mysql, postgres
	Host       string           `json:"host,omitempty"`
	Port       int              `json:"port,omitempty"`
	Name       string           `json:"name,omitempty"`
	User       string           `json:"user,omitempty"`
	Password   string           `json:"password,omitempty"`
	Connection ConnectionConfig `json:"connection,omitempty"`
}

// ConnectionConfig contains driver-specific connection settings
type ConnectionConfig struct {
	File string `json:"file,omitempty"` // For SQLite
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


// SaveSystemConfig saves system configuration to data/config.json
func SaveSystemConfig(cfg SystemConfig) error {
	// Ensure data directory exists
	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("data/config.json", data, 0644)
}

// LoadSystemConfig loads system configuration from data/config.json
func LoadSystemConfig() (*SystemConfig, error) {
	data, err := os.ReadFile("data/config.json")
	if err != nil {
		return nil, err
	}

	var config SystemConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}


// LoadCollections loads all collections from data/migrations/ in numerical order
func LoadCollections() ([]Collection, error) {
	migrationsDir := "data/migrations"
	
	// Create migrations directory if it doesn't exist
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return nil, err
	}
	
	// Ensure basic migrations exist
	if err := ensureBasicMigrations(migrationsDir); err != nil {
		return nil, err
	}
	
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return nil, err
	}
	
	// Filter and sort JSON files by name (numerical order)
	var jsonFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			jsonFiles = append(jsonFiles, file.Name())
		}
	}
	sort.Strings(jsonFiles) // This ensures 0001_*.json comes before 0002_*.json
	
	var collections []Collection
	for _, fileName := range jsonFiles {
		filePath := fmt.Sprintf("%s/%s", migrationsDir, fileName)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read migration file %s: %w", fileName, err)
		}
		
		var collection Collection
		if err := json.Unmarshal(data, &collection); err != nil {
			return nil, fmt.Errorf("failed to parse migration file %s: %w", fileName, err)
		}
		
		// Skip user tables - they are created automatically by the auth system
		if collection.Name == "users" {
			fmt.Printf("Skipping user migration %s - users table is created automatically\n", fileName)
			continue
		}
		
		collections = append(collections, collection)
	}
	
	return collections, nil
}

// ensureBasicMigrations creates basic migration files if they don't exist
func ensureBasicMigrations(migrationsDir string) error {
	// Users table is created automatically by the auth system
	// No need to create migration files for system tables
	return nil
}

// LoadCompleteConfig loads system config and all collections
func LoadCompleteConfig() (*Config, error) {
	// Load system configuration
	systemConfig, err := LoadSystemConfig()
	if err != nil {
		return nil, err
	}
	
	// Load all collections
	collections, err := LoadCollections()
	if err != nil {
		return nil, err
	}
	
	// Combine into complete config
	config := &Config{
		Database:    systemConfig.Database,
		Auth:        systemConfig.Auth,
		Collections: collections,
	}
	
	return config, nil
}

// InteractiveSetup guides the user through initial configuration
func InteractiveSetup() (Config, error) {
	fmt.Println("System configuration not found.")
	fmt.Println("Welcome to GoFast! Let's set up your project.")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// Database setup
	dbConfig, err := selectDatabase(reader)
	if err != nil {
		return Config{}, err
	}

	// Superuser setup
	authConfig, err := setupAuth(reader)
	if err != nil {
		return Config{}, err
	}

	// Save system configuration
	systemConfig := SystemConfig{
		Database: dbConfig,
		Auth:     authConfig,
	}
	
	if err := SaveSystemConfig(systemConfig); err != nil {
		return Config{}, fmt.Errorf("failed to save system config: %w", err)
	}

	// Create migrations directory for future user collections
	migrationsDir := "data/migrations"
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return Config{}, fmt.Errorf("failed to create migrations directory: %w", err)
	}
	
	// Note: System tables (users, _superusers, _migrations) are created automatically

	// Create complete configuration
	cfg := Config{
		Database:    dbConfig,
		Auth:        authConfig,
		Collections: []Collection{}, // Empty - system tables are not collections
	}

	fmt.Println("System configuration saved to data/config.json")
	fmt.Println("System tables (users, _superusers, _migrations) will be created automatically")

	return cfg, nil
}

// selectDatabase handles database driver selection and configuration
func selectDatabase(reader *bufio.Reader) (DatabaseConfig, error) {
	fmt.Println("Database Configuration")
	fmt.Println("Select database driver:")
	fmt.Println("  1. MySQL - Production-ready relational database (recommended)")
	fmt.Println("  2. PostgreSQL - Advanced features and enterprise-grade")

	fmt.Print("Choice (1-2): ")
	choice, err := reader.ReadString('\n')
	if err != nil {
		return DatabaseConfig{}, err
	}

	choice = strings.TrimSpace(choice)
	switch choice {
	case "", "1":
		return configureMySQL(reader)
	case "2":
		return configurePostgreSQL(reader)
	default:
		return configureMySQL(reader) // Default to MySQL
	}
}


// configureMySQL configures MySQL database with validation
func configureMySQL(reader *bufio.Reader) (DatabaseConfig, error) {
	cfg := DatabaseConfig{
		Driver: "mysql",
		Host:   "localhost",
		Port:   3306,
		Name:   "gofast_db",
		User:   "root",
	}

	// Host validation with fallback
	cfg.Host = ValidateHost(reader, "Database host (localhost): ", "localhost")

	// Port validation with fallback
	cfg.Port = ValidatePort(reader, "Database port (3306): ", 3306)

	// Database name validation
	cfg.Name = PromptWithValidation(reader, "Database name (gofast_db): ", DatabaseNameValidator)
	if cfg.Name == "" {
		cfg.Name = "gofast_db"
	}

	// Database user validation
	cfg.User = PromptWithValidation(reader, "Database user (root): ", UserNameValidator)
	if cfg.User == "" {
		cfg.User = "root"
	}

	// Password input
	fmt.Print("Database password: ")
	if password, err := reader.ReadString('\n'); err == nil {
		cfg.Password = strings.TrimSpace(password)
		if cfg.Password == "" {
			fmt.Println("Warning: Empty password is not recommended for production")
		}
	}

	return cfg, nil
}

// configurePostgreSQL configures PostgreSQL database with validation
func configurePostgreSQL(reader *bufio.Reader) (DatabaseConfig, error) {
	cfg := DatabaseConfig{
		Driver: "postgres",
		Host:   "localhost",
		Port:   5432,
		Name:   "gofast_db",
		User:   "postgres",
	}

	// Host validation with fallback
	cfg.Host = ValidateHost(reader, "Database host (localhost): ", "localhost")

	// Port validation with fallback
	cfg.Port = ValidatePort(reader, "Database port (5432): ", 5432)

	// Database name validation
	cfg.Name = PromptWithValidation(reader, "Database name (gofast_db): ", DatabaseNameValidator)
	if cfg.Name == "" {
		cfg.Name = "gofast_db"
	}

	// Database user validation
	cfg.User = PromptWithValidation(reader, "Database user (postgres): ", PostgresUserNameValidator)
	if cfg.User == "" {
		cfg.User = "postgres"
	}

	// Password input
	fmt.Print("Database password: ")
	if password, err := reader.ReadString('\n'); err == nil {
		cfg.Password = strings.TrimSpace(password)
		if cfg.Password == "" {
			fmt.Println("Warning: Empty password is not recommended for production")
		}
	}

	return cfg, nil
}

// setupAuth configures authentication settings with validation
func setupAuth(reader *bufio.Reader) (AuthConfig, error) {
	fmt.Println("Authentication Configuration")

	cfg := AuthConfig{
		SuperUser: SuperUser{
			Email:    "admin@gofast.dev",
			Password: "admin123",
		},
	}

	// Email validation
	cfg.SuperUser.Email = PromptWithValidation(reader, "Superuser email (admin@gofast.dev): ", EmailValidator)
	if cfg.SuperUser.Email == "" {
		cfg.SuperUser.Email = "admin@gofast.dev"
	}

	// Password validation
	cfg.SuperUser.Password = PromptWithValidation(reader, "Superuser password (admin123): ", PasswordValidator)
	if cfg.SuperUser.Password == "" {
		cfg.SuperUser.Password = "admin123"
	}

	// Security warning for default password
	if cfg.SuperUser.Password == "admin123" {
		fmt.Println("Warning: Using default password 'admin123' is not secure for production")
	}

	// Generate JWT secret
	jwtSecret, err := generateJWTSecret()
	if err != nil {
		return cfg, err
	}
	cfg.JWTSecret = jwtSecret

	fmt.Println("JWT secret generated automatically")
	fmt.Println()

	return cfg, nil
}

// generateJWTSecret generates a random JWT secret
func generateJWTSecret() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

