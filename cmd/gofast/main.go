package main

import (
	"fmt"
	"log"
	"os"

	"github.com/diegofxm/gofast/internal/api"
	"github.com/diegofxm/gofast/internal/auth"
	"github.com/diegofxm/gofast/internal/cli"
	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
)

func main() {
	// Check if CLI commands are provided
	if len(os.Args) > 1 {
		// Run CLI commands
		cli.RunCLI()
		return
	}

	// No CLI commands, start the server
	startServer()
}

func startServer() {
	fmt.Println("Starting GoFast Server...")

	// Load complete configuration
	cfg, err := config.LoadCompleteConfig()
	if err != nil {
		log.Fatalf("Configuration error: %s", err.Error())
	}

	port := cfg.ServerPort
	fmt.Printf("Starting server on port %s\n", port)

	// Connect to database
	fmt.Println("Connecting to database...")
	if err := database.Connect(cfg.Database); err != nil {
		log.Fatalf("Database connection failed: %s", err.Error())
	}
	fmt.Println("Database connected successfully")

	// Ensure superuser exists
	fmt.Println("Setting up superuser...")
	if err := auth.EnsureSuperUser(cfg.Auth); err != nil {
		log.Fatalf("Failed to setup superuser: %s", err.Error())
	}
	fmt.Println("Superuser ready")

	// Start API server
	fmt.Println("Starting API server...")
	server := api.NewServer(cfg)
	if err := server.Start(":" + port); err != nil {
		log.Fatalf("Server failed to start: %s", err.Error())
	}
}
