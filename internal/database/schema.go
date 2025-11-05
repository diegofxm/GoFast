package database

import (
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm"
	"github.com/diegofxm/gofast/internal/config"
)

// CreateTable creates a new table with all fields and constraints
func CreateTable(db *gorm.DB, collection config.Collection, cfg config.DatabaseConfig) error {
	log.Printf("Creating table: %s (driver: %s)", collection.Name, cfg.Driver)
	
	// For PostgreSQL, always use raw SQL for consistency with UUID types
	if cfg.Driver == "postgres" {
		log.Printf("Using raw SQL for PostgreSQL table: %s", collection.Name)
		return createTableWithRawSQL(db, collection, cfg)
	}
	
	// For other databases, try GORM first
	err := createTableWithGORM(db, collection, cfg)
	if err != nil {
		log.Printf("GORM failed for table %s: %v", collection.Name, err)
		return err
	}
	
	log.Printf("GORM succeeded for table: %s", collection.Name)
	return nil
}

// createTableWithGORM creates table using GORM (original method)
func createTableWithGORM(db *gorm.DB, collection config.Collection, cfg config.DatabaseConfig) error {
	var columns []string
	var foreignKeys []string

	// Build column definitions
	for _, field := range collection.Fields {
		columnDef := buildColumnDefinition(field, cfg)
		columns = append(columns, columnDef)

		// Collect foreign key constraints
		if field.Relation != "" {
			fkConstraint := buildForeignKeyConstraint(collection.Name, field)
			if fkConstraint != "" {
				foreignKeys = append(foreignKeys, fkConstraint)
			}
		}
	}

	// Add default timestamps if not present (database-specific)
	driver, _ := GetDriver(cfg)
	if !hasField(collection.Fields, "created_at") {
		switch driver.GetDriverName() {
		case "postgres":
			columns = append(columns, "created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		case "sqlite":
			columns = append(columns, "created_at DATETIME DEFAULT CURRENT_TIMESTAMP")
		default: // MySQL
			columns = append(columns, "created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		}
	}
	if !hasField(collection.Fields, "updated_at") {
		switch driver.GetDriverName() {
		case "postgres":
			columns = append(columns, "updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		case "sqlite":
			columns = append(columns, "updated_at DATETIME DEFAULT CURRENT_TIMESTAMP")
		default: // MySQL
			columns = append(columns, "updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
		}
	}

	// Combine columns and foreign keys
	allConstraints := append(columns, foreignKeys...)
	query := fmt.Sprintf("CREATE TABLE %s (%s)", collection.Name, strings.Join(allConstraints, ", "))
	
	return db.Exec(query).Error
}

// AddColumn adds a new column to existing table
func AddColumn(db *gorm.DB, tableName string, field config.Field, cfg config.DatabaseConfig) error {
	columnDef := buildColumnDefinition(field, cfg)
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
func buildColumnDefinition(field config.Field, cfg config.DatabaseConfig) string {
	var parts []string

	// Column name and type
	columnType := getSQLTypeWithDriver(field.Type, cfg)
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

	// Default values for timestamps (database-specific)
	if field.Type == "timestamp" {
		driver, _ := GetDriver(cfg)
		if field.Name == "created_at" {
			parts = append(parts, "DEFAULT CURRENT_TIMESTAMP")
		} else if field.Name == "updated_at" {
			switch driver.GetDriverName() {
			case "postgres", "sqlite":
				parts = append(parts, "DEFAULT CURRENT_TIMESTAMP")
			default: // MySQL
				parts = append(parts, "DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
			}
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

	// Build foreign key constraint (simplified for compatibility)
	return fmt.Sprintf("CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s(%s)",
		constraintName, field.Name, refTable, refColumn)
}


// getSQLTypeWithDriver converts field type using specific database driver
func getSQLTypeWithDriver(fieldType string, cfg config.DatabaseConfig) string {
	driver, err := GetDriver(cfg)
	if err != nil {
		// Fallback to MySQL default
		mysqlDriver := &MySQLDriver{}
		return mysqlDriver.GetSQLType(fieldType)
	}
	return driver.GetSQLType(fieldType)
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

// TableExists checks if a table exists in the database (database agnostic)
func TableExists(db *gorm.DB, tableName string) (bool, error) {
	log.Printf("Checking table existence: %s", tableName)
	
	// Try GORM's built-in method first
	exists := db.Migrator().HasTable(tableName)
	
	// For PostgreSQL, if GORM fails, try raw SQL as fallback
	err := db.Raw("SELECT 1").Error
	if err != nil {
		log.Printf("GORM Migrator might be failing, using raw SQL fallback for table check: %s", tableName)
		
		// Use raw SQL to check table existence
		var count int64
		query := "SELECT COUNT(*) FROM information_schema.tables WHERE table_name = ? AND table_schema = CURRENT_SCHEMA()"
		err = db.Raw(query, tableName).Scan(&count).Error
		if err != nil {
			log.Printf("Raw SQL table check failed for %s: %v", tableName, err)
			return false, err
		}
		exists = count > 0
		log.Printf("Raw SQL table check result for %s: %v", tableName, exists)
	} else {
		log.Printf("GORM table check result for %s: %v", tableName, exists)
	}
	
	return exists, nil
}

// GetTableColumns gets current table structure (database agnostic)
func GetTableColumns(db *gorm.DB, tableName string) (map[string]ColumnInfo, error) {
	log.Printf("Getting columns for table: %s", tableName)
	
	// Try GORM's built-in method first
	columnTypes, err := db.Migrator().ColumnTypes(tableName)
	if err != nil {
		log.Printf("GORM ColumnTypes failed for %s, using raw SQL fallback: %v", tableName, err)
		return getTableColumnsWithRawSQL(db, tableName)
	}

	columnMap := make(map[string]ColumnInfo)
	for _, ct := range columnTypes {
		col := ColumnInfo{
			Name: ct.Name(),
			Type: ct.DatabaseTypeName(),
		}
		
		// Check if nullable
		if nullable, ok := ct.Nullable(); ok {
			if nullable {
				col.Null = "YES"
			} else {
				col.Null = "NO"
			}
		}
		
		// Check if primary key
		if primaryKey, ok := ct.PrimaryKey(); ok && primaryKey {
			col.Key = "PRI"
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

// createTableWithRawSQL creates table using raw SQL for PostgreSQL compatibility
func createTableWithRawSQL(db *gorm.DB, collection config.Collection, cfg config.DatabaseConfig) error {
	// Get driver for database-specific SQL
	driver, err := GetDriver(cfg)
	if err != nil {
		return err
	}
	
	var columns []string
	var primaryKeys []string
	var foreignKeys []string
	
	// Build column definitions
	for _, field := range collection.Fields {
		var columnDef string
		
		// Column name and type
		fieldType := driver.GetSQLType(field.Type)
		
		// Handle special cases for PostgreSQL UUID primary keys
		if driver.GetDriverName() == "postgres" && field.Type == "uuid" && field.Primary {
			fieldType = "UUID DEFAULT gen_random_uuid()"
		}
		
		columnDef = fmt.Sprintf("%s %s", field.Name, fieldType)
		
		// Add constraints
		if field.Required {
			columnDef += " NOT NULL"
		}
		
		if field.Unique {
			columnDef += " UNIQUE"
		}
		
		if field.Primary {
			primaryKeys = append(primaryKeys, field.Name)
		}
		
		columns = append(columns, columnDef)
		
		// Handle foreign keys
		if field.Relation != "" {
			parts := strings.Split(field.Relation, ".")
			if len(parts) == 2 {
				tableName := parts[0]
				columnName := parts[1]
				foreignKeys = append(foreignKeys, fmt.Sprintf(
					"FOREIGN KEY (%s) REFERENCES %s(%s)", 
					field.Name, tableName, columnName,
				))
			}
		}
	}
	
	// Add timestamps if not present
	hasCreatedAt := false
	hasUpdatedAt := false
	for _, field := range collection.Fields {
		if field.Name == "created_at" {
			hasCreatedAt = true
		}
		if field.Name == "updated_at" {
			hasUpdatedAt = true
		}
	}
	
	if !hasCreatedAt {
		switch driver.GetDriverName() {
		case "postgres":
			columns = append(columns, "created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		case "sqlite":
			columns = append(columns, "created_at DATETIME DEFAULT CURRENT_TIMESTAMP")
		default: // MySQL
			columns = append(columns, "created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		}
	}
	
	if !hasUpdatedAt {
		switch driver.GetDriverName() {
		case "postgres":
			columns = append(columns, "updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP")
		case "sqlite":
			columns = append(columns, "updated_at DATETIME DEFAULT CURRENT_TIMESTAMP")
		default: // MySQL
			columns = append(columns, "updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP")
		}
	}
	
	// Build CREATE TABLE statement
	createSQL := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n", collection.Name)
	createSQL += "  " + strings.Join(columns, ",\n  ")
	
	// Add primary key constraint
	if len(primaryKeys) > 0 {
		createSQL += fmt.Sprintf(",\n  PRIMARY KEY (%s)", strings.Join(primaryKeys, ", "))
	}
	
	// Add foreign key constraints
	if len(foreignKeys) > 0 {
		createSQL += ",\n  " + strings.Join(foreignKeys, ",\n  ")
	}
	
	createSQL += "\n)"
	
	log.Printf("Creating table with raw SQL: %s", collection.Name)
	log.Printf("SQL: %s", createSQL)
	
	err = db.Exec(createSQL).Error
	if err != nil {
		log.Printf("Raw SQL failed for table %s: %v", collection.Name, err)
		return err
	}
	
	log.Printf("Raw SQL succeeded for table: %s", collection.Name)
	return nil
}


// getTableColumnsWithRawSQL gets table columns using raw SQL for PostgreSQL compatibility
func getTableColumnsWithRawSQL(db *gorm.DB, tableName string) (map[string]ColumnInfo, error) {
	log.Printf("Using raw SQL to get columns for table: %s", tableName)
	
	columnMap := make(map[string]ColumnInfo)
	
	// PostgreSQL query to get column information
	query := `
		SELECT 
			column_name,
			data_type,
			is_nullable,
			column_default,
			CASE 
				WHEN column_name IN (
					SELECT column_name 
					FROM information_schema.key_column_usage 
					WHERE table_name = ? AND constraint_name LIKE '%_pkey'
				) THEN 'PRI'
				ELSE ''
			END as key_type
		FROM information_schema.columns 
		WHERE table_name = ? AND table_schema = CURRENT_SCHEMA()
		ORDER BY ordinal_position
	`
	
	rows, err := db.Raw(query, tableName, tableName).Rows()
	if err != nil {
		log.Printf("Raw SQL query failed for table %s: %v", tableName, err)
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var columnName, dataType, isNullable, keyType string
		var columnDefault *string
		
		err := rows.Scan(&columnName, &dataType, &isNullable, &columnDefault, &keyType)
		if err != nil {
			log.Printf("Failed to scan row for table %s: %v", tableName, err)
			continue
		}
		
		col := ColumnInfo{
			Name:    columnName,
			Type:    dataType,
			Null:    isNullable,
			Key:     keyType,
			Default: columnDefault,
		}
		
		columnMap[columnName] = col
	}
	
	log.Printf("Raw SQL found %d columns for table %s", len(columnMap), tableName)
	return columnMap, nil
}
