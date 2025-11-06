package types

import (
	"encoding/json"
	"fmt"
)

// Field represents a database field/column with full configuration
type Field struct {
	Name         string                 `json:"name"`
	Type         DataType               `json:"type"`
	Primary      bool                   `json:"primary,omitempty"`
	Unique       bool                   `json:"unique,omitempty"`
	Required     bool                   `json:"required,omitempty"`
	Index        bool                   `json:"index,omitempty"`
	Default      interface{}            `json:"default,omitempty"`
	Validations  map[string]interface{} `json:"validations,omitempty"`
	Relation     *RelationConfig        `json:"relation,omitempty"`
	Options      *FieldOptions          `json:"options,omitempty"`
	Description  string                 `json:"description,omitempty"`
	Example      interface{}            `json:"example,omitempty"`
}

// RelationConfig defines relationship configuration
type RelationConfig struct {
	Type     RelationType `json:"type"`              // hasOne, hasMany, belongsTo, manyToMany
	Target   string       `json:"target"`            // Target collection/table name
	Foreign  string       `json:"foreign"`           // Foreign key field name
	Through  string       `json:"through,omitempty"` // Junction table for manyToMany
	OnDelete string       `json:"on_delete,omitempty"` // CASCADE, SET NULL, RESTRICT
	OnUpdate string       `json:"on_update,omitempty"` // CASCADE, SET NULL, RESTRICT
}

// FieldOptions contains additional field configuration
type FieldOptions struct {
	// String options
	MinLength *int `json:"min_length,omitempty"`
	MaxLength *int `json:"max_length,omitempty"`
	Pattern   string `json:"pattern,omitempty"` // Regex pattern
	
	// Numeric options
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	
	// Selection options
	Enum     []string `json:"enum,omitempty"`     // For enum/select types
	Multiple bool     `json:"multiple,omitempty"` // For multiselect
	
	// File options
	MaxSize     *int64   `json:"max_size,omitempty"`     // Max file size in bytes
	AllowedExts []string `json:"allowed_exts,omitempty"` // Allowed file extensions
	MimeTypes   []string `json:"mime_types,omitempty"`   // Allowed MIME types
	
	// Display options
	Label       string `json:"label,omitempty"`       // Display label
	Placeholder string `json:"placeholder,omitempty"` // Input placeholder
	Help        string `json:"help,omitempty"`        // Help text
	Hidden      bool   `json:"hidden,omitempty"`      // Hide from API/forms
	ReadOnly    bool   `json:"readonly,omitempty"`    // Read-only field
	
	// Array options
	ItemType DataType `json:"item_type,omitempty"` // Type of array items
	MinItems *int     `json:"min_items,omitempty"` // Minimum array length
	MaxItems *int     `json:"max_items,omitempty"` // Maximum array length
}

// Collection represents a database table/collection
type Collection struct {
	Name        string   `json:"name"`
	Fields      []Field  `json:"fields"`
	Indexes     []Index  `json:"indexes,omitempty"`
	Constraints []string `json:"constraints,omitempty"`
	Options     *CollectionOptions `json:"options,omitempty"`
	Description string   `json:"description,omitempty"`
}

// Index represents a database index
type Index struct {
	Name   string   `json:"name"`
	Fields []string `json:"fields"`
	Unique bool     `json:"unique,omitempty"`
	Type   string   `json:"type,omitempty"` // btree, hash, gin, etc.
}

// CollectionOptions contains collection-level configuration
type CollectionOptions struct {
	// API options
	Endpoints []string `json:"endpoints,omitempty"` // Enabled endpoints: create, read, update, delete, list
	
	// Security options
	RequireAuth bool     `json:"require_auth,omitempty"` // Require authentication
	Roles       []string `json:"roles,omitempty"`        // Required roles
	
	// Display options
	DisplayField string `json:"display_field,omitempty"` // Field to use for display
	SortField    string `json:"sort_field,omitempty"`    // Default sort field
	SortOrder    string `json:"sort_order,omitempty"`    // asc or desc
	
	// Pagination
	PageSize    *int `json:"page_size,omitempty"`    // Default page size
	MaxPageSize *int `json:"max_page_size,omitempty"` // Maximum allowed page size
	
	// Soft delete
	SoftDelete bool   `json:"soft_delete,omitempty"`      // Enable soft delete
	DeletedAt  string `json:"deleted_at,omitempty"`       // Soft delete field name
	
	// Timestamps
	Timestamps bool   `json:"timestamps,omitempty"`       // Auto-add created_at/updated_at
	CreatedAt  string `json:"created_at,omitempty"`       // Created timestamp field
	UpdatedAt  string `json:"updated_at,omitempty"`       // Updated timestamp field
}

