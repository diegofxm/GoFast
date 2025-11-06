package types

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// ValidationType represents different validation types
type ValidationType string

const (
	// Basic validations
	ValidationRequired ValidationType = "required"
	ValidationUnique   ValidationType = "unique"
	
	// String validations
	ValidationEmail     ValidationType = "email"
	ValidationURL       ValidationType = "url"
	ValidationRegex     ValidationType = "regex"
	ValidationMinLength ValidationType = "min_length"
	ValidationMaxLength ValidationType = "max_length"
	ValidationAlpha     ValidationType = "alpha"
	ValidationAlphaNum  ValidationType = "alphanum"
	ValidationSlug      ValidationType = "slug"
	
	// Numeric validations
	ValidationMin      ValidationType = "min"
	ValidationMax      ValidationType = "max"
	ValidationBetween  ValidationType = "between"
	ValidationPositive ValidationType = "positive"
	ValidationNegative ValidationType = "negative"
	ValidationInteger  ValidationType = "integer"
	ValidationDecimal  ValidationType = "decimal"
	
	// Selection validations
	ValidationIn    ValidationType = "in"
	ValidationNotIn ValidationType = "not_in"
	
	// Date validations
	ValidationDate       ValidationType = "date"
	ValidationDateAfter  ValidationType = "date_after"
	ValidationDateBefore ValidationType = "date_before"
	ValidationDateFormat ValidationType = "date_format"
	
	// Array validations
	ValidationMinItems ValidationType = "min_items"
	ValidationMaxItems ValidationType = "max_items"
	
	// File validations
	ValidationFileSize ValidationType = "file_size"
	ValidationFileType ValidationType = "file_type"
	ValidationImage    ValidationType = "image"
	
	// Custom validations
	ValidationCustom ValidationType = "custom"
)

// ValidationRule represents a single validation rule
type ValidationRule struct {
	Type      ValidationType `json:"type"`
	Value     interface{}    `json:"value,omitempty"`
	Message   string         `json:"message,omitempty"`
	Condition string         `json:"condition,omitempty"` // Conditional validation
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

func (ve ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", ve.Field, ve.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "no validation errors"
	}
	
	messages := make([]string, len(ve))
	for i, err := range ve {
		messages[i] = err.Error()
	}
	return strings.Join(messages, "; ")
}

// HasErrors returns true if there are validation errors
func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

// FieldValidator validates field values against rules
type FieldValidator struct {
	field *Field
	rules []ValidationRule
}

// NewFieldValidator creates a new field validator
func NewFieldValidator(field *Field) *FieldValidator {
	validator := &FieldValidator{
		field: field,
		rules: []ValidationRule{},
	}
	
	// Add built-in rules from field configuration
	validator.addBuiltInRules()
	
	return validator
}

// addBuiltInRules adds validation rules based on field configuration
func (fv *FieldValidator) addBuiltInRules() {
	field := fv.field
	
	// Required validation
	if field.Required {
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationRequired,
			Message: fmt.Sprintf("Field '%s' is required", field.Name),
		})
	}
	
	// Unique validation
	if field.Unique {
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationUnique,
			Message: fmt.Sprintf("Field '%s' must be unique", field.Name),
		})
	}
	
	// Type-specific validations
	switch field.Type {
	case TypeEmail:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationEmail,
			Message: fmt.Sprintf("Field '%s' must be a valid email address", field.Name),
		})
		
	case TypeURL:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationURL,
			Message: fmt.Sprintf("Field '%s' must be a valid URL", field.Name),
		})
		
	case TypeSlug:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationSlug,
			Message: fmt.Sprintf("Field '%s' must be a valid slug", field.Name),
		})
		
	case TypeID:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationPositive,
			Message: fmt.Sprintf("Field '%s' must be a positive integer", field.Name),
		})
		
	case TypeUUID:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationRegex,
			Value:   `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
			Message: fmt.Sprintf("Field '%s' must be a valid UUID", field.Name),
		})
		
	case TypeUUIDShort:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationRegex,
			Value:   `^[a-zA-Z0-9_-]{8,25}$`, // Alphanumeric + underscore/dash, 8-25 chars
			Message: fmt.Sprintf("Field '%s' must be a valid short UUID (8-25 alphanumeric characters)", field.Name),
		})
		
	case TypeColor:
		fv.rules = append(fv.rules, ValidationRule{
			Type:    ValidationRegex,
			Value:   `^#[0-9a-fA-F]{6}$`,
			Message: fmt.Sprintf("Field '%s' must be a valid color in #RRGGBB format", field.Name),
		})
	}
	
	// Options-based validations
	if field.Options != nil {
		opts := field.Options
		
		// String length validations
		if opts.MinLength != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMinLength,
				Value:   *opts.MinLength,
				Message: fmt.Sprintf("Field '%s' must be at least %d characters long", field.Name, *opts.MinLength),
			})
		}
		
		if opts.MaxLength != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMaxLength,
				Value:   *opts.MaxLength,
				Message: fmt.Sprintf("Field '%s' must be at most %d characters long", field.Name, *opts.MaxLength),
			})
		}
		
		// Numeric range validations
		if opts.Min != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMin,
				Value:   *opts.Min,
				Message: fmt.Sprintf("Field '%s' must be at least %v", field.Name, *opts.Min),
			})
		}
		
		if opts.Max != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMax,
				Value:   *opts.Max,
				Message: fmt.Sprintf("Field '%s' must be at most %v", field.Name, *opts.Max),
			})
		}
		
		// Enum validations
		if len(opts.Enum) > 0 {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationIn,
				Value:   opts.Enum,
				Message: fmt.Sprintf("Field '%s' must be one of: %s", field.Name, strings.Join(opts.Enum, ", ")),
			})
		}
		
		// Pattern validation
		if opts.Pattern != "" {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationRegex,
				Value:   opts.Pattern,
				Message: fmt.Sprintf("Field '%s' does not match required pattern", field.Name),
			})
		}
		
		// Array validations
		if opts.MinItems != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMinItems,
				Value:   *opts.MinItems,
				Message: fmt.Sprintf("Field '%s' must have at least %d items", field.Name, *opts.MinItems),
			})
		}
		
		if opts.MaxItems != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationMaxItems,
				Value:   *opts.MaxItems,
				Message: fmt.Sprintf("Field '%s' must have at most %d items", field.Name, *opts.MaxItems),
			})
		}
		
		// File validations
		if opts.MaxSize != nil {
			fv.rules = append(fv.rules, ValidationRule{
				Type:    ValidationFileSize,
				Value:   *opts.MaxSize,
				Message: fmt.Sprintf("Field '%s' file size must not exceed %d bytes", field.Name, *opts.MaxSize),
			})
		}
	}
}

