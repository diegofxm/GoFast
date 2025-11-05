package config

import (
	"bufio"
	"fmt"
	"mime/multipart"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Validator represents a validation function
type Validator func(string) bool

// ValidationRule represents a validation rule with error message
type ValidationRule struct {
	Validator Validator
	ErrorMsg  string
}

// Common validators
var (
	EmailValidator = ValidationRule{
		Validator: isValidEmail,
		ErrorMsg:  "Please enter a valid email address",
	}
	
	PasswordValidator = ValidationRule{
		Validator: isValidPassword,
		ErrorMsg:  "Password must be at least 6 characters long",
	}
	
	DatabaseNameValidator = ValidationRule{
		Validator: func(s string) bool {
			if s == "" {
				s = "gofast_db" // Default value
			}
			return len(s) > 0 && len(s) <= 64
		},
		ErrorMsg: "Database name must be 1-64 characters",
	}
	
	UserNameValidator = ValidationRule{
		Validator: func(s string) bool {
			if s == "" {
				s = "root" // Default for MySQL
			}
			return len(s) > 0
		},
		ErrorMsg: "Database user cannot be empty",
	}
	
	PostgresUserNameValidator = ValidationRule{
		Validator: func(s string) bool {
			if s == "" {
				s = "postgres" // Default for PostgreSQL
			}
			return len(s) > 0
		},
		ErrorMsg: "Database user cannot be empty",
	}
)

// PromptWithValidation prompts user input with validation
func PromptWithValidation(reader *bufio.Reader, prompt string, rule ValidationRule) string {
	for {
		fmt.Print(prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			continue
		}
		input = strings.TrimSpace(input)
		if rule.Validator(input) {
			return input
		}
		fmt.Printf("Error: %s\n", rule.ErrorMsg)
	}
}

// PromptWithDefault prompts with a default value and optional validation
func PromptWithDefault(reader *bufio.Reader, prompt, defaultValue string, rule *ValidationRule) string {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		return defaultValue
	}
	
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultValue
	}
	
	if rule != nil && !rule.Validator(input) {
		fmt.Printf("Invalid input, using default: %s\n", defaultValue)
		return defaultValue
	}
	
	return input
}

// ValidateHost validates host input with fallback
func ValidateHost(reader *bufio.Reader, prompt, defaultHost string) string {
	input := PromptWithDefault(reader, prompt, defaultHost, nil)
	if input != defaultHost && !isValidHost(input) {
		fmt.Printf("Invalid host format. Using default: %s\n", defaultHost)
		return defaultHost
	}
	return input
}

// ValidatePort validates port input with fallback
func ValidatePort(reader *bufio.Reader, prompt string, defaultPort int) int {
	fmt.Print(prompt)
	portStr, err := reader.ReadString('\n')
	if err != nil {
		return defaultPort
	}
	
	portStr = strings.TrimSpace(portStr)
	if portStr == "" {
		return defaultPort
	}
	
	if port, err := strconv.Atoi(portStr); err == nil && isValidPort(port) {
		return port
	}
	
	fmt.Printf("Invalid port. Using default: %d\n", defaultPort)
	return defaultPort
}

// Validation helper functions
func isValidEmail(email string) bool {
	if email == "" {
		email = "admin@gofast.dev" // Default value
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func isValidHost(host string) bool {
	// Check if it's a valid IP or hostname
	if net.ParseIP(host) != nil {
		return true
	}
	// Check if it's a valid hostname
	if len(host) > 0 && len(host) <= 253 {
		hostnameRegex := regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)
		return hostnameRegex.MatchString(host)
	}
	return false
}

func isValidPort(port int) bool {
	return port > 0 && port <= 65535
}

func isValidPassword(password string) bool {
	if password == "" {
		password = "admin123" // Default value
	}
	return len(password) >= 6
}

// ===== FILE VALIDATION FUNCTIONS =====

// ValidateFileSize validates file size against maximum allowed
func ValidateFileSize(size int64, maxSize int64) error {
	if size <= 0 {
		return fmt.Errorf("file is empty")
	}
	if size > maxSize {
		return fmt.Errorf("file size %d bytes exceeds maximum allowed %d bytes", size, maxSize)
	}
	return nil
}

// ValidateFileType validates file MIME type against allowed types
func ValidateFileType(mimeType string, allowedTypes []string) error {
	if mimeType == "" {
		return fmt.Errorf("file type cannot be determined")
	}
	
	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return nil
		}
	}
	
	return fmt.Errorf("file type %s is not allowed", mimeType)
}

// ValidateFileName validates filename for security
func ValidateFileName(filename string) error {
	if filename == "" {
		return fmt.Errorf("filename cannot be empty")
	}
	
	// Check for dangerous characters
	dangerousChars := []string{"..", "/", "\\", "<", ">", ":", "\"", "|", "?", "*"}
	for _, char := range dangerousChars {
		if strings.Contains(filename, char) {
			return fmt.Errorf("filename contains invalid character: %s", char)
		}
	}
	
	// Check filename length
	if len(filename) > 255 {
		return fmt.Errorf("filename too long (max 255 characters)")
	}
	
	return nil
}

// ValidateUploadFile validates a complete file upload
func ValidateUploadFile(file *multipart.FileHeader) error {
	// Validate filename
	if err := ValidateFileName(file.Filename); err != nil {
		return err
	}
	
	// Validate file size (10MB max)
	maxSize := int64(10 * 1024 * 1024)
	if err := ValidateFileSize(file.Size, maxSize); err != nil {
		return err
	}
	
	// Get MIME type from header
	mimeType := file.Header.Get("Content-Type")
	
	// Define allowed file types
	allowedTypes := []string{
		// Images
		"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp", "image/svg+xml",
		// Documents
		"application/pdf", "text/plain", "text/csv",
		"application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		// Videos
		"video/mp4", "video/mpeg", "video/quicktime", "video/webm",
	}
	
	if err := ValidateFileType(mimeType, allowedTypes); err != nil {
		return err
	}
	
	return nil
}

// GetSafeFilename generates a safe filename from the original
func GetSafeFilename(originalName string) string {
	// Get extension
	ext := filepath.Ext(originalName)
	name := strings.TrimSuffix(originalName, ext)
	
	// Replace dangerous characters with underscores
	safeChars := regexp.MustCompile(`[^a-zA-Z0-9\-_.]`)
	safeName := safeChars.ReplaceAllString(name, "_")
	
	// Limit length
	if len(safeName) > 200 {
		safeName = safeName[:200]
	}
	
	return safeName + ext
}
