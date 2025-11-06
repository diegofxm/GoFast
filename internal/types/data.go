package types

import "fmt"

// DataType represents supported data types for fields
type DataType string

// Basic data types
const (
	// String types
	TypeString   DataType = "string"
	TypeText     DataType = "text"
	TypeEmail    DataType = "email"
	TypeURL      DataType = "url"
	TypePassword DataType = "password"
	TypeSlug     DataType = "slug"
	
	// Numeric types
	TypeInt     DataType = "int"
	TypeBigInt  DataType = "bigint"
	TypeFloat   DataType = "float"
	TypeDecimal DataType = "decimal"
	TypeMoney   DataType = "money"
	
	// Boolean
	TypeBool    DataType = "bool"
	TypeBoolean DataType = "boolean" // Alias for bool
	
	// Date/Time types
	TypeDate      DataType = "date"
	TypeDateTime  DataType = "datetime"
	TypeTimestamp DataType = "timestamp"
	TypeTime      DataType = "time"
	
	// ID types
	TypeID       DataType = "id"         // Auto-increment integer: 1, 2, 3, 4...
	TypeUUID     DataType = "uuid"       // Full UUID: 550e8400-e29b-41d4-a716-446655440000
	TypeUUIDShort DataType = "uuid_short" // Short UUID: nanoid, cuid, etc.
	
	// JSON
	TypeJSON DataType = "json"
	
	// Array types
	TypeArray      DataType = "array"
	TypeStringArray DataType = "string_array"
	TypeIntArray   DataType = "int_array"
	
	// File types
	TypeFile  DataType = "file"
	TypeImage DataType = "image"
	TypeVideo DataType = "video"
	TypeAudio DataType = "audio"
	
	// Selection types
	TypeEnum        DataType = "enum"
	TypeSelect      DataType = "select"
	TypeMultiSelect DataType = "multiselect"
	
	// Relation types
	TypeRelation   DataType = "relation"
	TypeForeignKey DataType = "foreign_key"
	
	// Special types
	TypeRichText DataType = "richtext"
	TypeMarkdown DataType = "markdown"
	TypeColor    DataType = "color"
	TypePhone    DataType = "phone"
	TypeCountry  DataType = "country"
	TypeLanguage DataType = "language"
	TypeCurrency DataType = "currency"
)

// RelationType represents types of relationships between entities
type RelationType string

const (
	RelationHasOne     RelationType = "hasOne"
	RelationHasMany    RelationType = "hasMany"
	RelationBelongsTo  RelationType = "belongsTo"
	RelationManyToMany RelationType = "manyToMany"
)

// GetSupportedDataTypes returns all supported data types
func GetSupportedDataTypes() []DataType {
	return []DataType{
		// Strings
		TypeString, TypeText, TypeEmail, TypeURL, TypePassword, TypeSlug,
		// Numbers
		TypeInt, TypeBigInt, TypeFloat, TypeDecimal, TypeMoney,
		// Boolean
		TypeBool, TypeBoolean,
		// Dates
		TypeDate, TypeDateTime, TypeTimestamp, TypeTime,
		// IDs
		TypeID, TypeUUID, TypeUUIDShort,
		// Special
		TypeJSON,
		// Arrays
		TypeArray, TypeStringArray, TypeIntArray,
		// Files
		TypeFile, TypeImage, TypeVideo, TypeAudio,
		// Selection
		TypeEnum, TypeSelect, TypeMultiSelect,
		// Relations
		TypeRelation, TypeForeignKey,
		// Rich content
		TypeRichText, TypeMarkdown, TypeColor, TypePhone, TypeCountry, TypeLanguage, TypeCurrency,
	}
}

// IsValidDataType checks if a data type is supported
func IsValidDataType(dataType string) bool {
	dt := DataType(dataType)
	for _, supported := range GetSupportedDataTypes() {
		if dt == supported {
			return true
		}
	}
	return false
}

// GetSQLType converts DataType to appropriate SQL type for different databases
func (dt DataType) GetSQLType(driver string) string {
	switch driver {
	case "mysql":
		return dt.getMySQLType()
	case "postgres":
		return dt.getPostgreSQLType()
	case "sqlite":
		return dt.getSQLiteType()
	default:
		return dt.getSQLiteType() // Default to SQLite
	}
}

