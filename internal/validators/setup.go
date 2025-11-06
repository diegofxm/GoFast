package validators

import (
	"bufio"
	"fmt"
	"net"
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

// Setup validators for interactive configuration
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

// Helper validation functions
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
