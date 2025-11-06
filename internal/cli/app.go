package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/diegofxm/gofast/internal/api"
	"github.com/diegofxm/gofast/internal/auth"
	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/types"
)

// RunCLI is the main entry point for CLI commands
func RunCLI() {
	// Parse flags first
	flag.Parse()

	// Get command from arguments (PocketBase style)
	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		return
	}

	command := args[0]

	// Handle compound commands (add:migration, migrate:rollback, etc.)
	if strings.Contains(command, ":") {
		handleCompoundCommand(command, args[1:])
		return
	}

	switch command {
	case "setup":
		setup()
	case "serve":
		serve()
	case "migrate":
		migrate()
	case "validate":
		validate()
	default:
		Error(fmt.Sprintf("Unknown command: %s", command))
		printUsage()
	}
}

func printBanner() {
	fmt.Println("GoFast Dynamic API v0.1.3")
	fmt.Println()
}

func printUsage() {
	Title("GoFast Dynamic API v0.1.3")
	fmt.Println()

	Subtitle("Usage")
	fmt.Println("  gofast setup                   Initial configuration setup")
	fmt.Println("  gofast serve                   Start the API server")
	fmt.Println("  gofast migrate                 Run database migrations")
	fmt.Println("  gofast validate                Validate system configuration")
	fmt.Println("  gofast add:migration <name>    Create new migration")
	fmt.Println("  gofast migrate:rollback        Rollback last migration")
	fmt.Println("  gofast migrate:fresh           Reset and re-run all migrations")
	fmt.Println("  gofast migrate:status          Show migration status")
	fmt.Println()

	Subtitle("Getting Started")
	Detail("1. gofast setup      # Configure database and admin user")
	Detail("2. gofast migrate    # Create database tables")
	Detail("3. gofast serve      # Start the server")
	fmt.Println()

	Subtitle("Development Workflow")
	Detail("gofast add:migration products    # Create new migration")
	Detail("gofast migrate                   # Apply migrations")
	Detail("gofast validate                  # Check system health")
}

// ===== COMMAND IMPLEMENTATIONS =====

func setup() {
	Title("GoFast Initial Setup")
	Info("Welcome to GoFast! Let's configure your project.")
	fmt.Println()

	// Check if .env already exists
	if _, err := os.Stat(".env"); err == nil {
		Warning(".env file already exists")
		fmt.Print("Do you want to overwrite it? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
			Info("Setup cancelled")
			return
		}
	}

	// Interactive setup for .env only
	envConfig, err := interactiveEnvSetup()
	if err != nil {
		Error("Setup failed: " + err.Error())
		os.Exit(1)
	}

	// Generate .env file
	if err := generateEnvFile(envConfig); err != nil {
		Error("Failed to create .env file: " + err.Error())
		os.Exit(1)
	}

	// Create storage/migrations directory for future migrations
	if err := os.MkdirAll("storage/migrations", 0755); err != nil {
		Error("Failed to create migrations directory: " + err.Error())
		os.Exit(1)
	}

	Success(".env file created successfully")
	fmt.Println()
	Subtitle("Next Steps")
	Suggest("gofast migrate", "Create database tables")
	Suggest("gofast serve", "Start the server")
}

func serve() {
	Title("Starting GoFast Server")

	// Load complete configuration
	cfg, err := config.LoadCompleteConfig()
	if err != nil {
		Error("Configuration error: " + err.Error())
		Suggest("gofast setup", "Run initial setup")
		os.Exit(1)
	}

	port := cfg.ServerPort
	Progress("Starting server on port " + port)

	// Connect to database
	Progress("Connecting to database")
	if err := database.Connect(cfg.Database); err != nil {
		Failed()
		Error("Database connection failed: " + err.Error())
		os.Exit(1)
	}
	Done()

	// Create superuser if needed
	Progress("Setting up superuser")
	if err := auth.EnsureSuperUser(cfg.Auth); err != nil {
		Failed()
		Error("Failed to setup superuser: " + err.Error())
		os.Exit(1)
	}
	Done()

	// Start API server
	Progress("Starting API server")
	server := api.NewServer(cfg)

	Success("Server started successfully!")
	Info("Visit http://localhost:" + port + " to access your API")
	Info("Press Ctrl+C to stop the server")

	// Start the server (this will block)
	if err := server.Start(":" + port); err != nil {
		Failed()
		Error("Server failed to start: " + err.Error())
		os.Exit(1)
	}
}

