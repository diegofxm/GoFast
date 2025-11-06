package docs

import (
	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/types"
	"github.com/gofiber/fiber/v2"
)

// SwaggerGenerator handles Swagger documentation generation
type SwaggerGenerator struct {
	config          *config.Config
	schemaGenerator *SchemaGenerator
}

// NewSwaggerGenerator creates a new Swagger documentation generator
func NewSwaggerGenerator(cfg *config.Config) *SwaggerGenerator {
	return &SwaggerGenerator{
		config:          cfg,
		schemaGenerator: NewSchemaGenerator(cfg),
	}
}

// GenerateSwaggerDoc generates complete Swagger documentation
func (sg *SwaggerGenerator) GenerateSwaggerDoc() fiber.Map {
	return fiber.Map{
		"openapi": "3.0.0",
		"info": fiber.Map{
			"title":       "GoFast Dynamic API",
			"description": "Professional Headless CMS & API Framework - Built for modern applications",
			"version":     "0.1.3",
			"contact": fiber.Map{
				"name":  "GoFast Team",
				"email": "support@gofast.dev",
			},
			"license": fiber.Map{
				"name": "MIT",
				"url":  "https://opensource.org/licenses/MIT",
			},
		},
		"servers": []fiber.Map{
			{
				"url":         "http://localhost:3000",
				"description": "Development server",
			},
		},
		"components": sg.generateComponents(),
		"paths":      sg.generatePaths(),
		"tags":       sg.generateTags(),
	}
}

