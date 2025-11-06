package library

import (
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

// StorageManager handles file storage operations
type StorageManager struct {
	baseDir            string
	thumbnailGenerator *ThumbnailGenerator
}

// NewStorageManager creates a new storage manager
func NewStorageManager() *StorageManager {
	return &StorageManager{
		baseDir:            "storage/library/files",
		thumbnailGenerator: NewThumbnailGenerator(),
	}
}

// SaveFile saves an uploaded file to storage
func (sm *StorageManager) SaveFile(file *multipart.FileHeader, assetID, safeFilename string) (string, error) {
	// Create directory structure
	if err := os.MkdirAll(sm.baseDir, 0755); err != nil {
		return "", err
	}

	// Generate file path
	filePath := filepath.Join(sm.baseDir, assetID+"_"+safeFilename)

	// Open uploaded file
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Create destination file
	dst, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	return filePath, nil
}

// DeleteFile deletes a file from storage
func (sm *StorageManager) DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // File doesn't exist, consider it deleted
	}
	
	return os.Remove(filePath)
}

// GenerateThumbnail generates a thumbnail for an image file
func (sm *StorageManager) GenerateThumbnail(originalPath, assetID string) (string, error) {
	return sm.thumbnailGenerator.GenerateThumbnail(originalPath, assetID)
}

// GetFileInfo returns information about a file
func (sm *StorageManager) GetFileInfo(filePath string) (os.FileInfo, error) {
	return os.Stat(filePath)
}

// FileExists checks if a file exists
func (sm *StorageManager) FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

// GetStorageStats returns storage statistics
func (sm *StorageManager) GetStorageStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Calculate total size of files directory
	var totalSize int64
	var fileCount int

	err := filepath.Walk(sm.baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			totalSize += info.Size()
			fileCount++
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	stats["total_size"] = totalSize
	stats["file_count"] = fileCount
	stats["base_directory"] = sm.baseDir
	stats["thumbnail_directory"] = sm.baseDir + "/thumbnails"

	return stats, nil
}

// CleanupOrphanedFiles removes files that don't have corresponding database records
func (sm *StorageManager) CleanupOrphanedFiles(validAssetIDs []string) error {
	// Create a map for quick lookup
	validIDs := make(map[string]bool)
	for _, id := range validAssetIDs {
		validIDs[id] = true
	}

	// Check files directory
	err := filepath.Walk(sm.baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Extract asset ID from filename (format: assetID_filename)
		filename := info.Name()
		if len(filename) > 36 { // UUID length
			assetID := filename[:36]
			if !validIDs[assetID] {
				// File is orphaned, remove it
				os.Remove(path)
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	// Check thumbnails directory using thumbnail generator
	return sm.thumbnailGenerator.CleanupOrphanedThumbnails(validAssetIDs)
}

// MoveFile moves a file from one location to another
func (sm *StorageManager) MoveFile(oldPath, newPath string) error {
	// Create destination directory if it doesn't exist
	destDir := filepath.Dir(newPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	// Move the file
	return os.Rename(oldPath, newPath)
}

// CopyFile copies a file from one location to another
func (sm *StorageManager) CopyFile(srcPath, destPath string) error {
	// Open source file
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()

	// Create destination directory if it doesn't exist
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	// Create destination file
	dest, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer dest.Close()

	// Copy file content
	_, err = io.Copy(dest, src)
	return err
}
