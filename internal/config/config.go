package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/diegofxm/gofast/internal/types"
	"github.com/diegofxm/gofast/internal/validators"
)

// Config represents the complete GoFast configuration
type Config struct {
	Database    DatabaseConfig `json:"database"`
	Auth        AuthConfig     `json:"auth"`
	Collections []types.Collection `json:"-"` // Collections are loaded from types system
	ServerPort  string         `json:"-"` // Server port from environment
}

// Note: SystemConfig removed - configuration now handled via .env files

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

// SuperUser represents the system administrator (not exposed in API)
type SuperUser struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Note: types.Collection and Field types moved to internal/types/
// Use types.types.Collection and types.Field instead

// Note: Configuration is now handled via .env files
// Legacy config.json functions removed in favor of environment variables

// LoadCollections loads all collections from storage/migrations/ in numerical order
func LoadCollections() ([]types.Collection, error) {
	migrationsDir := "storage/migrations"
	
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
	
	var collections []types.Collection
	for _, fileName := range jsonFiles {
		filePath := fmt.Sprintf("%s/%s", migrationsDir, fileName)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read migration file %s: %w", fileName, err)
		}
		
		var collection types.Collection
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

	// Configuration is now handled via .env files
	// No need to save system config to JSON

	// Create migrations directory for future user collections
	migrationsDir := "storage/migrations"
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return Config{}, fmt.Errorf("failed to create migrations directory: %w", err)
	}
	
	// Note: System tables (_superusers, media, _migrations) are created automatically

	// Create complete configuration
	cfg := Config{
		Database:    dbConfig,
		Auth:        authConfig,
		Collections: []types.Collection{}, // Empty - system tables are not collections
	}

	fmt.Println("Configuration will be loaded from .env file")
	fmt.Println("System tables (_superusers, media, _migrations) created automatically")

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
		return configureMySQL(reader)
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
	cfg.Host = validators.ValidateHost(reader, "Database host (localhost): ", "localhost")

	// Port validation with fallback
	cfg.Port = validators.ValidatePort(reader, "Database port (3306): ", 3306)

	// Database name validation
	cfg.Name = validators.PromptWithValidation(reader, "Database name (gofast_db): ", validators.DatabaseNameValidator)
	if cfg.Name == "" {
		cfg.Name = "gofast_db"
	}

	// Database user validation
	cfg.User = validators.PromptWithValidation(reader, "Database user (root): ", validators.UserNameValidator)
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
	cfg.Host = validators.ValidateHost(reader, "Database host (localhost): ", "localhost")

	// Port validation with fallback
	cfg.Port = validators.ValidatePort(reader, "Database port (5432): ", 5432)

	// Database name validation
	cfg.Name = validators.PromptWithValidation(reader, "Database name (gofast_db): ", validators.DatabaseNameValidator)
	if cfg.Name == "" {
		cfg.Name = "gofast_db"
	}

	// Database user validation
	cfg.User = validators.PromptWithValidation(reader, "Database user (postgres): ", validators.PostgresUserNameValidator)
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
	cfg.SuperUser.Email = validators.PromptWithValidation(reader, "SuperUser email (admin@gofast.dev): ", validators.EmailValidator)
	if cfg.SuperUser.Email == "" {
		cfg.SuperUser.Email = "admin@gofast.dev"
	}

	// Password validation
	cfg.SuperUser.Password = validators.PromptWithValidation(reader, "SuperUser password (admin123): ", validators.PasswordValidator)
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

// ===== ENVIRONMENT CONFIGURATION =====

// EnvConfig holds environment-based configuration
type EnvConfig struct {
	// Database configuration
	DBDriver   string
	DBHost     string
	DBPort     int
	DBName     string
	DBUser     string
	DBPassword string

	// JWT secrets
	JWTSecret string

	// Initial superuser (only for setup)
	SuperUserEmail    string
	SuperUserPassword string

	// Server config
	ServerPort string
	Debug      bool
}

