package library

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/nfnt/resize"
)

// ThumbnailGenerator handles thumbnail generation for different image types
type ThumbnailGenerator struct {
	thumbnailDir  string
	defaultSize   uint
	quality       int
	supportedExts []string
}

// ThumbnailConfig holds configuration for thumbnail generation
type ThumbnailConfig struct {
	Size    uint   // Thumbnail size (width/height for square thumbnails)
	Quality int    // JPEG quality (1-100)
	Format  string // Output format: "jpeg", "png", "auto"
}

// NewThumbnailGenerator creates a new thumbnail generator
func NewThumbnailGenerator() *ThumbnailGenerator {
	return &ThumbnailGenerator{
		thumbnailDir:  "storage/library/thumbnails",
		defaultSize:   200,
		quality:       85,
		supportedExts: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"},
	}
}

// GenerateThumbnail generates a thumbnail for an image file
func (tg *ThumbnailGenerator) GenerateThumbnail(originalPath, assetID string) (string, error) {
	// Check if file is an image
	if !tg.IsImageFile(originalPath) {
		return "", fmt.Errorf("file is not a supported image format")
	}

	// Create thumbnail directory
	if err := os.MkdirAll(tg.thumbnailDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	// Generate thumbnail with default config
	config := ThumbnailConfig{
		Size:    tg.defaultSize,
		Quality: tg.quality,
		Format:  "jpeg", // Always output as JPEG for consistency
	}

	return tg.GenerateThumbnailWithConfig(originalPath, assetID, config)
}

// GenerateThumbnailWithConfig generates a thumbnail with custom configuration
func (tg *ThumbnailGenerator) GenerateThumbnailWithConfig(originalPath, assetID string, config ThumbnailConfig) (string, error) {
	// Open and decode the original image
	img, format, err := tg.decodeImage(originalPath)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	// Generate thumbnail
	thumbnail := tg.resizeImage(img, config.Size)

	// Determine output format
	outputFormat := config.Format
	if outputFormat == "auto" {
		outputFormat = tg.determineOutputFormat(format)
	}

	// Generate thumbnail path
	thumbnailPath := filepath.Join(tg.thumbnailDir, fmt.Sprintf("%s_thumb.%s", assetID, outputFormat))

	// Save thumbnail
	if err := tg.saveThumbnail(thumbnail, thumbnailPath, outputFormat, config.Quality); err != nil {
		return "", fmt.Errorf("failed to save thumbnail: %w", err)
	}

	return thumbnailPath, nil
}

// GenerateMultipleSizes generates thumbnails in multiple sizes
func (tg *ThumbnailGenerator) GenerateMultipleSizes(originalPath, assetID string, sizes []uint) (map[uint]string, error) {
	if !tg.IsImageFile(originalPath) {
		return nil, fmt.Errorf("file is not a supported image format")
	}

	// Create thumbnail directory
	if err := os.MkdirAll(tg.thumbnailDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create thumbnail directory: %w", err)
	}

	// Open and decode the original image once
	img, _, err := tg.decodeImage(originalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	thumbnails := make(map[uint]string)

	// Generate thumbnail for each size
	for _, size := range sizes {
		thumbnail := tg.resizeImage(img, size)
		thumbnailPath := filepath.Join(tg.thumbnailDir, fmt.Sprintf("%s_thumb_%dx%d.jpg", assetID, size, size))

		if err := tg.saveThumbnail(thumbnail, thumbnailPath, "jpeg", tg.quality); err != nil {
			// Clean up any successfully created thumbnails on error
			for _, path := range thumbnails {
				os.Remove(path)
			}
			return nil, fmt.Errorf("failed to save thumbnail (size %d): %w", size, err)
		}

		thumbnails[size] = thumbnailPath
	}

	return thumbnails, nil
}

// IsImageFile checks if a file is a supported image format
func (tg *ThumbnailGenerator) IsImageFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	
	for _, supportedExt := range tg.supportedExts {
		if ext == supportedExt {
			return true
		}
	}
	
	return false
}

// GetImageDimensions returns the dimensions of an image file
func (tg *ThumbnailGenerator) GetImageDimensions(filePath string) (int, int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0, err
	}

	return config.Width, config.Height, nil
}

// decodeImage opens and decodes an image file
func (tg *ThumbnailGenerator) decodeImage(filePath string) (image.Image, string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	img, format, err := image.Decode(file)
	if err != nil {
		return nil, "", err
	}

	return img, format, nil
}

// resizeImage resizes an image to the specified size maintaining aspect ratio
func (tg *ThumbnailGenerator) resizeImage(img image.Image, size uint) image.Image {
	// Use thumbnail resize which maintains aspect ratio and fits within the size
	return resize.Thumbnail(size, size, img, resize.Lanczos3)
}

