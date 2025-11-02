package api

import (
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/swagger"

	"github.com/diegofxm/gofast/internal/auth"
	"github.com/diegofxm/gofast/internal/collections"
	"github.com/diegofxm/gofast/internal/config"
)

// Server represents the API server
type Server struct {
	app    *fiber.App
	config *config.Config
}

// NewServer creates a new API server
func NewServer(cfg *config.Config) *Server {
	app := fiber.New(fiber.Config{
		AppName: "GoFast Dynamic API",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Global middleware
	app.Use(logger.New())
	app.Use(cors.New())

	server := &Server{
		app:    app,
		config: cfg,
	}

	server.setupRoutes()
	return server
}

// Start starts the server
func (s *Server) Start(addr string) error {
	fmt.Printf("Server running at http://localhost%s\n", addr)
	fmt.Printf("API docs at http://localhost%s/docs/\n", addr)
	fmt.Printf("Login at http://localhost%s/auth/login\n", addr)
	return s.app.Listen(addr)
}

// setupRoutes configures all routes
func (s *Server) setupRoutes() {
	// Health check
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":      "ok",
			"service":     "GoFast",
			"collections": len(s.config.Collections),
		})
	})

	// Root info
	s.app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message":     "GoFast API",
			"collections": len(s.config.Collections),
			"endpoints": fiber.Map{
				"health":     "/health",
				"login":      "/auth/login",
				"api":        "/api/v1/",
				"docs":       "/docs/",
			},
		})
	})

	// API documentation
	s.setupDocsRoutes()
	s.app.Get("/docs/*", swagger.HandlerDefault)

	// Auth routes
	s.setupAuthRoutes()

	// API routes
	s.setupAPIRoutes()
}

// setupAuthRoutes configures authentication routes
func (s *Server) setupAuthRoutes() {
	authGroup := s.app.Group("/auth")

	// Login endpoint
	authGroup.Post("/login", func(c *fiber.Ctx) error {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Validate credentials
		user, err := auth.ValidateCredentials(req.Email, req.Password)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
		}

		// Generate JWT
		token, err := auth.GenerateJWT(user, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
		}

		return c.JSON(fiber.Map{
			"token": token,
			"user": fiber.Map{
				"id":    user.ID,
				"email": user.Email,
				"role":  user.Role,
			},
		})
	})

	// Logout endpoint
	authGroup.Post("/logout", func(c *fiber.Ctx) error {
		// In a stateless JWT system, logout is handled client-side
		// But we can provide a standard response
		return c.JSON(fiber.Map{
			"message": "Logged out successfully",
			"status":  "success",
		})
	})

	// Token validation endpoint
	authGroup.Post("/validate", func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing token"})
		}

		// Remove "Bearer " prefix
		token = strings.TrimPrefix(token, "Bearer ")

		claims, err := auth.ValidateJWT(token, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		return c.JSON(fiber.Map{"valid": true, "claims": claims})
	})
}

// setupAPIRoutes configures dynamic API routes for collections
func (s *Server) setupAPIRoutes() {
	api := s.app.Group("/api/v1")

	// Auth middleware for API routes
	api.Use(func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		token = strings.TrimPrefix(token, "Bearer ")
		_, err := auth.ValidateJWT(token, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		return c.Next()
	})

	// Create routes for each collection
	for _, collection := range s.config.Collections {
		s.setupCollectionRoutes(api, collection)
	}

	// Collections info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		collectionsInfo := make([]fiber.Map, 0)
		for _, collection := range s.config.Collections {
			collectionsInfo = append(collectionsInfo, fiber.Map{
				"name":   collection.Name,
				"fields": len(collection.Fields),
				"endpoints": fiber.Map{
					"list":   fmt.Sprintf("/api/v1/%s", collection.Name),
					"create": fmt.Sprintf("/api/v1/%s", collection.Name),
					"get":    fmt.Sprintf("/api/v1/%s/:id", collection.Name),
					"update": fmt.Sprintf("/api/v1/%s/:id", collection.Name),
					"delete": fmt.Sprintf("/api/v1/%s/:id", collection.Name),
				},
			})
		}

		return c.JSON(fiber.Map{
			"collections": collectionsInfo,
		})
	})
}

// setupCollectionRoutes creates CRUD routes for a collection
func (s *Server) setupCollectionRoutes(router fiber.Router, collection config.Collection) {
	collectionName := strings.ToLower(collection.Name)
	collectionGroup := router.Group("/" + collectionName)

	// GET /api/v1/collection - List all records
	collectionGroup.Get("/", collections.CreateListHandler(collection))

	// POST /api/v1/collection - Create new record
	collectionGroup.Post("/", collections.CreateCreateHandler(collection))

	// GET /api/v1/collection/:id - Get single record
	collectionGroup.Get("/:id", collections.CreateGetHandler(collection))

	// PUT /api/v1/collection/:id - Update record
	collectionGroup.Put("/:id", collections.CreateUpdateHandler(collection))

	// DELETE /api/v1/collection/:id - Delete record
	collectionGroup.Delete("/:id", collections.CreateDeleteHandler(collection))

	log.Printf("API routes created for collection: %s", collectionName)
}