// loadEnvFile loads environment variables from .env file
func loadEnvFile() error {
	file, err := os.Open(".env")
	if err != nil {
		return err // .env file doesn't exist
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file first
	if err := loadEnvFile(); err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	config := &EnvConfig{
		// Database
		DBDriver:   getEnv("DB_DRIVER", "sqlite"),
		DBHost:     getEnv("DB_HOST", ""),
		DBPort:     getEnvInt("DB_PORT", 0),
		DBName:     getEnv("DB_NAME", "storage/data.db"),
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),

		// JWT
		JWTSecret: getEnv("JWT_SECRET", ""),

		// Superuser
		SuperUserEmail:    getEnv("SUPERUSER_EMAIL", "admin@gofast.local"),
		SuperUserPassword: getEnv("SUPERUSER_PASSWORD", ""),

		// Server
		ServerPort: getEnv("SERVER_PORT", "3000"),
		Debug:      getEnvBool("DEBUG", false),
	}

	// Note: DB_PASSWORD can be empty for local development

	if config.JWTSecret == "" {
		// Generate a secure JWT secret if not provided
		config.JWTSecret = generateSecureSecret()
		fmt.Println("[WARN] JWT_SECRET not set, generated temporary secret")
		fmt.Println("[INFO] Set JWT_SECRET environment variable for production")
	}

	if config.SuperUserPassword == "" {
		return nil, fmt.Errorf("SUPERUSER_PASSWORD environment variable is required for initial setup")
	}

	// Convert to Config and return
	return config.ConvertToConfig(), nil
}

// ConvertToConfig converts EnvConfig to Config for compatibility
func (env *EnvConfig) ConvertToConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			Driver:   env.DBDriver,
			Host:     env.DBHost,
			Port:     env.DBPort,
			Name:     env.DBName,
			User:     env.DBUser,
			Password: env.DBPassword,
		},
		Auth: AuthConfig{
			SuperUser: SuperUser{
				Email:    env.SuperUserEmail,
				Password: env.SuperUserPassword,
			},
			JWTSecret: env.JWTSecret,
		},
		Collections: []types.Collection{}, // Will be loaded from migrations
		ServerPort:  env.ServerPort,
	}
}

// LoadCollectionsFromMigrations loads collections from storage/migrations/ directory
func LoadCollectionsFromMigrations() ([]types.Collection, error) {
	migrationsDir := "storage/migrations"
	
	// Check if migrations directory exists
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		// Return empty collections if no migrations directory
		return []types.Collection{}, nil
	}

	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.json"))
	if err != nil {
		return nil, err
	}

	var collections []types.Collection
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue // Skip invalid files
		}

		var collection types.Collection
		if err := json.Unmarshal(data, &collection); err != nil {
			continue // Skip invalid JSON
		}

		collections = append(collections, collection)
	}

	return collections, nil
}

// LoadCompleteConfig loads complete configuration from environment and migrations
func LoadCompleteConfig() (*Config, error) {
	// Load configuration from environment
	config, err := LoadConfig()
	if err != nil {
		return nil, err
	}

	// Load collections from migrations
	collections, err := LoadCollectionsFromMigrations()
	if err != nil {
		return nil, err
	}

	// Add system users collection for CRUD endpoints
	usersCollection := types.Collection{
		Name: "users",
		Fields: []types.Field{
			{Name: "id", Type: types.TypeUUID, Primary: true, Required: true},
			{Name: "email", Type: types.TypeEmail, Required: true, Unique: true},
			{Name: "password", Type: types.TypePassword, Required: true},
			{Name: "name", Type: types.TypeString},
			{Name: "avatar", Type: types.TypeString},
			{Name: "verified", Type: types.TypeBool},
			{Name: "email_verified", Type: types.TypeBool},
			{Name: "verification_token", Type: types.TypeString},
			{Name: "reset_token", Type: types.TypeString},
			{Name: "role", Type: types.TypeString, Required: true},
			{Name: "created_at", Type: types.TypeTimestamp},
			{Name: "updated_at", Type: types.TypeTimestamp},
		},
	}

	// Prepend users collection to make it appear first in Swagger
	collections = append([]types.Collection{usersCollection}, collections...)
	config.Collections = collections
	return config, nil
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvBool gets boolean environment variable
func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// getEnvInt gets integer environment variable
func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// generateSecureSecret generates a secure JWT secret
func generateSecureSecret() string {
	// Generate 32 random bytes
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback if crypto/rand fails
		return "CHANGE_ME_IN_PRODUCTION_" + fmt.Sprintf("%d", os.Getpid())
	}
	return hex.EncodeToString(bytes)
}
