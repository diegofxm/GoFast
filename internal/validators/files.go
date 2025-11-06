package validators

import (
	"fmt"
	"mime/multipart"
	"path/filepath"
	"regexp"
	"strings"
)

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
