package collections

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/types"
	"github.com/diegofxm/gofast/internal/validators"
)

// Note: Conversion functions removed - now using types.Collection directly

// CreateListHandler creates a handler to list all records from a collection
func CreateListHandler(collection types.Collection) fiber.Handler {
	return func(c *fiber.Ctx) error {
		db := database.GetDB()
		
		var results []map[string]interface{}
		var query string
		
		// Special handling for users collection - hide superusers from public API
		if collection.Name == "users" {
			query = fmt.Sprintf("SELECT * FROM %s WHERE role != 'superuser' ORDER BY created_at DESC", collection.Name)
		} else {
			query = fmt.Sprintf("SELECT * FROM %s ORDER BY created_at DESC", collection.Name)
		}
		
		rows, err := db.Raw(query).Rows()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		// Get column names
		columns, err := rows.Columns()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		for rows.Next() {
			values := make([]interface{}, len(columns))
			valuePtrs := make([]interface{}, len(columns))
			for i := range values {
				valuePtrs[i] = &values[i]
			}

			if err := rows.Scan(valuePtrs...); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}

			record := make(map[string]interface{})
			for i, col := range columns {
				val := values[i]
				if b, ok := val.([]byte); ok {
					record[col] = string(b)
				} else {
					record[col] = val
				}
			}
			results = append(results, record)
		}

		return c.JSON(fiber.Map{
			"data":  results,
			"count": len(results),
		})
	}
}

// CreateHandler creates a handler to create a new record
func CreateHandler(collection types.Collection) fiber.Handler {
	return func(c *fiber.Ctx) error {
		db := database.GetDB()

		var data map[string]interface{}
		if err := c.BodyParser(&data); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		// Validate data using validators module
		validator := validators.NewDataValidator(db)
		if err := validator.ValidateCreate(collection, data); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Validation failed",
				"details": err.Error(),
			})
		}

		// Process validated data
		processedData := make(map[string]interface{})
		
		for _, field := range collection.Fields {
			value, exists := data[field.Name]
			
			// Handle primary key
			if field.Primary && field.Type == "uuid" {
				if !exists || value == "" {
					processedData[field.Name] = uuid.New().String()
				} else {
					processedData[field.Name] = value
				}
				continue
			}
			
			// Handle required fields
			if field.Required && (!exists || value == nil || value == "") {
				return c.Status(400).JSON(fiber.Map{
					"error": fmt.Sprintf("Field '%s' is required", field.Name),
				})
			}
			
			// Handle timestamps
			if field.Type == "timestamp" && field.Name == "created_at" {
				processedData[field.Name] = time.Now()
				continue
			}
			if field.Type == "timestamp" && field.Name == "updated_at" {
				processedData[field.Name] = time.Now()
				continue
			}
			
			// Add field if provided
			if exists {
				processedData[field.Name] = value
			}
		}

		// Build dynamic INSERT query
		columns := make([]string, 0)
		values := make([]interface{}, 0)
		placeholders := make([]string, 0)

		for key, value := range processedData {
			columns = append(columns, key)
			values = append(values, value)
			placeholders = append(placeholders, "?")
		}

		query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
			collection.Name,
			strings.Join(columns, ", "),
			strings.Join(placeholders, ", "))

		if err := db.Exec(query, values...).Error; err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(201).JSON(fiber.Map{
			"data":    processedData,
			"message": "Record created successfully",
		})
	}
}

// CreateGetHandler creates a handler to get a single record by ID
func CreateGetHandler(collection types.Collection) fiber.Handler {
	return func(c *fiber.Ctx) error {
		db := database.GetDB()
		id := c.Params("id")

		// Use dynamic query to get all columns
		var result map[string]interface{}
		var query string
		
		// Special handling for users collection - hide superusers from public API
		if collection.Name == "users" {
			query = fmt.Sprintf("SELECT * FROM %s WHERE id = ? AND role != 'superuser'", collection.Name)
		} else {
			query = fmt.Sprintf("SELECT * FROM %s WHERE id = ?", collection.Name)
		}
		
		rows, err := db.Raw(query, id).Rows()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		if !rows.Next() {
			return c.Status(404).JSON(fiber.Map{"error": "Record not found"})
		}

		// Get column names dynamically
		columns, err := rows.Columns()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		result = make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				result[col] = string(b)
			} else {
				result[col] = val
			}
		}

		return c.JSON(fiber.Map{"data": result})
	}
}

// CreateUpdateHandler creates a handler to update a record
func CreateUpdateHandler(collection types.Collection) fiber.Handler {
	return func(c *fiber.Ctx) error {
		db := database.GetDB()
		id := c.Params("id")

		var data map[string]interface{}
		if err := c.BodyParser(&data); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
		}

		// Remove ID from update data
		delete(data, "id")
		
		// Validate update data using validators module
		validator := validators.NewDataValidator(db)
		if err := validator.ValidateUpdate(collection, id, data); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Validation failed",
				"details": err.Error(),
			})
		}
		
		// Add updated_at timestamp
		data["updated_at"] = time.Now()

		// Build dynamic UPDATE query
		setParts := make([]string, 0)
		values := make([]interface{}, 0)

		for key, value := range data {
			// Skip fields that don't exist in collection
			fieldExists := false
			for _, field := range collection.Fields {
				if field.Name == key || key == "updated_at" {
					fieldExists = true
					break
				}
			}
			
			if fieldExists {
				setParts = append(setParts, key+" = ?")
				values = append(values, value)
			}
		}

		if len(setParts) == 0 {
			return c.Status(400).JSON(fiber.Map{"error": "No valid fields to update"})
		}

		values = append(values, id) // Add ID for WHERE clause

		var query string
		// Special handling for users collection - prevent updating superusers via public API
		if collection.Name == "users" {
			query = fmt.Sprintf("UPDATE %s SET %s WHERE id = ? AND role != 'superuser'",
				collection.Name, strings.Join(setParts, ", "))
		} else {
			query = fmt.Sprintf("UPDATE %s SET %s WHERE id = ?",
				collection.Name, strings.Join(setParts, ", "))
		}

		result := db.Exec(query, values...)
		if result.Error != nil {
			return c.Status(400).JSON(fiber.Map{"error": result.Error.Error()})
		}

		if result.RowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Record not found"})
		}

		data["id"] = id
		return c.JSON(fiber.Map{
			"data":    data,
			"message": "Record updated successfully",
		})
	}
}

// CreateDeleteHandler creates a handler to delete a record
func CreateDeleteHandler(collection types.Collection) fiber.Handler {
	return func(c *fiber.Ctx) error {
		db := database.GetDB()
		id := c.Params("id")

		var query string
		// Special handling for users collection - prevent deleting superusers via public API
		if collection.Name == "users" {
			query = fmt.Sprintf("DELETE FROM %s WHERE id = ? AND role != 'superuser'", collection.Name)
		} else {
			query = fmt.Sprintf("DELETE FROM %s WHERE id = ?", collection.Name)
		}
		result := db.Exec(query, id)

		if result.Error != nil {
			return c.Status(400).JSON(fiber.Map{"error": result.Error.Error()})
		}

		if result.RowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Record not found"})
		}

		return c.JSON(fiber.Map{
			"message": "Record deleted successfully",
		})
	}
}
