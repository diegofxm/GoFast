package api

import (
	"github.com/diegofxm/gofast/internal/config"
	"github.com/gofiber/fiber/v2"
)

// setupDocsRoutes configures documentation routes
func (s *Server) setupDocsRoutes() {
	s.app.Get("/docs/doc.json", func(c *fiber.Ctx) error {
		return c.JSON(s.generateSwaggerDoc())
	})
}

// generateSwaggerDoc generates OpenAPI documentation from collections
func (s *Server) generateSwaggerDoc() fiber.Map {
	paths := make(fiber.Map)

	// Add auth endpoints
	paths["/auth/login"] = fiber.Map{
		"post": fiber.Map{
			"summary": "User login",
			"tags":    []string{"Authentication"},
			"requestBody": fiber.Map{
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"type": "object",
							"properties": fiber.Map{
								"email":    fiber.Map{"type": "string", "format": "email"},
								"password": fiber.Map{"type": "string"},
							},
							"required": []string{"email", "password"},
						},
					},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "Login successful",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"type": "object",
								"properties": fiber.Map{
									"token": fiber.Map{"type": "string"},
									"user": fiber.Map{
										"type": "object",
										"properties": fiber.Map{
											"id":    fiber.Map{"type": "string"},
											"email": fiber.Map{"type": "string"},
											"role":  fiber.Map{"type": "string"},
										},
									},
								},
							},
						},
					},
				},
				"401": fiber.Map{
					"description": "Invalid credentials",
				},
			},
		},
	}


	// Generate endpoints for each collection
	for _, collection := range s.config.Collections {
		collectionName := collection.Name

		// List endpoint
		paths["/api/v1/"+collectionName] = fiber.Map{
			"get": fiber.Map{
				"summary":  "List " + collectionName,
				"tags":     []string{collectionName},
				"security": []fiber.Map{{"bearerAuth": []string{}}},
				"responses": fiber.Map{
					"200": fiber.Map{
						"description": "List of " + collectionName,
						"content": fiber.Map{
							"application/json": fiber.Map{
								"schema": fiber.Map{
									"type": "object",
									"properties": fiber.Map{
										"data":  fiber.Map{"type": "array", "items": s.generateSchemaFromCollection(collection)},
										"count": fiber.Map{"type": "integer"},
									},
								},
							},
						},
					},
				},
			},
			"post": fiber.Map{
				"summary":  "Create " + collectionName,
				"tags":     []string{collectionName},
				"security": []fiber.Map{{"bearerAuth": []string{}}},
				"requestBody": fiber.Map{
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": s.generateSchemaFromCollection(collection),
						},
					},
				},
				"responses": fiber.Map{
					"201": fiber.Map{
						"description": collectionName + " created",
					},
				},
			},
		}

		// Single item endpoints
		paths["/api/v1/"+collectionName+"/{id}"] = fiber.Map{
			"get": fiber.Map{
				"summary":  "Get " + collectionName + " by ID",
				"tags":     []string{collectionName},
				"security": []fiber.Map{{"bearerAuth": []string{}}},
				"parameters": []fiber.Map{
					{
						"name":     "id",
						"in":       "path",
						"required": true,
						"schema":   fiber.Map{"type": "string"},
					},
				},
				"responses": fiber.Map{
					"200": fiber.Map{
						"description": collectionName + " details",
					},
				},
			},
			"put": fiber.Map{
				"summary":  "Update " + collectionName,
				"tags":     []string{collectionName},
				"security": []fiber.Map{{"bearerAuth": []string{}}},
				"parameters": []fiber.Map{
					{
						"name":     "id",
						"in":       "path",
						"required": true,
						"schema":   fiber.Map{"type": "string"},
					},
				},
				"requestBody": fiber.Map{
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": s.generateSchemaFromCollection(collection),
						},
					},
				},
				"responses": fiber.Map{
					"200": fiber.Map{
						"description": collectionName + " updated",
					},
				},
			},
			"delete": fiber.Map{
				"summary":  "Delete " + collectionName,
				"tags":     []string{collectionName},
				"security": []fiber.Map{{"bearerAuth": []string{}}},
				"parameters": []fiber.Map{
					{
						"name":     "id",
						"in":       "path",
						"required": true,
						"schema":   fiber.Map{"type": "string"},
					},
				},
				"responses": fiber.Map{
					"200": fiber.Map{
						"description": collectionName + " deleted",
					},
				},
			},
		}
	}

	swaggerDoc := fiber.Map{
		"openapi": "3.0.0",
		"info": fiber.Map{
			"title":       "GoFast API",
			"description": "Dynamic and powerful Go backend framework, built with a database-agnostic core.",
			"version":     "0.1.0",
			"contact": fiber.Map{
				"name": "GoFast",
				"url":  "https://github.com/diegofxm/gofast",
			},
		},
		"servers": []fiber.Map{
			{"url": "http://localhost:3000", "description": "Development server"},
		},
		"components": fiber.Map{
			"securitySchemes": fiber.Map{
				"bearerAuth": fiber.Map{
					"type":   "http",
					"scheme": "bearer",
				},
			},
		},
		"paths": paths,
	}

	return swaggerDoc
}

// generateSchemaFromCollection creates OpenAPI schema from collection config
func (s *Server) generateSchemaFromCollection(collection config.Collection) fiber.Map {
	properties := make(fiber.Map)
	required := make([]string, 0)

	for _, field := range collection.Fields {
		// Skip auto-generated fields in request schemas
		if field.Primary && field.Type == "uuid" {
			continue
		}
		if field.Name == "created_at" || field.Name == "updated_at" {
			continue
		}

		fieldType := "string"
		format := ""

		switch field.Type {
		case "int", "bigint":
			fieldType = "integer"
		case "float", "decimal":
			fieldType = "number"
		case "bool", "boolean":
			fieldType = "boolean"
		case "timestamp", "date":
			fieldType = "string"
			format = "date-time"
		case "string":
			if field.Name == "email" {
				format = "email"
			} else if field.Name == "password" {
				format = "password"
			}
		}

		fieldSchema := fiber.Map{
			"type": fieldType,
		}

		if format != "" {
			fieldSchema["format"] = format
		}

		// Add examples for common fields
		switch field.Name {
		case "email":
			fieldSchema["example"] = "user@example.com"
		case "password":
			fieldSchema["example"] = "password123"
		case "name":
			fieldSchema["example"] = "John Doe"
		case "avatar":
			fieldSchema["example"] = "https://example.com/avatar.jpg"
		case "verified":
			fieldSchema["example"] = false
		}

		properties[field.Name] = fieldSchema

		if field.Required {
			required = append(required, field.Name)
		}
	}

	schema := fiber.Map{
		"type":       "object",
		"properties": properties,
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}