// getMySQLType returns MySQL-specific SQL type
func (dt DataType) getMySQLType() string {
	switch dt {
	case TypeString, TypeEmail, TypeURL, TypeSlug, TypePhone, TypeCountry, TypeLanguage, TypeCurrency:
		return "VARCHAR(255)"
	case TypeText, TypeRichText, TypeMarkdown:
		return "TEXT"
	case TypePassword:
		return "VARCHAR(255)" // For hashed passwords
	case TypeInt:
		return "INT"
	case TypeBigInt:
		return "BIGINT"
	case TypeFloat:
		return "FLOAT"
	case TypeDecimal, TypeMoney:
		return "DECIMAL(10,2)"
	case TypeBool, TypeBoolean:
		return "BOOLEAN"
	case TypeDate:
		return "DATE"
	case TypeDateTime, TypeTimestamp:
		return "DATETIME"
	case TypeTime:
		return "TIME"
	case TypeID:
		return "INT AUTO_INCREMENT"
	case TypeUUID:
		return "CHAR(36)"
	case TypeUUIDShort:
		return "VARCHAR(21)" // For nanoid (21 chars) or similar
	case TypeJSON:
		return "JSON"
	case TypeArray, TypeStringArray, TypeIntArray:
		return "JSON"
	case TypeFile, TypeImage, TypeVideo, TypeAudio:
		return "VARCHAR(500)" // File paths
	case TypeEnum, TypeSelect:
		return "VARCHAR(100)"
	case TypeMultiSelect:
		return "JSON"
	case TypeRelation, TypeForeignKey:
		return "CHAR(36)" // UUID foreign key
	case TypeColor:
		return "VARCHAR(7)" // #FFFFFF
	default:
		return "VARCHAR(255)"
	}
}

// getPostgreSQLType returns PostgreSQL-specific SQL type
func (dt DataType) getPostgreSQLType() string {
	switch dt {
	case TypeString, TypeEmail, TypeURL, TypeSlug, TypePhone, TypeCountry, TypeLanguage, TypeCurrency:
		return "VARCHAR(255)"
	case TypeText, TypeRichText, TypeMarkdown:
		return "TEXT"
	case TypePassword:
		return "VARCHAR(255)"
	case TypeInt:
		return "INTEGER"
	case TypeBigInt:
		return "BIGINT"
	case TypeFloat:
		return "REAL"
	case TypeDecimal, TypeMoney:
		return "DECIMAL(10,2)"
	case TypeBool, TypeBoolean:
		return "BOOLEAN"
	case TypeDate:
		return "DATE"
	case TypeDateTime, TypeTimestamp:
		return "TIMESTAMP"
	case TypeTime:
		return "TIME"
	case TypeID:
		return "SERIAL" // PostgreSQL auto-increment
	case TypeUUID:
		return "UUID"
	case TypeUUIDShort:
		return "VARCHAR(21)"
	case TypeJSON:
		return "JSONB"
	case TypeArray, TypeStringArray:
		return "TEXT[]"
	case TypeIntArray:
		return "INTEGER[]"
	case TypeFile, TypeImage, TypeVideo, TypeAudio:
		return "VARCHAR(500)"
	case TypeEnum, TypeSelect:
		return "VARCHAR(100)"
	case TypeMultiSelect:
		return "JSONB"
	case TypeRelation, TypeForeignKey:
		return "UUID"
	case TypeColor:
		return "VARCHAR(7)"
	default:
		return "VARCHAR(255)"
	}
}

// getSQLiteType returns SQLite-specific SQL type
func (dt DataType) getSQLiteType() string {
	switch dt {
	case TypeString, TypeText, TypeEmail, TypeURL, TypePassword, TypeSlug, TypeRichText, TypeMarkdown, TypePhone, TypeCountry, TypeLanguage, TypeCurrency:
		return "TEXT"
	case TypeInt, TypeBigInt:
		return "INTEGER"
	case TypeFloat, TypeDecimal, TypeMoney:
		return "REAL"
	case TypeBool, TypeBoolean:
		return "INTEGER" // SQLite uses INTEGER for boolean
	case TypeDate, TypeDateTime, TypeTimestamp, TypeTime:
		return "TEXT" // SQLite stores dates as text
	case TypeID:
		return "INTEGER PRIMARY KEY AUTOINCREMENT" // SQLite auto-increment
	case TypeUUID:
		return "TEXT"
	case TypeUUIDShort:
		return "TEXT"
	case TypeJSON, TypeArray, TypeStringArray, TypeIntArray, TypeMultiSelect:
		return "TEXT" // JSON as text in SQLite
	case TypeFile, TypeImage, TypeVideo, TypeAudio:
		return "TEXT"
	case TypeEnum, TypeSelect:
		return "TEXT"
	case TypeRelation, TypeForeignKey:
		return "TEXT" // UUID as text
	case TypeColor:
		return "TEXT"
	default:
		return "TEXT"
	}
}