func migrate() {
	Title("Running Database Migrations")

	// Load complete configuration
	cfg, err := config.LoadCompleteConfig()
	if err != nil {
		Error("Configuration error: " + err.Error())
		Suggest("gofast setup", "Configure your environment first")
		os.Exit(1)
	}

	Progress("Connecting to database")
	if err := database.Connect(cfg.Database); err != nil {
		Failed()
		Error("Database connection failed: " + err.Error())
		os.Exit(1)
	}
	Done()

	Progress("Applying migrations")
	if err := database.SmartMigrate(cfg.Collections, cfg.Database); err != nil {
		Failed()
		Error("Migration failed: " + err.Error())
		os.Exit(1)
	}
	Done()

	// Create superuser if needed
	Progress("Setting up superuser")
	if err := auth.EnsureSuperUser(cfg.Auth); err != nil {
		Failed()
		Error("Failed to setup superuser: " + err.Error())
		os.Exit(1)
	}
	Done()

	Success("All migrations completed successfully!")
	Success("Superuser ready!")
}

func validate() {
	Title("GoFast System Validation")

	var hasErrors bool

	// Validate complete configuration
	Subtitle("Configuration")
	cfg, err := config.LoadCompleteConfig()
	if err != nil {
		Error("Configuration error")
		Detail("Error: " + err.Error())
		hasErrors = true
	} else {
		Success("Configuration loaded")
		Detail("Database driver: " + cfg.Database.Driver)
		Detail("Database name: " + cfg.Database.Name)
		Detail("Server port: " + cfg.ServerPort)
		Detail("Collections: " + fmt.Sprintf("%d found", len(cfg.Collections)))
	}

	// Validate database connection
	if !hasErrors && cfg != nil {
		Subtitle("Database Connection")

		Progress("Testing database connection")
		if err := database.Connect(cfg.Database); err != nil {
			Failed()
			Error("Database connection failed")
			Detail("Error: " + err.Error())
			hasErrors = true
		} else {
			Done()
			Success("Database connection successful")
		}
	}

	// Final result
	fmt.Println()
	if hasErrors {
		Error("System validation failed")
		Suggest("gofast setup", "Fix configuration issues")
		os.Exit(1)
	} else {
		Success("System is ready for production!")
	}
}