// generateComponents generates Swagger components (schemas, security, etc.)
func (sg *SwaggerGenerator) generateComponents() fiber.Map {
	return fiber.Map{
		"securitySchemes": fiber.Map{
			"bearerAuth": fiber.Map{
				"type":         "http",
				"scheme":       "bearer",
				"bearerFormat": "JWT",
				"description":  "JWT token for authentication",
			},
		},
		"schemas": sg.generateSchemas(),
		"responses": fiber.Map{
			"UnauthorizedError": fiber.Map{
				"description": "Authentication information is missing or invalid",
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"type": "object",
							"properties": fiber.Map{
								"error": fiber.Map{
									"type":    "string",
									"example": "Invalid token",
								},
							},
						},
					},
				},
			},
			"NotFoundError": fiber.Map{
				"description": "Resource not found",
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"type": "object",
							"properties": fiber.Map{
								"error": fiber.Map{
									"type":    "string",
									"example": "Resource not found",
								},
							},
						},
					},
				},
			},
			"ValidationError": fiber.Map{
				"description": "Validation error",
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"type": "object",
							"properties": fiber.Map{
								"error": fiber.Map{
									"type":    "string",
									"example": "Validation failed",
								},
								"details": fiber.Map{
									"type": "array",
									"items": fiber.Map{
										"type": "object",
										"properties": fiber.Map{
											"field": fiber.Map{
												"type":    "string",
												"example": "email",
											},
											"message": fiber.Map{
												"type":    "string",
												"example": "Email is required",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// generateSchemas generates Swagger schemas for all collections
func (sg *SwaggerGenerator) generateSchemas() fiber.Map {
	schemas := fiber.Map{}

	// Generate schemas for each collection
	for _, collection := range sg.config.Collections {
		// Main entity schema
		schemas[collection.Name] = sg.generateCollectionSchema(collection)

		// Create request schema (without auto-generated fields)
		schemas[collection.Name+"Create"] = sg.generateCreateSchema(collection)

		// Update request schema (partial)
		schemas[collection.Name+"Update"] = sg.generateUpdateSchema(collection)

		// List response schema
		schemas[collection.Name+"List"] = fiber.Map{
			"type": "object",
			"properties": fiber.Map{
				"data": fiber.Map{
					"type": "array",
					"items": fiber.Map{
						"$ref": "#/components/schemas/" + collection.Name,
					},
				},
				"pagination": fiber.Map{
					"$ref": "#/components/schemas/Pagination",
				},
			},
		}
	}

	// Add common schemas
	schemas["Pagination"] = fiber.Map{
		"type": "object",
		"properties": fiber.Map{
			"page": fiber.Map{
				"type":    "integer",
				"example": 1,
			},
			"limit": fiber.Map{
				"type":    "integer",
				"example": 20,
			},
			"total": fiber.Map{
				"type":    "integer",
				"example": 100,
			},
			"pages": fiber.Map{
				"type":    "integer",
				"example": 5,
			},
		},
	}

	// Add authentication schemas
	schemas["LoginRequest"] = fiber.Map{
		"type":     "object",
		"required": []string{"email", "password"},
		"properties": fiber.Map{
			"email": fiber.Map{
				"type":    "string",
				"format":  "email",
				"example": "admin@gofast.local",
			},
			"password": fiber.Map{
				"type":    "string",
				"example": "admin123",
			},
		},
	}

	schemas["LoginResponse"] = fiber.Map{
		"type": "object",
		"properties": fiber.Map{
			"token": fiber.Map{
				"type":    "string",
				"example": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			},
			"user": fiber.Map{
				"$ref": "#/components/schemas/users",
			},
		},
	}

	return schemas
}

// generateCollectionSchema generates schema for a collection
func (sg *SwaggerGenerator) generateCollectionSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}
	required := []string{}

	for _, field := range collection.Fields {
		properties[field.Name] = sg.generateFieldSchema(field)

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

// generateCreateSchema generates schema for creating a resource (excludes auto-generated fields)
func (sg *SwaggerGenerator) generateCreateSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}
	required := []string{}

	for _, field := range collection.Fields {
		// Skip auto-generated fields
		if field.Name == "id" || field.Name == "created_at" || field.Name == "updated_at" {
			continue
		}

		properties[field.Name] = sg.generateFieldSchema(field)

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

// generateUpdateSchema generates schema for updating a resource (all fields optional)
func (sg *SwaggerGenerator) generateUpdateSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}

	for _, field := range collection.Fields {
		// Skip primary key and auto-generated fields
		if field.Primary || field.Name == "created_at" || field.Name == "updated_at" {
			continue
		}

		properties[field.Name] = sg.generateFieldSchema(field)
	}

	return fiber.Map{
		"type":       "object",
		"properties": properties,
	}
}

// generateFieldSchema generates schema for a single field
func (sg *SwaggerGenerator) generateFieldSchema(field types.Field) fiber.Map {
	schema := fiber.Map{}

	// Map field types to Swagger types
	switch field.Type {
	case "string", "text", "email", "url", "password", "slug":
		schema["type"] = "string"
		if field.Type == "email" {
			schema["format"] = "email"
		} else if field.Type == "url" {
			schema["format"] = "uri"
		}
	case "int", "bigint":
		schema["type"] = "integer"
	case "float", "decimal", "money":
		schema["type"] = "number"
	case "bool", "boolean":
		schema["type"] = "boolean"
	case "date":
		schema["type"] = "string"
		schema["format"] = "date"
	case "datetime", "timestamp":
		schema["type"] = "string"
		schema["format"] = "date-time"
	case "uuid":
		schema["type"] = "string"
		schema["format"] = "uuid"
	case "json":
		schema["type"] = "object"
	case "array":
		schema["type"] = "array"
		schema["items"] = fiber.Map{"type": "string"}
	default:
		schema["type"] = "string"
	}

	// Add description if available
	if field.Name != "" {
		schema["description"] = "Field: " + field.Name
	}

	return schema
}

// generatePaths generates Swagger paths for all collections
func (sg *SwaggerGenerator) generatePaths() fiber.Map {
	paths := fiber.Map{}

	// Authentication paths
	paths["/auth/login"] = sg.generateLoginPath()
	paths["/auth/profile"] = sg.generateProfilePath()

	// Collection paths
	for _, collection := range sg.config.Collections {
		basePath := "/api/v1/" + collection.Name

		// List and Create
		paths[basePath] = sg.generateCollectionListCreatePath(collection)

		// Get, Update, Delete by ID
		paths[basePath+"/{id}"] = sg.generateCollectionItemPath(collection)
	}

	// Library paths
	paths["/api/library/upload"] = sg.generateLibraryUploadPath()
	paths["/api/library/media"] = sg.generateLibraryListPath()
	paths["/api/library/media/{id}"] = sg.generateLibraryAssetPath()

	return paths
}

// generateTags generates Swagger tags
func (sg *SwaggerGenerator) generateTags() []fiber.Map {
	tags := []fiber.Map{
		{
			"name":        "Authentication",
			"description": "User authentication and profile management",
		},
		{
			"name":        "Library",
			"description": "File upload and asset management",
		},
	}

	// Add tags for each collection
	for _, collection := range sg.config.Collections {
		tags = append(tags, fiber.Map{
			"name":        collection.Name,
			"description": "Operations for " + collection.Name + " collection",
		})
	}

	return tags
}

// Helper methods for generating specific paths...
func (sg *SwaggerGenerator) generateLoginPath() fiber.Map {
	return fiber.Map{
		"post": fiber.Map{
			"tags":        []string{"Authentication"},
			"summary":     "User login",
			"description": "Authenticate user and return JWT token",
			"requestBody": fiber.Map{
				"required": true,
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"$ref": "#/components/schemas/LoginRequest",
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
								"$ref": "#/components/schemas/LoginResponse",
							},
						},
					},
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateProfilePath() fiber.Map {
	return fiber.Map{
		"get": fiber.Map{
			"tags":        []string{"Authentication"},
			"summary":     "Get user profile",
			"description": "Get current user profile information",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "Profile information",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"$ref": "#/components/schemas/users",
							},
						},
					},
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateCollectionListCreatePath(collection types.Collection) fiber.Map {
	return fiber.Map{
		"get": fiber.Map{
			"tags":        []string{collection.Name},
			"summary":     "List " + collection.Name,
			"description": "Get paginated list of " + collection.Name,
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "page",
					"in":          "query",
					"description": "Page number",
					"schema":      fiber.Map{"type": "integer", "default": 1},
				},
				{
					"name":        "limit",
					"in":          "query",
					"description": "Items per page",
					"schema":      fiber.Map{"type": "integer", "default": 20},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "List of " + collection.Name,
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"$ref": "#/components/schemas/" + collection.Name + "List",
							},
						},
					},
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
		"post": fiber.Map{
			"tags":        []string{collection.Name},
			"summary":     "Create " + collection.Name,
			"description": "Create a new " + collection.Name,
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"requestBody": fiber.Map{
				"required": true,
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"$ref": "#/components/schemas/" + collection.Name + "Create",
						},
					},
				},
			},
			"responses": fiber.Map{
				"201": fiber.Map{
					"description": "Created " + collection.Name,
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"$ref": "#/components/schemas/" + collection.Name,
							},
						},
					},
				},
				"400": fiber.Map{
					"$ref": "#/components/responses/ValidationError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateCollectionItemPath(collection types.Collection) fiber.Map {
	return fiber.Map{
		"get": fiber.Map{
			"tags":        []string{collection.Name},
			"summary":     "Get " + collection.Name + " by ID",
			"description": "Get a single " + collection.Name + " by ID",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "id",
					"in":          "path",
					"required":    true,
					"description": collection.Name + " ID",
					"schema":      fiber.Map{"type": "string"},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": collection.Name + " details",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"$ref": "#/components/schemas/" + collection.Name,
							},
						},
					},
				},
				"404": fiber.Map{
					"$ref": "#/components/responses/NotFoundError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
		"put": fiber.Map{
			"tags":        []string{collection.Name},
			"summary":     "Update " + collection.Name,
			"description": "Update an existing " + collection.Name,
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "id",
					"in":          "path",
					"required":    true,
					"description": collection.Name + " ID",
					"schema":      fiber.Map{"type": "string"},
				},
			},
			"requestBody": fiber.Map{
				"required": true,
				"content": fiber.Map{
					"application/json": fiber.Map{
						"schema": fiber.Map{
							"$ref": "#/components/schemas/" + collection.Name + "Update",
						},
					},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "Updated " + collection.Name,
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"$ref": "#/components/schemas/" + collection.Name,
							},
						},
					},
				},
				"400": fiber.Map{
					"$ref": "#/components/responses/ValidationError",
				},
				"404": fiber.Map{
					"$ref": "#/components/responses/NotFoundError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
		"delete": fiber.Map{
			"tags":        []string{collection.Name},
			"summary":     "Delete " + collection.Name,
			"description": "Delete a " + collection.Name + " by ID",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "id",
					"in":          "path",
					"required":    true,
					"description": collection.Name + " ID",
					"schema":      fiber.Map{"type": "string"},
				},
			},
			"responses": fiber.Map{
				"204": fiber.Map{
					"description": collection.Name + " deleted successfully",
				},
				"404": fiber.Map{
					"$ref": "#/components/responses/NotFoundError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateLibraryUploadPath() fiber.Map {
	return fiber.Map{
		"post": fiber.Map{
			"tags":        []string{"Library"},
			"summary":     "Upload file",
			"description": "Upload a file to the library",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"requestBody": fiber.Map{
				"required": true,
				"content": fiber.Map{
					"multipart/form-data": fiber.Map{
						"schema": fiber.Map{
							"type": "object",
							"properties": fiber.Map{
								"file": fiber.Map{
									"type":        "string",
									"format":      "binary",
									"description": "File to upload",
								},
							},
							"required": []string{"file"},
						},
					},
				},
			},
			"responses": fiber.Map{
				"201": fiber.Map{
					"description": "File uploaded successfully",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"type": "object",
								"properties": fiber.Map{
									"id": fiber.Map{
										"type":    "string",
										"example": "550e8400-e29b-41d4-a716-446655440000",
									},
									"filename": fiber.Map{
										"type":    "string",
										"example": "image.jpg",
									},
									"size": fiber.Map{
										"type":    "integer",
										"example": 1024000,
									},
									"mime_type": fiber.Map{
										"type":    "string",
										"example": "image/jpeg",
									},
									"url": fiber.Map{
										"type":    "string",
										"example": "/api/library/serve/550e8400-e29b-41d4-a716-446655440000",
									},
								},
							},
						},
					},
				},
				"400": fiber.Map{
					"$ref": "#/components/responses/ValidationError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateLibraryListPath() fiber.Map {
	return fiber.Map{
		"get": fiber.Map{
			"tags":        []string{"Library"},
			"summary":     "List assets",
			"description": "Get paginated list of uploaded assets",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "page",
					"in":          "query",
					"description": "Page number",
					"schema":      fiber.Map{"type": "integer", "default": 1},
				},
				{
					"name":        "limit",
					"in":          "query",
					"description": "Items per page",
					"schema":      fiber.Map{"type": "integer", "default": 20},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "List of assets",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"type": "object",
								"properties": fiber.Map{
									"data": fiber.Map{
										"type": "array",
										"items": fiber.Map{
											"type": "object",
											"properties": fiber.Map{
												"id":        fiber.Map{"type": "string"},
												"filename":  fiber.Map{"type": "string"},
												"size":      fiber.Map{"type": "integer"},
												"mime_type": fiber.Map{"type": "string"},
												"url":       fiber.Map{"type": "string"},
											},
										},
									},
									"pagination": fiber.Map{
										"$ref": "#/components/schemas/Pagination",
									},
								},
							},
						},
					},
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}

func (sg *SwaggerGenerator) generateLibraryAssetPath() fiber.Map {
	return fiber.Map{
		"get": fiber.Map{
			"tags":        []string{"Library"},
			"summary":     "Get asset details",
			"description": "Get asset metadata by ID",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "id",
					"in":          "path",
					"required":    true,
					"description": "Asset ID",
					"schema":      fiber.Map{"type": "string"},
				},
			},
			"responses": fiber.Map{
				"200": fiber.Map{
					"description": "Asset details",
					"content": fiber.Map{
						"application/json": fiber.Map{
							"schema": fiber.Map{
								"type": "object",
								"properties": fiber.Map{
									"id":        fiber.Map{"type": "string"},
									"filename":  fiber.Map{"type": "string"},
									"size":      fiber.Map{"type": "integer"},
									"mime_type": fiber.Map{"type": "string"},
									"url":       fiber.Map{"type": "string"},
								},
							},
						},
					},
				},
				"404": fiber.Map{
					"$ref": "#/components/responses/NotFoundError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
		"delete": fiber.Map{
			"tags":        []string{"Library"},
			"summary":     "Delete asset",
			"description": "Delete an asset by ID",
			"security": []fiber.Map{
				{"bearerAuth": []string{}},
			},
			"parameters": []fiber.Map{
				{
					"name":        "id",
					"in":          "path",
					"required":    true,
					"description": "Asset ID",
					"schema":      fiber.Map{"type": "string"},
				},
			},
			"responses": fiber.Map{
				"204": fiber.Map{
					"description": "Asset deleted successfully",
				},
				"404": fiber.Map{
					"$ref": "#/components/responses/NotFoundError",
				},
				"401": fiber.Map{
					"$ref": "#/components/responses/UnauthorizedError",
				},
			},
		},
	}
}