// GetGoType returns the corresponding Go type for the data type
func (dt DataType) GetGoType() string {
	switch dt {
	case TypeString, TypeText, TypeEmail, TypeURL, TypePassword, TypeSlug, TypeRichText, TypeMarkdown, TypePhone, TypeCountry, TypeLanguage, TypeCurrency, TypeColor:
		return "string"
	case TypeInt:
		return "int"
	case TypeBigInt:
		return "int64"
	case TypeFloat:
		return "float64"
	case TypeDecimal, TypeMoney:
		return "float64"
	case TypeBool, TypeBoolean:
		return "bool"
	case TypeDate, TypeDateTime, TypeTimestamp, TypeTime:
		return "time.Time"
	case TypeID:
		return "int64" // Auto-increment integer
	case TypeUUID:
		return "string"
	case TypeUUIDShort:
		return "string"
	case TypeJSON, TypeArray, TypeStringArray, TypeIntArray, TypeMultiSelect:
		return "interface{}"
	case TypeFile, TypeImage, TypeVideo, TypeAudio:
		return "string"
	case TypeEnum, TypeSelect:
		return "string"
	case TypeRelation, TypeForeignKey:
		return "string"
	default:
		return "string"
	}
}

// Validate checks if a value is valid for this data type
func (dt DataType) Validate(value interface{}) error {
	if value == nil {
		return nil // Null values are handled by required validation
	}

	switch dt {
	case TypeString, TypeText, TypeSlug, TypeRichText, TypeMarkdown, TypePhone, TypeCountry, TypeLanguage, TypeCurrency:
		if _, ok := value.(string); !ok {
			return fmt.Errorf("value must be a string")
		}
	case TypeEmail:
		if str, ok := value.(string); ok {
			// Basic email validation (more detailed validation in validators package)
			if len(str) == 0 || len(str) > 255 {
				return fmt.Errorf("email must be between 1 and 255 characters")
			}
		} else {
			return fmt.Errorf("email must be a string")
		}
	case TypeURL:
		if str, ok := value.(string); ok {
			if len(str) > 2048 {
				return fmt.Errorf("URL too long (max 2048 characters)")
			}
		} else {
			return fmt.Errorf("URL must be a string")
		}
	case TypeInt:
		switch value.(type) {
		case int, int32, int64:
			// Valid
		default:
			return fmt.Errorf("value must be an integer")
		}
	case TypeFloat, TypeDecimal, TypeMoney:
		switch value.(type) {
		case float32, float64:
			// Valid
		default:
			return fmt.Errorf("value must be a number")
		}
	case TypeBool, TypeBoolean:
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("value must be a boolean")
		}
	case TypeID:
		switch v := value.(type) {
		case int, int32, int64:
			if num := int64(0); v != nil {
				switch val := value.(type) {
				case int:
					num = int64(val)
				case int32:
					num = int64(val)
				case int64:
					num = val
				}
				if num <= 0 {
					return fmt.Errorf("ID must be a positive integer")
				}
			}
		default:
			return fmt.Errorf("ID must be an integer")
		}
	case TypeUUID:
		if str, ok := value.(string); ok {
			if len(str) != 36 {
				return fmt.Errorf("UUID must be 36 characters long")
			}
		} else {
			return fmt.Errorf("UUID must be a string")
		}
	case TypeUUIDShort:
		if str, ok := value.(string); ok {
			if len(str) < 8 || len(str) > 25 {
				return fmt.Errorf("short UUID must be between 8 and 25 characters long")
			}
		} else {
			return fmt.Errorf("short UUID must be a string")
		}
	case TypeColor:
		if str, ok := value.(string); ok {
			if len(str) != 7 || str[0] != '#' {
				return fmt.Errorf("color must be in #RRGGBB format")
			}
		} else {
			return fmt.Errorf("color must be a string")
		}
	}

	return nil
}