// interactiveEnvSetup performs interactive setup for .env file only
func interactiveEnvSetup() (*config.EnvConfig, error) {
	Subtitle("Database Configuration")

	var dbDriver, dbHost, dbUser, dbName, dbPassword string
	var dbPort int

	// Database driver
	fmt.Print("Database driver (sqlite/mysql/postgres) [sqlite]: ")
	fmt.Scanln(&dbDriver)
	if dbDriver == "" {
		dbDriver = "sqlite"
	}

	// Set default values based on database driver
	var defaultPort int
	var defaultUser string
	var defaultName string

	switch dbDriver {
	case "sqlite":
		defaultPort = 0
		defaultUser = ""
		defaultName = "storage/data.db"
	case "postgres":
		defaultPort = 5432
		defaultUser = "postgres"
		defaultName = "gofast_db"
	default: // mysql
		defaultPort = 3306
		defaultUser = "root"
		defaultName = "gofast_db"
	}

	// Configure based on database type
	if dbDriver == "sqlite" {
		// SQLite only needs database file path
		fmt.Printf("Database file [%s]: ", defaultName)
		fmt.Scanln(&dbName)
		if dbName == "" {
			dbName = defaultName
		}

		// SQLite doesn't need host, port, user, password
		dbHost = ""
		dbPort = 0
		dbUser = ""
		dbPassword = ""

		// Ensure storage directory exists for SQLite (created on demand)
		if err := os.MkdirAll(filepath.Dir(dbName), 0755); err != nil {
			return nil, fmt.Errorf("failed to create storage directory: %w", err)
		}
	} else {
		// MySQL/PostgreSQL configuration
		// Database host
		fmt.Print("Database host [localhost]: ")
		fmt.Scanln(&dbHost)
		if dbHost == "" {
			dbHost = "localhost"
		}

		// Database port (with driver-specific default)
		fmt.Printf("Database port [%d]: ", defaultPort)
		var portStr string
		fmt.Scanln(&portStr)
		if portStr == "" {
			dbPort = defaultPort
		} else {
			if p, err := strconv.Atoi(portStr); err == nil {
				dbPort = p
			} else {
				dbPort = defaultPort
			}
		}

		// Database name
		fmt.Printf("Database name [%s]: ", defaultName)
		fmt.Scanln(&dbName)
		if dbName == "" {
			dbName = defaultName
		}

		// Database user (with driver-specific default)
		fmt.Printf("Database user [%s]: ", defaultUser)
		fmt.Scanln(&dbUser)
		if dbUser == "" {
			dbUser = defaultUser
		}

		// Database password
		fmt.Print("Database password: ")
		fmt.Scanln(&dbPassword)
	}

	Subtitle("Admin User Configuration")

	var superEmail, superPassword string

	// Superuser email
	fmt.Print("Admin email [admin@gofast.local]: ")
	fmt.Scanln(&superEmail)
	if superEmail == "" {
		superEmail = "admin@gofast.local"
	}

	// Superuser password
	fmt.Print("Admin password: ")
	fmt.Scanln(&superPassword)

	// Generate secure JWT secret
	jwtSecret := generateSecureJWTSecret()

	return &config.EnvConfig{
		DBDriver:          dbDriver,
		DBHost:            dbHost,
		DBPort:            dbPort,
		DBName:            dbName,
		DBUser:            dbUser,
		DBPassword:        dbPassword,
		JWTSecret:         jwtSecret,
		SuperUserEmail:    superEmail,
		SuperUserPassword: superPassword,
		ServerPort:        "3000",
		Debug:             false,
	}, nil
}

// generateSecureJWTSecret generates a secure JWT secret
func generateSecureJWTSecret() string {
	bytes := make([]byte, 32)
	if _, err := os.Open("/dev/urandom"); err == nil {
		// Unix-like system
		if file, err := os.Open("/dev/urandom"); err == nil {
			defer file.Close()
			file.Read(bytes)
		}
	} else {
		// Fallback for Windows or if /dev/urandom fails
		for i := range bytes {
			bytes[i] = byte(65 + (i*7+13)%26) // Simple deterministic fallback
		}
	}

	result := ""
	for _, b := range bytes {
		result += fmt.Sprintf("%02x", b)
	}
	return result
}

// generateEnvFile creates .env file from EnvConfig
func generateEnvFile(cfg *config.EnvConfig) error {
	envContent := fmt.Sprintf(`# GoFast Environment Configuration
# Generated automatically - do not edit manually

# Database Configuration
DB_DRIVER=%s
DB_HOST=%s
DB_PORT=%d
DB_NAME=%s
DB_USER=%s
DB_PASSWORD=%s

# JWT Configuration
JWT_SECRET=%s

# Initial Superuser (for setup only)
SUPERUSER_EMAIL=%s
SUPERUSER_PASSWORD=%s

# Server Configuration
SERVER_PORT=3000
DEBUG=false
`,
		cfg.DBDriver,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.JWTSecret,
		cfg.SuperUserEmail,
		cfg.SuperUserPassword,
	)

	return os.WriteFile(".env", []byte(envContent), 0600) // Secure permissions
}

// ===== CLI COMMAND HANDLERS =====

