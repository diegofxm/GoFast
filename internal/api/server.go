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
	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/models"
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

	// Register endpoint
	authGroup.Post("/register", func(c *fiber.Ctx) error {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			Name     string `json:"name"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Validate required fields
		if req.Email == "" || req.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Email and password are required"})
		}

		// Register user
		user, err := auth.RegisterUser(req.Email, req.Password, req.Name)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		// Generate JWT
		token, err := auth.GenerateUserJWT(user, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
		}

		return c.Status(201).JSON(fiber.Map{
			"token": token,
			"user": fiber.Map{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
				"role":  user.Role,
			},
		})
	})

	// Login endpoint (unified for users and superusers)
	authGroup.Post("/login", func(c *fiber.Ctx) error {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Authenticate user (checks both users and superusers)
		userObj, userType, err := auth.AuthenticateUser(req.Email, req.Password)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
		}

		var token string
		var userResponse fiber.Map

		// Generate appropriate JWT based on user type
		if userType == "user" {
			user := userObj.(*models.User)
			token, err = auth.GenerateUserJWT(user, s.config.Auth.JWTSecret)
			userResponse = fiber.Map{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
				"role":  user.Role,
				"type":  "user",
			}
		} else {
			superuser := userObj.(*models.SuperUser)
			token, err = auth.GenerateSuperUserJWT(superuser, s.config.Auth.JWTSecret)
			userResponse = fiber.Map{
				"id":    superuser.ID,
				"email": superuser.Email,
				"role":  superuser.Role,
				"type":  "superuser",
			}
		}

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
		}

		return c.JSON(fiber.Map{
			"token": token,
			"user":  userResponse,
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

	// Forgot password endpoint
	authGroup.Post("/forgot-password", func(c *fiber.Ctx) error {
		var req struct {
			Email string `json:"email"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		if req.Email == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Email is required"})
		}

		// Request password reset
		_, err := auth.RequestPasswordReset(req.Email)
		if err != nil {
			// Don't reveal if user exists or not for security
			return c.JSON(fiber.Map{
				"message": "If the email exists, a reset link has been sent",
			})
		}

		return c.JSON(fiber.Map{
			"message": "If the email exists, a reset link has been sent",
		})
	})

	// Reset password endpoint
	authGroup.Post("/reset-password", func(c *fiber.Ctx) error {
		var req struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		if req.Token == "" || req.Password == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Token and password are required"})
		}

		// Reset password
		user, err := auth.ResetPassword(req.Token, req.Password)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{
			"message": "Password reset successfully",
			"user": fiber.Map{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			},
		})
	})

	// Profile endpoint - Get current user profile
	authGroup.Get("/profile", func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		token = strings.TrimPrefix(token, "Bearer ")
		claims, err := auth.ValidateJWT(token, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		userID := (*claims)["user_id"].(string)
		userType := (*claims)["user_type"].(string)

		if userType == "user" {
			var user models.User
			db := database.GetDB()
			if err := db.First(&user, "id = ?", userID).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}

			return c.JSON(fiber.Map{
				"id":             user.ID,
				"email":          user.Email,
				"name":           user.Name,
				"avatar":         user.Avatar,
				"verified":       user.Verified,
				"email_verified": user.EmailVerified,
				"role":           user.Role,
				"created_at":     user.CreatedAt,
				"updated_at":     user.UpdatedAt,
			})
		} else {
			var superuser models.SuperUser
			db := database.GetDB()
			if err := db.First(&superuser, "id = ?", userID).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "Superuser not found"})
			}

			return c.JSON(fiber.Map{
				"id":         superuser.ID,
				"email":      superuser.Email,
				"role":       superuser.Role,
				"created_at": superuser.CreatedAt,
				"updated_at": superuser.UpdatedAt,
				"type":       "superuser",
			})
		}
	})

	// Update profile endpoint
	authGroup.Put("/profile", func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		token = strings.TrimPrefix(token, "Bearer ")
		claims, err := auth.ValidateJWT(token, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		userID := (*claims)["user_id"].(string)
		userType := (*claims)["user_type"].(string)

		var req struct {
			Name   string `json:"name"`
			Avatar string `json:"avatar"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		db := database.GetDB()

		if userType == "user" {
			var user models.User
			if err := db.First(&user, "id = ?", userID).Error; err != nil {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}

			// Update fields
			if req.Name != "" {
				user.Name = req.Name
			}
			if req.Avatar != "" {
				user.Avatar = req.Avatar
			}

			if err := db.Save(&user).Error; err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Failed to update profile"})
			}

			return c.JSON(fiber.Map{
				"message": "Profile updated successfully",
				"user": fiber.Map{
					"id":     user.ID,
					"email":  user.Email,
					"name":   user.Name,
					"avatar": user.Avatar,
					"role":   user.Role,
				},
			})
		}

		return c.Status(400).JSON(fiber.Map{"error": "Profile update not supported for superusers"})
	})

	// List users endpoint (admin only)
	authGroup.Get("/users", func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		token = strings.TrimPrefix(token, "Bearer ")
		claims, err := auth.ValidateJWT(token, s.config.Auth.JWTSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		role := (*claims)["role"].(string)
		userType := (*claims)["user_type"].(string)

		// Only admins and superusers can list users
		if role != "admin" && userType != "superuser" {
			return c.Status(403).JSON(fiber.Map{"error": "Access denied. Admin role required"})
		}

		db := database.GetDB()
		var users []models.User

		if err := db.Find(&users).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch users"})
		}

		// Format response without sensitive data
		var usersResponse []fiber.Map
		for _, user := range users {
			usersResponse = append(usersResponse, fiber.Map{
				"id":             user.ID,
				"email":          user.Email,
				"name":           user.Name,
				"avatar":         user.Avatar,
				"verified":       user.Verified,
				"email_verified": user.EmailVerified,
				"role":           user.Role,
				"created_at":     user.CreatedAt,
				"updated_at":     user.UpdatedAt,
			})
		}

		return c.JSON(fiber.Map{
			"users": usersResponse,
			"total": len(usersResponse),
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

	// Create routes for each collection (exclude system tables except users)
	for _, collection := range s.config.Collections {
		// Skip system tables (those starting with _) but allow users
		if !strings.HasPrefix(collection.Name, "_") || collection.Name == "users" {
			s.setupCollectionRoutes(api, collection)
		}
	}

	// Collections info endpoint
	api.Get("/", func(c *fiber.Ctx) error {
		collectionsInfo := make([]fiber.Map, 0)
		for _, collection := range s.config.Collections {
			// Skip system tables (those starting with _) but allow users
			if !strings.HasPrefix(collection.Name, "_") || collection.Name == "users" {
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
