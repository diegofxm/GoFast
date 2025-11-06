package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/models"
)

// Role represents a user role
type Role string

const (
	RoleSuperUser Role = "superuser"
	RoleAdmin     Role = "admin"
	RoleEditor    Role = "editor"
	RoleViewer    Role = "viewer"
	RoleGuest     Role = "guest"
)

// RoleHierarchy defines role hierarchy (higher roles inherit lower role permissions)
var RoleHierarchy = map[Role]int{
	RoleSuperUser: 100,
	RoleAdmin:     80,
	RoleEditor:    60,
	RoleViewer:    40,
	RoleGuest:     20,
}

// RequireRole creates a middleware that requires a specific role or higher
func RequireRole(requiredRole Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user from token
		user, err := getUserFromToken(c)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Authentication required"})
		}

		// Check if user has required role
		if !hasRole(user.Role, requiredRole) {
			return c.Status(403).JSON(fiber.Map{
				"error": "Insufficient permissions",
				"required_role": requiredRole,
				"user_role": user.Role,
			})
		}

		// Store user in context for later use
		c.Locals("user", user)
		return c.Next()
	}
}

// RequireAnyRole creates a middleware that requires any of the specified roles
func RequireAnyRole(roles ...Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user from token
		user, err := getUserFromToken(c)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Authentication required"})
		}

		// Check if user has any of the required roles
		hasAnyRole := false
		for _, role := range roles {
			if hasRole(user.Role, role) {
				hasAnyRole = true
				break
			}
		}

		if !hasAnyRole {
			return c.Status(403).JSON(fiber.Map{
				"error": "Insufficient permissions",
				"required_roles": roles,
				"user_role": user.Role,
			})
		}

		// Store user in context for later use
		c.Locals("user", user)
		return c.Next()
	}
}

// RequireOwnershipOrRole creates a middleware that requires ownership of a resource or a specific role
func RequireOwnershipOrRole(role Role, ownerField string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user from token
		user, err := getUserFromToken(c)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Authentication required"})
		}

		// If user has the required role, allow access
		if hasRole(user.Role, role) {
			c.Locals("user", user)
			return c.Next()
		}

		// Check ownership
		resourceID := c.Params("id")
		if resourceID == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Resource ID required"})
		}

		// Get collection name from route
		collection := getCollectionFromRoute(c.Route().Path)
		if collection == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid route"})
		}

		// Check if user owns the resource
		if !isOwner(user.ID, collection, resourceID, ownerField) {
			return c.Status(403).JSON(fiber.Map{
				"error": "Access denied - not owner and insufficient role",
				"required_role": role,
				"user_role": user.Role,
			})
		}

		// Store user in context for later use
		c.Locals("user", user)
		return c.Next()
	}
}

// RequireSuperUser creates a middleware that requires superuser role
func RequireSuperUser() fiber.Handler {
	return RequireRole(RoleSuperUser)
}

// RequireAdmin creates a middleware that requires admin role or higher
func RequireAdmin() fiber.Handler {
	return RequireRole(RoleAdmin)
}

// RequireEditor creates a middleware that requires editor role or higher
func RequireEditor() fiber.Handler {
	return RequireRole(RoleEditor)
}

// RequireViewer creates a middleware that requires viewer role or higher (authenticated users)
func RequireViewer() fiber.Handler {
	return RequireRole(RoleViewer)
}

// GetUserFromContext retrieves the user from fiber context
func GetUserFromContext(c *fiber.Ctx) (*models.User, error) {
	user, ok := c.Locals("user").(*models.User)
	if !ok {
		return nil, fiber.NewError(401, "User not found in context")
	}
	return user, nil
}

// HasPermission checks if a user has permission for a specific action on a collection
func HasPermission(user *models.User, collection string, action string) bool {
	// Superuser has all permissions
	if user.Role == string(RoleSuperUser) {
		return true
	}

	// Define role-based permissions
	permissions := map[Role]map[string][]string{
		RoleAdmin: {
			"*": {"create", "read", "update", "delete", "list"},
		},
		RoleEditor: {
			"*": {"create", "read", "update", "list"},
			"users": {"read", "list"}, // Can't modify users
		},
		RoleViewer: {
			"*": {"read", "list"},
		},
		RoleGuest: {
			"public": {"read", "list"},
		},
	}

	userRole := Role(user.Role)
	rolePerms, exists := permissions[userRole]
	if !exists {
		return false
	}

	// Check collection-specific permissions
	if collectionPerms, exists := rolePerms[collection]; exists {
		return contains(collectionPerms, action)
	}

	// Check wildcard permissions
	if wildcardPerms, exists := rolePerms["*"]; exists {
		return contains(wildcardPerms, action)
	}

	return false
}