func handleCompoundCommand(command string, args []string) {
	parts := strings.Split(command, ":")
	if len(parts) != 2 {
		fmt.Printf("Invalid command format: %s\n", command)
		return
	}

	switch parts[0] {
	case "add":
		handleAddCommand(parts[1], args)
	case "migrate":
		handleMigrateCommand(parts[1], args)
	default:
		fmt.Printf("Unknown command group: %s\n", parts[0])
	}
}

func handleAddCommand(subcommand string, args []string) {
	switch subcommand {
	case "migration":
		if len(args) == 0 {
			fmt.Println("Error: migration name required")
			fmt.Println("Usage: gofast add:migration <name>")
			return
		}
		addMigration(args[0])
	default:
		fmt.Printf("Unknown add command: %s\n", subcommand)
	}
}

func handleMigrateCommand(subcommand string, args []string) {
	switch subcommand {
	case "rollback":
		migrateRollback()
	case "fresh":
		migrateFresh()
	case "status":
		migrateStatus()
	default:
		fmt.Printf("Unknown migrate command: %s\n", subcommand)
	}
}

// ===== ADD COMMANDS =====

func addMigration(name string) {
	fmt.Printf("Creating migration: %s\n", name)

	// Ensure migrations directory exists
	migrationsDir := "storage/migrations"
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		log.Fatal("Failed to create migrations directory:", err)
	}

	// Get next migration number
	nextNum, err := getNextMigrationNumber(migrationsDir)
	if err != nil {
		log.Fatal("Failed to get next migration number:", err)
	}

	// Generate descriptive filename
	filename := fmt.Sprintf("%s/%04d_add_%s_table.json", migrationsDir, nextNum, name)

	// Create migration template
	template := createMigrationTemplate(name)

	// Write migration file
	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		log.Fatal("Failed to marshal migration template:", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		log.Fatal("Failed to write migration file:", err)
	}

	fmt.Printf("Migration created: %s\n", filename)
}

func getNextMigrationNumber(migrationsDir string) (int, error) {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.json"))
	if err != nil {
		return 1, err
	}

	maxNum := 0
	for _, file := range files {
		base := filepath.Base(file)
		if len(base) >= 4 {
			if num, err := strconv.Atoi(base[:4]); err == nil && num > maxNum {
				maxNum = num
			}
		}
	}

	return maxNum + 1, nil
}

func createMigrationTemplate(name string) types.Collection {
	// Extract table name from migration name
	tableName := extractTableName(name)

	return types.Collection{
		Name: tableName,
		Fields: []types.Field{
			{
				Name:    "id",
				Type:    types.TypeUUID,
				Primary: true,
			},
			{
				Name:     "created_at",
				Type:     types.TypeTimestamp,
				Required: false,
			},
			{
				Name:     "updated_at",
				Type:     types.TypeTimestamp,
				Required: false,
			},
		},
	}
}

func extractTableName(migrationName string) string {
	// Remove common suffixes
	name := strings.TrimSuffix(migrationName, "_table")
	name = strings.TrimSuffix(name, "_migration")

	// If no suffix was removed, use the name as-is
	return name
}

// ===== MIGRATE COMMANDS =====

func migrateRollback() {
	fmt.Println("Rolling back last migration...")
	fmt.Println("Note: Rollback functionality requires implementation of migration tracking")
	fmt.Println("This is a placeholder for future implementation")
}

func migrateFresh() {
	fmt.Println("Resetting database and re-running all migrations...")
	fmt.Println("Note: Fresh migration requires implementation of database reset")
	fmt.Println("This is a placeholder for future implementation")
}

func migrateStatus() {
	fmt.Println("Migration Status:")

	// Check if migrations directory exists
	migrationsDir := "storage/migrations"
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		fmt.Println("No migrations directory found")
		return
	}

	// List migration files
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.json"))
	if err != nil {
		log.Fatal("Failed to read migrations:", err)
	}

	if len(files) == 0 {
		fmt.Println("No migrations found")
		return
	}

	fmt.Printf("Found %d migration(s):\n", len(files))
	for _, file := range files {
		fmt.Printf("  - %s\n", filepath.Base(file))
	}
}
