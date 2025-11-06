package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/diegofxm/gofast/internal/auth"
)

// RequireAuth creates a middleware that requires valid JWT authentication
func RequireAuth(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		token = strings.TrimPrefix(token, "Bearer ")
		_, err := auth.ValidateJWT(token, jwtSecret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
		}

		return c.Next()
	}
}

// GetTokenFromHeader extracts and validates JWT token from Authorization header
func GetTokenFromHeader(c *fiber.Ctx, jwtSecret string) (map[string]interface{}, error) {
	token := c.Get("Authorization")
	if token == "" {
		return nil, fiber.NewError(401, "Missing authorization header")
	}

	token = strings.TrimPrefix(token, "Bearer ")
	claims, err := auth.ValidateJWT(token, jwtSecret)
	if err != nil {
		return nil, fiber.NewError(401, "Invalid token")
	}

	// Convert *jwt.MapClaims to map[string]interface{}
	if claims != nil {
		return map[string]interface{}(*claims), nil
	}
	
	return nil, fiber.NewError(401, "Invalid claims")
}
