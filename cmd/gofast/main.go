package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/diegofxm/gofast/internal/api"
	"github.com/diegofxm/gofast/internal/auth"
	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
)

func main() {
	var (
		configFile = flag.String("config", "collections.json", "Configuration file path")
		port       = flag.String("port", "3000", "Server port")
	)

	// Parse flags first
	flag.Parse()

	// Get command from arguments (PocketBase style)
	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		return
	}

	command := args[0]
	switch command {
	case "serve":
		serve(*configFile, *port)
	case "migrate":
		migrate(*configFile)
	case "validate":
		validate(*configFile)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}

}

func printBanner() {
	fmt.Println("GoFast v0.1.0")
	fmt.Println()
}

func printUsage() {
	fmt.Println("GoFast v0.1.0")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gofast serve [flags]    Start the API server")
	fmt.Println("  gofast migrate [flags]  Run database migrations")
	fmt.Println("  gofast validate [flags] Validate configuration")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -config string    Configuration file path (default \"collections.json\")")
	fmt.Println("  -port string      Server port (default \"3000\")")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gofast serve")
	fmt.Println("  gofast serve -port 8080")
	fmt.Println("  gofast migrate -config myconfig.json")
}

func serve(configFile, port string) {
	fmt.Printf("Starting GoFast server on port %s...\n", port)

	// Load configuration
	cfg, err := loadOrCreateConfig(configFile)
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	// Connect to database
	fmt.Println("Connecting to database...")
	if err := database.Connect(cfg.Database); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	// Create superuser table
	if err := auth.CreateSuperUserTable(); err != nil {
		log.Fatal("Failed to create superuser table:", err)
	}

	// Check if superuser exists, if not, create interactively
	if err := setupSuperUserIfNeeded(cfg); err != nil {
		log.Fatal("Failed to setup superuser:", err)
	}

	// Smart migrate collections (preserves data)
	fmt.Println("Running smart migrations...")
	if err := database.SmartMigrate(cfg.Collections); err != nil {
		log.Fatal("Smart migration failed:", err)
	}

	// Start API server
	fmt.Println("Starting server...")
	server := api.NewServer(cfg)
	if err := server.Start(":" + port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func migrate(configFile string) {
	fmt.Println("Running migrations...")

	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	if err := database.Connect(cfg.Database); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	if err := database.SmartMigrate(cfg.Collections); err != nil {
		log.Fatal("Smart migration failed:", err)
	}

	fmt.Println("Migrations completed!")
}

func validate(configFile string) {
	fmt.Println("Validating configuration...")

	_, err := config.LoadConfig(configFile)
	if err != nil {
		log.Fatal("Configuration validation failed:", err)
	}

	fmt.Println("Configuration is valid!")
}

func setupSuperUserIfNeeded(cfg *config.Config) error {
	db := database.GetDB()
	
	// Check if any superuser exists
	var count int64
	db.Raw("SELECT COUNT(*) FROM _superusers").Scan(&count)

	if count == 0 {
		fmt.Println()
		fmt.Println("No superuser found. Let's create one:")
		fmt.Println()

		// Get user input
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter superuser email (admin@gofast.dev): ")
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)
		if email == "" {
			email = "admin@gofast.dev"
		}

		fmt.Print("Enter superuser password (admin123): ")
		password, _ := reader.ReadString('\n')
		password = strings.TrimSpace(password)
		if password == "" {
			password = "admin123"
		}

		// Update config with new credentials
		cfg.Auth.SuperUser.Email = email
		cfg.Auth.SuperUser.Password = password

		// Create superuser
		if err := auth.EnsureSuperUser(cfg.Auth); err != nil {
			return err
		}

		fmt.Println()
		fmt.Printf("Superuser created: %s\n", email)
		fmt.Println()
	}

	return nil
}

func loadOrCreateConfig(configFile string) (*config.Config, error) {
	// Try to load existing config
	cfg, err := config.LoadConfig(configFile)
	if err != nil {
		// If file doesn't exist, create default config
		if os.IsNotExist(err) {
			fmt.Printf("Creating default configuration: %s\n", configFile)
			if err := config.CreateDefaultConfig(configFile); err != nil {
				return nil, err
			}
			fmt.Println("Default configuration created!")
			fmt.Printf("Edit %s and restart the server\n", configFile)
			
			// Load the newly created config
			return config.LoadConfig(configFile)
		}
		return nil, err
	}

	return cfg, nil
}
