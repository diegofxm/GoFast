package docs

import (
	"github.com/gofiber/fiber/v2"
	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/types"
)

// SchemaGenerator handles Swagger schema generation
type SchemaGenerator struct {
	config *config.Config
}

// NewSchemaGenerator creates a new schema generator
func NewSchemaGenerator(cfg *config.Config) *SchemaGenerator {
	return &SchemaGenerator{
		config: cfg,
	}
}

// GenerateCollectionSchema generates schema for a collection using types system
func (sg *SchemaGenerator) GenerateCollectionSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}
	required := []string{}

	for _, field := range collection.Fields {
		properties[field.Name] = sg.GenerateFieldSchema(field)
		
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

// GenerateFieldSchema generates schema for a single field using types system
func (sg *SchemaGenerator) GenerateFieldSchema(field types.Field) fiber.Map {
	schema := fiber.Map{}

	// Convert field type to types.DataType for validation
	dataType := types.DataType(field.Type)

	// Map field types to Swagger types using types system
	switch dataType {
	case types.TypeString, types.TypeText, types.TypeSlug, types.TypeRichText, types.TypeMarkdown:
		schema["type"] = "string"
		
	case types.TypeEmail:
		schema["type"] = "string"
		schema["format"] = "email"
		schema["example"] = "user@example.com"
		
	case types.TypeURL:
		schema["type"] = "string"
		schema["format"] = "uri"
		schema["example"] = "https://example.com"
		
	case types.TypePassword:
		schema["type"] = "string"
		schema["format"] = "password"
		schema["example"] = "********"
		
	case types.TypePhone:
		schema["type"] = "string"
		schema["pattern"] = "^[+]?[1-9]\\d{1,14}$"
		schema["example"] = "+1234567890"
		
	case types.TypeColor:
		schema["type"] = "string"
		schema["pattern"] = "^#[0-9a-fA-F]{6}$"
		schema["example"] = "#FF5733"
		
	case types.TypeID:
		schema["type"] = "integer"
		schema["format"] = "int64"
		schema["example"] = 1
		
	case types.TypeInt:
		schema["type"] = "integer"
		schema["format"] = "int32"
		schema["example"] = 42
		
	case types.TypeBigInt:
		schema["type"] = "integer"
		schema["format"] = "int64"
		schema["example"] = 9223372036854775807
		
	case types.TypeFloat:
		schema["type"] = "number"
		schema["format"] = "float"
		schema["example"] = 3.14
		
	case types.TypeDecimal, types.TypeMoney:
		schema["type"] = "number"
		schema["format"] = "double"
		schema["example"] = 99.99
		
	case types.TypeBool, types.TypeBoolean:
		schema["type"] = "boolean"
		schema["example"] = true
		
	case types.TypeDate:
		schema["type"] = "string"
		schema["format"] = "date"
		schema["example"] = "2023-12-25"
		
	case types.TypeDateTime, types.TypeTimestamp:
		schema["type"] = "string"
		schema["format"] = "date-time"
		schema["example"] = "2023-12-25T10:30:00Z"
		
	case types.TypeTime:
		schema["type"] = "string"
		schema["format"] = "time"
		schema["example"] = "10:30:00"
		
	case types.TypeUUID:
		schema["type"] = "string"
		schema["format"] = "uuid"
		schema["example"] = "550e8400-e29b-41d4-a716-446655440000"
		
	case types.TypeUUIDShort:
		schema["type"] = "string"
		schema["pattern"] = "^[a-zA-Z0-9_-]{8,25}$"
		schema["example"] = "V1StGXR8_Z5jdHi6B-myT"
		
	case types.TypeJSON:
		schema["type"] = "object"
		schema["example"] = fiber.Map{"key": "value"}
		
	case types.TypeArray:
		schema["type"] = "array"
		schema["items"] = fiber.Map{"type": "string"}
		schema["example"] = []string{"item1", "item2"}
		
	case types.TypeStringArray:
		schema["type"] = "array"
		schema["items"] = fiber.Map{"type": "string"}
		schema["example"] = []string{"apple", "banana", "cherry"}
		
	case types.TypeIntArray:
		schema["type"] = "array"
		schema["items"] = fiber.Map{"type": "integer"}
		schema["example"] = []int{1, 2, 3}
		
	case types.TypeFile, types.TypeImage, types.TypeVideo, types.TypeAudio:
		schema["type"] = "string"
		schema["format"] = "binary"
		schema["description"] = "File upload"
		
	case types.TypeEnum, types.TypeSelect:
		schema["type"] = "string"
		// Add enum values if available from field options
		if field.Type == "enum" || field.Type == "select" {
			schema["enum"] = []string{"option1", "option2", "option3"}
			schema["example"] = "option1"
		}
		
	case types.TypeMultiSelect:
		schema["type"] = "array"
		schema["items"] = fiber.Map{
			"type": "string",
			"enum": []string{"option1", "option2", "option3"},
		}
		schema["example"] = []string{"option1", "option2"}
		
	case types.TypeRelation, types.TypeForeignKey:
		schema["type"] = "string"
		schema["format"] = "uuid"
		schema["description"] = "Reference to related entity"
		schema["example"] = "550e8400-e29b-41d4-a716-446655440000"
		
	case types.TypeCountry:
		schema["type"] = "string"
		schema["pattern"] = "^[A-Z]{2}$"
		schema["example"] = "US"
		
	case types.TypeLanguage:
		schema["type"] = "string"
		schema["pattern"] = "^[a-z]{2}(-[A-Z]{2})?$"
		schema["example"] = "en-US"
		
	case types.TypeCurrency:
		schema["type"] = "string"
		schema["pattern"] = "^[A-Z]{3}$"
		schema["example"] = "USD"
		
	default:
		schema["type"] = "string"
		schema["description"] = "Unknown field type: " + field.Type
	}

	// Add field description if available
	if field.Name != "" {
		if desc, exists := schema["description"]; exists {
			schema["description"] = desc.(string) + " (Field: " + field.Name + ")"
		} else {
			schema["description"] = "Field: " + field.Name
		}
	}

	// Add validation constraints from field options
	sg.addValidationConstraints(schema, field)

	return schema
}

// addValidationConstraints adds validation constraints to schema based on field configuration
func (sg *SchemaGenerator) addValidationConstraints(schema fiber.Map, field types.Field) {
	// Add constraints based on field type and options
	switch types.DataType(field.Type) {
	case types.TypeString, types.TypeText, types.TypeEmail, types.TypeURL:
		// String length constraints would be added here if field had options
		// This is a placeholder for when we integrate with the types.FieldOptions system
		if field.Type == "email" {
			schema["maxLength"] = 255
		}
		if field.Type == "url" {
			schema["maxLength"] = 2048
		}
		
	case types.TypeInt, types.TypeBigInt:
		// Numeric constraints would be added here
		if types.DataType(field.Type) == types.TypeInt {
			schema["minimum"] = -2147483648
			schema["maximum"] = 2147483647
		}
		
	case types.TypeFloat, types.TypeDecimal, types.TypeMoney:
		// Decimal constraints
		if types.DataType(field.Type) == types.TypeMoney {
			schema["minimum"] = 0
			schema["multipleOf"] = 0.01
		}
	}

	// Add required constraint
	if field.Required {
		schema["nullable"] = false
	}

	// Add unique constraint as description note
	if field.Unique {
		if desc, exists := schema["description"]; exists {
			schema["description"] = desc.(string) + " (Unique)"
		} else {
			schema["description"] = "Unique field"
		}
	}
}

// GenerateCreateSchema generates schema for creating a resource (excludes auto-generated fields)
func (sg *SchemaGenerator) GenerateCreateSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}
	required := []string{}

	for _, field := range collection.Fields {
		// Skip auto-generated fields
		if sg.isAutoGeneratedField(field) {
			continue
		}
		
		properties[field.Name] = sg.GenerateFieldSchema(field)
		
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

// GenerateUpdateSchema generates schema for updating a resource (all fields optional)
func (sg *SchemaGenerator) GenerateUpdateSchema(collection types.Collection) fiber.Map {
	properties := fiber.Map{}

	for _, field := range collection.Fields {
		// Skip primary key and auto-generated fields
		if field.Primary || sg.isAutoGeneratedField(field) {
			continue
		}
		
		properties[field.Name] = sg.GenerateFieldSchema(field)
	}

	return fiber.Map{
		"type":       "object",
		"properties": properties,
	}
}

// isAutoGeneratedField checks if a field is auto-generated
func (sg *SchemaGenerator) isAutoGeneratedField(field types.Field) bool {
	autoFields := []string{"id", "created_at", "updated_at", "deleted_at"}
	
	for _, autoField := range autoFields {
		if field.Name == autoField {
			return true
		}
	}
	
	// Also check if it's a primary key with auto-increment type
	if field.Primary && (types.DataType(field.Type) == types.TypeID || types.DataType(field.Type) == types.TypeUUID) {
		return true
	}
	
	return false
}

// GenerateCommonSchemas generates common schemas used across the API
func (sg *SchemaGenerator) GenerateCommonSchemas() fiber.Map {
	return fiber.Map{
		"Pagination": fiber.Map{
			"type": "object",
			"properties": fiber.Map{
				"page": fiber.Map{
					"type":        "integer",
					"minimum":     1,
					"example":     1,
					"description": "Current page number",
				},
				"limit": fiber.Map{
					"type":        "integer",
					"minimum":     1,
					"maximum":     100,
					"example":     20,
					"description": "Number of items per page",
				},
				"total": fiber.Map{
					"type":        "integer",
					"minimum":     0,
					"example":     100,
					"description": "Total number of items",
				},
				"pages": fiber.Map{
					"type":        "integer",
					"minimum":     0,
					"example":     5,
					"description": "Total number of pages",
				},
			},
			"required": []string{"page", "limit", "total", "pages"},
		},
		
		"Error": fiber.Map{
			"type": "object",
			"properties": fiber.Map{
				"error": fiber.Map{
					"type":        "string",
					"description": "Error message",
					"example":     "Resource not found",
				},
				"code": fiber.Map{
					"type":        "string",
					"description": "Error code",
					"example":     "NOT_FOUND",
				},
				"details": fiber.Map{
					"type":        "object",
					"description": "Additional error details",
				},
			},
			"required": []string{"error"},
		},
		
		"ValidationError": fiber.Map{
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
								"type":        "string",
								"description": "Field name that failed validation",
								"example":     "email",
							},
							"rule": fiber.Map{
								"type":        "string",
								"description": "Validation rule that failed",
								"example":     "required",
							},
							"message": fiber.Map{
								"type":        "string",
								"description": "Human-readable error message",
								"example":     "Email is required",
							},
							"value": fiber.Map{
								"description": "The value that failed validation",
								"example":     "",
							},
						},
						"required": []string{"field", "rule", "message", "value"},
					},
				},
			},
			"required": []string{"error", "details"},
		},
		
		"LoginRequest": fiber.Map{
			"type": "object",
			"required": []string{"email", "password"},
			"properties": fiber.Map{
				"email": fiber.Map{
					"type":        "string",
					"format":      "email",
					"description": "User email address",
					"example":     "admin@gofast.local",
				},
				"password": fiber.Map{
					"type":        "string",
					"format":      "password",
					"minLength":   6,
					"description": "User password (minimum 6 characters)",
					"example":     "admin123",
				},
			},
		},
		
		"LoginResponse": fiber.Map{
			"type": "object",
			"properties": fiber.Map{
				"token": fiber.Map{
					"type":        "string",
					"description": "JWT authentication token",
					"example":     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
				},
				"user": fiber.Map{
					"$ref": "#/components/schemas/User",
				},
				"expires_in": fiber.Map{
					"type":        "integer",
					"description": "Token expiration time in seconds",
					"example":     3600,
				},
			},
			"required": []string{"token", "user"},
		},
		
		"FileUploadResponse": fiber.Map{
			"type": "object",
			"properties": fiber.Map{
				"id": fiber.Map{
					"type":        "string",
					"format":      "uuid",
					"description": "Unique file identifier",
					"example":     "550e8400-e29b-41d4-a716-446655440000",
				},
				"filename": fiber.Map{
					"type":        "string",
					"description": "Original filename",
					"example":     "document.pdf",
				},
				"size": fiber.Map{
					"type":        "integer",
					"description": "File size in bytes",
					"example":     1024000,
				},
				"mime_type": fiber.Map{
					"type":        "string",
					"description": "MIME type of the file",
					"example":     "application/pdf",
				},
				"url": fiber.Map{
					"type":        "string",
					"format":      "uri",
					"description": "URL to access the file",
					"example":     "/api/library/serve/550e8400-e29b-41d4-a716-446655440000",
				},
				"thumbnail": fiber.Map{
					"type":        "string",
					"format":      "uri",
					"description": "URL to thumbnail (for images)",
					"example":     "/api/library/thumbnail/550e8400-e29b-41d4-a716-446655440000",
				},
				"created_at": fiber.Map{
					"type":        "string",
					"format":      "date-time",
					"description": "Upload timestamp",
					"example":     "2023-12-25T10:30:00Z",
				},
			},
			"required": []string{"id", "filename", "size", "mime_type", "url", "created_at"},
		},
	}
}