// Validate validates a value against all rules
func (fv *FieldValidator) Validate(value interface{}) ValidationErrors {
	var errors ValidationErrors
	
	for _, rule := range fv.rules {
		if err := fv.validateRule(rule, value); err != nil {
			errors = append(errors, *err)
		}
	}
	
	return errors
}

// validateRule validates a single rule
func (fv *FieldValidator) validateRule(rule ValidationRule, value interface{}) *ValidationError {
	switch rule.Type {
	case ValidationRequired:
		if isEmpty(value) {
			return &ValidationError{
				Field:   fv.field.Name,
				Rule:    string(rule.Type),
				Message: rule.Message,
				Value:   value,
			}
		}
		
	case ValidationEmail:
		if str, ok := value.(string); ok && str != "" {
			if !isValidEmail(str) {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationURL:
		if str, ok := value.(string); ok && str != "" {
			if !isValidURL(str) {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationRegex:
		if str, ok := value.(string); ok && str != "" {
			pattern, _ := rule.Value.(string)
			if matched, _ := regexp.MatchString(pattern, str); !matched {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMinLength:
		if str, ok := value.(string); ok {
			minLen, _ := rule.Value.(int)
			if len(str) < minLen {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMaxLength:
		if str, ok := value.(string); ok {
			maxLen, _ := rule.Value.(int)
			if len(str) > maxLen {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMin:
		if num := getNumericValue(value); num != nil {
			min, _ := rule.Value.(float64)
			if *num < min {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMax:
		if num := getNumericValue(value); num != nil {
			max, _ := rule.Value.(float64)
			if *num > max {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationPositive:
		if num := getNumericValue(value); num != nil {
			if *num <= 0 {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationNegative:
		if num := getNumericValue(value); num != nil {
			if *num >= 0 {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationIn:
		if allowedValues, ok := rule.Value.([]string); ok {
			str := fmt.Sprintf("%v", value)
			found := false
			for _, allowed := range allowedValues {
				if str == allowed {
					found = true
					break
				}
			}
			if !found {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMinItems:
		if arr := getArrayValue(value); arr != nil {
			minItems, _ := rule.Value.(int)
			if len(*arr) < minItems {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
		
	case ValidationMaxItems:
		if arr := getArrayValue(value); arr != nil {
			maxItems, _ := rule.Value.(int)
			if len(*arr) > maxItems {
				return &ValidationError{
					Field:   fv.field.Name,
					Rule:    string(rule.Type),
					Message: rule.Message,
					Value:   value,
				}
			}
		}
	}
	
	return nil
}

// Helper functions

func isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}
	
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	default:
		return reflect.ValueOf(value).IsZero()
	}
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func isValidURL(url string) bool {
	urlRegex := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	return urlRegex.MatchString(url)
}

func getNumericValue(value interface{}) *float64 {
	switch v := value.(type) {
	case int:
		f := float64(v)
		return &f
	case int32:
		f := float64(v)
		return &f
	case int64:
		f := float64(v)
		return &f
	case float32:
		f := float64(v)
		return &f
	case float64:
		return &v
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return &f
		}
	}
	return nil
}

func getArrayValue(value interface{}) *[]interface{} {
	switch v := value.(type) {
	case []interface{}:
		return &v
	case []string:
		arr := make([]interface{}, len(v))
		for i, s := range v {
			arr[i] = s
		}
		return &arr
	case []int:
		arr := make([]interface{}, len(v))
		for i, n := range v {
			arr[i] = n
		}
		return &arr
	}
	return nil
}