// Validate validates the field configuration
func (f *Field) Validate() error {
	if f.Name == "" {
		return fmt.Errorf("field name is required")
	}
	
	if !IsValidDataType(string(f.Type)) {
		return fmt.Errorf("unsupported data type: %s", f.Type)
	}
	
	// Validate relation configuration
	if f.Relation != nil {
		if err := f.Relation.Validate(); err != nil {
			return fmt.Errorf("invalid relation config for field %s: %w", f.Name, err)
		}
		
		// Relation fields should be of relation or foreign_key type
		if f.Type != TypeRelation && f.Type != TypeForeignKey {
			return fmt.Errorf("field %s has relation config but type is not relation or foreign_key", f.Name)
		}
	}
	
	// Validate options
	if f.Options != nil {
		if err := f.Options.Validate(f.Type); err != nil {
			return fmt.Errorf("invalid options for field %s: %w", f.Name, err)
		}
	}
	
	return nil
}

// Validate validates the relation configuration
func (r *RelationConfig) Validate() error {
	if r.Target == "" {
		return fmt.Errorf("relation target is required")
	}
	
	validTypes := []RelationType{RelationHasOne, RelationHasMany, RelationBelongsTo, RelationManyToMany}
	valid := false
	for _, validType := range validTypes {
		if r.Type == validType {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid relation type: %s", r.Type)
	}
	
	// ManyToMany requires Through table
	if r.Type == RelationManyToMany && r.Through == "" {
		return fmt.Errorf("manyToMany relation requires through table")
	}
	
	return nil
}

// Validate validates field options based on data type
func (o *FieldOptions) Validate(dataType DataType) error {
	switch dataType {
	case TypeString, TypeText, TypeEmail, TypeURL, TypePassword:
		// String validations
		if o.MinLength != nil && *o.MinLength < 0 {
			return fmt.Errorf("min_length cannot be negative")
		}
		if o.MaxLength != nil && *o.MaxLength < 0 {
			return fmt.Errorf("max_length cannot be negative")
		}
		if o.MinLength != nil && o.MaxLength != nil && *o.MinLength > *o.MaxLength {
			return fmt.Errorf("min_length cannot be greater than max_length")
		}
		
	case TypeInt, TypeBigInt, TypeFloat, TypeDecimal, TypeMoney:
		// Numeric validations
		if o.Min != nil && o.Max != nil && *o.Min > *o.Max {
			return fmt.Errorf("min cannot be greater than max")
		}
		
	case TypeEnum, TypeSelect, TypeMultiSelect:
		// Selection validations
		if len(o.Enum) == 0 {
			return fmt.Errorf("enum options are required for enum/select types")
		}
		
	case TypeFile, TypeImage, TypeVideo, TypeAudio:
		// File validations
		if o.MaxSize != nil && *o.MaxSize <= 0 {
			return fmt.Errorf("max_size must be positive")
		}
		
	case TypeArray, TypeStringArray, TypeIntArray:
		// Array validations
		if o.MinItems != nil && *o.MinItems < 0 {
			return fmt.Errorf("min_items cannot be negative")
		}
		if o.MaxItems != nil && *o.MaxItems < 0 {
			return fmt.Errorf("max_items cannot be negative")
		}
		if o.MinItems != nil && o.MaxItems != nil && *o.MinItems > *o.MaxItems {
			return fmt.Errorf("min_items cannot be greater than max_items")
		}
	}
	
	return nil
}

// Validate validates the collection configuration
func (c *Collection) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("collection name is required")
	}
	
	if len(c.Fields) == 0 {
		return fmt.Errorf("collection must have at least one field")
	}
	
	// Check for duplicate field names
	fieldNames := make(map[string]bool)
	primaryCount := 0
	
	for _, field := range c.Fields {
		if fieldNames[field.Name] {
			return fmt.Errorf("duplicate field name: %s", field.Name)
		}
		fieldNames[field.Name] = true
		
		if field.Primary {
			primaryCount++
		}
		
		if err := field.Validate(); err != nil {
			return fmt.Errorf("invalid field %s: %w", field.Name, err)
		}
	}
	
	// Collections should have exactly one primary key
	if primaryCount == 0 {
		return fmt.Errorf("collection must have a primary key field")
	}
	if primaryCount > 1 {
		return fmt.Errorf("collection cannot have multiple primary key fields")
	}
	
	return nil
}

// GetPrimaryKeyField returns the primary key field
func (c *Collection) GetPrimaryKeyField() *Field {
	for _, field := range c.Fields {
		if field.Primary {
			return &field
		}
	}
	return nil
}

// GetFieldByName returns a field by name
func (c *Collection) GetFieldByName(name string) *Field {
	for _, field := range c.Fields {
		if field.Name == name {
			return &field
		}
	}
	return nil
}

// HasField checks if collection has a field with given name
func (c *Collection) HasField(name string) bool {
	return c.GetFieldByName(name) != nil
}

// ToJSON converts collection to JSON string
func (c *Collection) ToJSON() (string, error) {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FromJSON creates collection from JSON string
func FromJSON(jsonStr string) (*Collection, error) {
	var collection Collection
	err := json.Unmarshal([]byte(jsonStr), &collection)
	if err != nil {
		return nil, err
	}
	
	// Validate the collection
	if err := collection.Validate(); err != nil {
		return nil, err
	}
	
	return &collection, nil
}