// CreatePermissionMiddleware creates a middleware for specific collection and action
func CreatePermissionMiddleware(collection string, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user from context (should be set by auth middleware)
		user, err := GetUserFromContext(c)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Authentication required"})
		}

		// Check permission
		if !HasPermission(user, collection, action) {
			return c.Status(403).JSON(fiber.Map{
				"error": "Insufficient permissions",
				"collection": collection,
				"action": action,
				"user_role": user.Role,
			})
		}

		return c.Next()
	}
}

// Helper functions

func getUserFromToken(c *fiber.Ctx) (*models.User, error) {
	// Get token from header
	token := c.Get("Authorization")
	if token == "" {
		return nil, fiber.NewError(401, "Missing authorization header")
	}

	token = strings.TrimPrefix(token, "Bearer ")
	
	// Validate token and get claims (reuse from auth middleware)
	claims, err := GetTokenFromHeader(c, getJWTSecret())
	if err != nil {
		return nil, err
	}

	// Get user ID from claims
	userID, ok := claims["user_id"].(string)
	if !ok {
		return nil, fiber.NewError(401, "Invalid token claims")
	}

	// Get user from database
	db := database.GetDB()
	var user models.User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		return nil, fiber.NewError(401, "User not found")
	}

	return &user, nil
}

func hasRole(userRole string, requiredRole Role) bool {
	userRoleLevel, exists := RoleHierarchy[Role(userRole)]
	if !exists {
		return false
	}

	requiredRoleLevel, exists := RoleHierarchy[requiredRole]
	if !exists {
		return false
	}

	return userRoleLevel >= requiredRoleLevel
}

func isOwner(userID, collection, resourceID, ownerField string) bool {
	db := database.GetDB()
	
	var count int64
	query := db.Table(collection).Where("id = ? AND "+ownerField+" = ?", resourceID, userID)
	
	if err := query.Count(&count).Error; err != nil {
		return false
	}
	
	return count > 0
}

func getCollectionFromRoute(routePath string) string {
	// Extract collection name from route path
	// Example: /api/v1/posts/:id -> posts
	parts := strings.Split(routePath, "/")
	for i, part := range parts {
		if part == "v1" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func getJWTSecret() string {
	// This should get the JWT secret from config
	// For now, we'll use a placeholder
	// In a real implementation, this would come from environment or config
	return "your-jwt-secret-key"
}

// RoleMiddleware creates a comprehensive role-based access control middleware
func RoleMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip authentication for public routes
		if isPublicRoute(c.Route().Path) {
			return c.Next()
		}

		// Get user from token
		user, err := getUserFromToken(c)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Authentication required"})
		}

		// Store user in context
		c.Locals("user", user)

		// Extract collection and action from route
		collection, action := extractCollectionAndAction(c)
		
		// Check permissions
		if !HasPermission(user, collection, action) {
			return c.Status(403).JSON(fiber.Map{
				"error": "Insufficient permissions",
				"collection": collection,
				"action": action,
				"user_role": user.Role,
			})
		}

		return c.Next()
	}
}

func isPublicRoute(path string) bool {
	publicRoutes := []string{
		"/auth/login",
		"/auth/register",
		"/health",
		"/docs",
	}

	for _, route := range publicRoutes {
		if strings.HasPrefix(path, route) {
			return true
		}
	}

	return false
}

func extractCollectionAndAction(c *fiber.Ctx) (string, string) {
	method := c.Method()
	path := c.Route().Path

	// Extract collection from path
	collection := getCollectionFromRoute(path)

	// Map HTTP methods to actions
	actionMap := map[string]string{
		"GET":    "read",
		"POST":   "create",
		"PUT":    "update",
		"PATCH":  "update",
		"DELETE": "delete",
	}

	action := actionMap[method]
	
	// Special case for list operations (GET without ID)
	if method == "GET" && !strings.Contains(path, ":id") {
		action = "list"
	}

	return collection, action
}

// GetAllRoles returns all available roles
func GetAllRoles() []Role {
	return []Role{RoleSuperUser, RoleAdmin, RoleEditor, RoleViewer, RoleGuest}
}

// IsValidRole checks if a role string is valid
func IsValidRole(role string) bool {
	for _, validRole := range GetAllRoles() {
		if string(validRole) == role {
			return true
		}
	}
	return false
}

// GetRoleLevel returns the hierarchy level of a role
func GetRoleLevel(role Role) int {
	if level, exists := RoleHierarchy[role]; exists {
		return level
	}
	return 0
}