// saveThumbnail saves a thumbnail image to disk
func (tg *ThumbnailGenerator) saveThumbnail(img image.Image, path, format string, quality int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	switch format {
	case "jpeg", "jpg":
		return jpeg.Encode(file, img, &jpeg.Options{Quality: quality})
	case "png":
		return png.Encode(file, img)
	case "gif":
		return gif.Encode(file, img, nil)
	default:
		// Default to JPEG
		return jpeg.Encode(file, img, &jpeg.Options{Quality: quality})
	}
}

// determineOutputFormat determines the best output format based on input format
func (tg *ThumbnailGenerator) determineOutputFormat(inputFormat string) string {
	switch inputFormat {
	case "png":
		return "png" // Keep PNG for transparency
	case "gif":
		return "gif" // Keep GIF for animations (though thumbnail will be static)
	default:
		return "jpeg" // Convert everything else to JPEG for smaller file size
	}
}

// DeleteThumbnail deletes a thumbnail file
func (tg *ThumbnailGenerator) DeleteThumbnail(thumbnailPath string) error {
	if thumbnailPath == "" {
		return nil
	}
	
	if _, err := os.Stat(thumbnailPath); os.IsNotExist(err) {
		return nil // File doesn't exist, consider it deleted
	}
	
	return os.Remove(thumbnailPath)
}

// DeleteAllThumbnails deletes all thumbnails for an asset ID
func (tg *ThumbnailGenerator) DeleteAllThumbnails(assetID string) error {
	pattern := filepath.Join(tg.thumbnailDir, assetID+"_thumb*")
	
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}

	for _, match := range matches {
		if err := os.Remove(match); err != nil {
			// Log error but continue with other files
			fmt.Printf("Warning: failed to delete thumbnail %s: %v\n", match, err)
		}
	}

	return nil
}

// GetThumbnailPath returns the path to a thumbnail for an asset
func (tg *ThumbnailGenerator) GetThumbnailPath(assetID string, size uint) string {
	if size == tg.defaultSize {
		return filepath.Join(tg.thumbnailDir, assetID+"_thumb.jpg")
	}
	return filepath.Join(tg.thumbnailDir, fmt.Sprintf("%s_thumb_%dx%d.jpg", assetID, size, size))
}

// ThumbnailExists checks if a thumbnail exists for an asset
func (tg *ThumbnailGenerator) ThumbnailExists(assetID string, size uint) bool {
	path := tg.GetThumbnailPath(assetID, size)
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// GetThumbnailInfo returns information about a thumbnail
func (tg *ThumbnailGenerator) GetThumbnailInfo(thumbnailPath string) (os.FileInfo, error) {
	return os.Stat(thumbnailPath)
}

// CleanupOrphanedThumbnails removes thumbnails that don't have corresponding assets
func (tg *ThumbnailGenerator) CleanupOrphanedThumbnails(validAssetIDs []string) error {
	// Create a map for quick lookup
	validIDs := make(map[string]bool)
	for _, id := range validAssetIDs {
		validIDs[id] = true
	}

	// Walk through thumbnails directory
	return filepath.Walk(tg.thumbnailDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Extract asset ID from thumbnail filename
		filename := info.Name()
		if strings.Contains(filename, "_thumb") {
			// Extract asset ID (first 36 characters for UUID)
			if len(filename) >= 36 {
				assetID := filename[:36]
				if !validIDs[assetID] {
					// Thumbnail is orphaned, remove it
					if err := os.Remove(path); err != nil {
						fmt.Printf("Warning: failed to remove orphaned thumbnail %s: %v\n", path, err)
					}
				}
			}
		}

		return nil
	})
}

// RegenerateThumbnail regenerates a thumbnail for an existing asset
func (tg *ThumbnailGenerator) RegenerateThumbnail(originalPath, assetID string) (string, error) {
	// Delete existing thumbnail first
	if err := tg.DeleteAllThumbnails(assetID); err != nil {
		fmt.Printf("Warning: failed to delete existing thumbnails: %v\n", err)
	}

	// Generate new thumbnail
	return tg.GenerateThumbnail(originalPath, assetID)
}

// GetSupportedFormats returns the list of supported image formats
func (tg *ThumbnailGenerator) GetSupportedFormats() []string {
	return tg.supportedExts
}

// SetThumbnailDirectory sets the directory for storing thumbnails
func (tg *ThumbnailGenerator) SetThumbnailDirectory(dir string) {
	tg.thumbnailDir = dir
}

// SetDefaultSize sets the default thumbnail size
func (tg *ThumbnailGenerator) SetDefaultSize(size uint) {
	tg.defaultSize = size
}

// SetQuality sets the default JPEG quality
func (tg *ThumbnailGenerator) SetQuality(quality int) {
	if quality >= 1 && quality <= 100 {
		tg.quality = quality
	}
}
