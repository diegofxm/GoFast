package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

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

	// Smart migrate collections (creates system tables and collections)
	fmt.Println("Running smart migrations...")
	if err := database.SmartMigrate(cfg.Collections, cfg.Database); err != nil {
		log.Fatal("Smart migration failed:", err)
	}

	// Check if superuser exists, if not, create interactively
	if err := auth.EnsureSuperUser(cfg.Auth); err != nil {
		log.Fatal("Failed to setup superuser:", err)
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

	if err := database.SmartMigrate(cfg.Collections, cfg.Database); err != nil {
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

func loadOrCreateConfig(configFile string) (*config.Config, error) {
	// Try to load from new structure (data/config.json + data/migrations/)
	cfg, err := config.LoadCompleteConfig()
	if err == nil {
		fmt.Println("Configuration loaded from data directory")
		return cfg, nil
	}
	
	// Check if legacy collections.json exists
	if _, legacyErr := os.Stat(configFile); legacyErr == nil {
		fmt.Println("Found legacy configuration - migrating to new structure...")
		return migrateLegacyConfig(configFile)
	}
	
	// No configuration found, run interactive setup
	fmt.Println("No configuration found. Running interactive setup...")
	interactiveCfg, err := config.InteractiveSetup()
	if err != nil {
		return nil, fmt.Errorf("interactive setup failed: %w", err)
	}
	
	fmt.Println("Starting server with new configuration...")
	fmt.Println()
	
	return &interactiveCfg, nil
}

// migrateLegacyConfig migrates old collections.json to new structure
func migrateLegacyConfig(configFile string) (*config.Config, error) {
	// Load legacy config
	legacyCfg, err := config.LoadConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load legacy config: %w", err)
	}
	
	// Save system config
	systemConfig := config.SystemConfig{
		Database: legacyCfg.Database,
		Auth:     legacyCfg.Auth,
	}
	if err := config.SaveSystemConfig(systemConfig); err != nil {
		return nil, fmt.Errorf("failed to save system config: %w", err)
	}
	
	// Save collections as migrations (numbered)
	migrationsDir := "data/migrations"
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create migrations directory: %w", err)
	}
	
	for i, collection := range legacyCfg.Collections {
		filename := fmt.Sprintf("data/migrations/%04d_%s_table.json", i+1, collection.Name)
		data, err := json.MarshalIndent(collection, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("failed to marshal collection %s: %w", collection.Name, err)
		}
		
		if err := os.WriteFile(filename, data, 0644); err != nil {
			return nil, fmt.Errorf("failed to save migration %s: %w", collection.Name, err)
		}
	}
	
	fmt.Printf("Configuration migrated to data structure\n")
	fmt.Printf("Legacy file %s can be safely deleted\n", configFile)
	
	return legacyCfg, nil
}
