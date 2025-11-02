package database

import (
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm"
	"github.com/diegofxm/gofast/internal/config"
)

// CreateTable creates a new table with all fields and constraints
func CreateTable(db *gorm.DB, collection config.Collection) error {
	var columns []string
	var foreignKeys []string

	// Build column definitions
	for _, field := range collection.Fields {
		columnDef := buildColumnDefinition(field)
		columns = append(columns, columnDef)

		// Collect foreign key constraints
		if field.Relation != "" {
			fkConstraint := buildForeignKeyConstraint(collection.Name, field)
			if fkConstraint != "" {
				foreignKeys = append(foreignKeys, fkConstraint)
			}
		}
	}

	// Add default timestamps if not present
	if !hasField(collection.Fields, "created_at") {
		columns = append(columns, "created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
	}
	if !hasField(collection.Fields, "updated_at") {
		columns = append(columns, "updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
	}

	// Combine columns and foreign keys
	allConstraints := append(columns, foreignKeys...)
	query := fmt.Sprintf("CREATE TABLE %s (%s)", collection.Name, strings.Join(allConstraints, ", "))
	
	return db.Exec(query).Error
}

// AddColumn adds a new column to existing table
func AddColumn(db *gorm.DB, tableName string, field config.Field) error {
	columnDef := buildColumnDefinition(field)
	query := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", tableName, columnDef)
	return db.Exec(query).Error
}

// AddForeignKey adds a foreign key constraint to existing table
func AddForeignKey(db *gorm.DB, tableName string, field config.Field) error {
	if field.Relation == "" {
		return nil
	}

	fkConstraint := buildForeignKeyConstraint(tableName, field)
	if fkConstraint == "" {
		return fmt.Errorf("failed to build foreign key constraint")
	}

	query := fmt.Sprintf("ALTER TABLE %s ADD %s", tableName, fkConstraint)
	return db.Exec(query).Error
}

// buildColumnDefinition builds SQL column definition from field config
func buildColumnDefinition(field config.Field) string {
	var parts []string

	// Column name and type
	columnType := getSQLType(field.Type)
	parts = append(parts, fmt.Sprintf("%s %s", field.Name, columnType))

	// Primary key
	if field.Primary {
		parts = append(parts, "PRIMARY KEY")
	}

	// Not null
	if field.Required {
		parts = append(parts, "NOT NULL")
	}

	// Unique
	if field.Unique {
		parts = append(parts, "UNIQUE")
	}

	// Default values for timestamps
	if field.Type == "timestamp" {
		if field.Name == "created_at" {
			parts = append(parts, "DEFAULT CURRENT_TIMESTAMP")
		} else if field.Name == "updated_at" {
			parts = append(parts, "DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
		}
	}

	return strings.Join(parts, " ")
}

// buildForeignKeyConstraint builds foreign key constraint from relation
func buildForeignKeyConstraint(tableName string, field config.Field) string {
	if field.Relation == "" {
		return ""
	}

	// Parse relation format: "table.column"
	parts := strings.Split(field.Relation, ".")
	if len(parts) != 2 {
		log.Printf("Invalid relation format: %s (expected table.column)", field.Relation)
		return ""
	}

	refTable := parts[0]
	refColumn := parts[1]

	// Generate constraint name
	constraintName := fmt.Sprintf("fk_%s_%s", tableName, field.Name)

	// Build foreign key constraint
	return fmt.Sprintf("CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(%s) ON DELETE SET NULL ON UPDATE CASCADE",
		constraintName, field.Name, refTable, refColumn)
}

// getSQLType converts field type to MySQL type
func getSQLType(fieldType string) string {
	switch fieldType {
	case "uuid":
		return "CHAR(36)"
	case "string":
		return "VARCHAR(255)"
	case "text":
		return "TEXT"
	case "int":
		return "INT"
	case "bigint":
		return "BIGINT"
	case "float":
		return "FLOAT"
	case "decimal":
		return "DECIMAL(10,2)"
	case "bool", "boolean":
		return "BOOLEAN"
	case "timestamp":
		return "TIMESTAMP"
	case "date":
		return "DATE"
	case "json":
		return "JSON"
	default:
		return "VARCHAR(255)"
	}
}

// hasField checks if a field exists in the collection
func hasField(fields []config.Field, fieldName string) bool {
	for _, field := range fields {
		if field.Name == fieldName {
			return true
		}
	}
	return false
}

// TableExists checks if a table exists in the database
func TableExists(db *gorm.DB, tableName string) (bool, error) {
	var exists bool
	err := db.Raw("SELECT COUNT(*) > 0 FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?", tableName).Scan(&exists).Error
	return exists, err
}

// GetTableColumns gets current table structure
func GetTableColumns(db *gorm.DB, tableName string) (map[string]ColumnInfo, error) {
	query := "SHOW COLUMNS FROM " + tableName
	rows, err := db.Raw(query).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnMap := make(map[string]ColumnInfo)
	for rows.Next() {
		var col ColumnInfo
		var defaultVal interface{}
		
		err := rows.Scan(&col.Name, &col.Type, &col.Null, &col.Key, &defaultVal, &col.Extra)
		if err != nil {
			return nil, err
		}
		
		if defaultVal != nil {
			defaultStr := fmt.Sprintf("%v", defaultVal)
			col.Default = &defaultStr
		}
		
		columnMap[col.Name] = col
	}

	return columnMap, nil
}

// ColumnInfo represents database column information
type ColumnInfo struct {
	Name    string
	Type    string
	Null    string
	Key     string
	Default *string
	Extra   string
}
