package api

import (
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/nfnt/resize"

	"github.com/diegofxm/gofast/internal/config"
	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/models"
)

// setupLibraryRoutes sets up all library-related routes
func (s *Server) setupLibraryRoutes() {
	library := s.app.Group("/api/library")

	// Core endpoints
	library.Post("/upload", s.handleUpload)
	library.Get("/assets", s.handleListAssets)
	library.Get("/assets/:id", s.handleGetAsset)
	library.Delete("/assets/:id", s.handleDeleteAsset)

	// File serving endpoints
	files := s.app.Group("/files")
	files.Get("/:id", s.handleServeFile)
	files.Get("/:id/thumb", s.handleServeThumbnail)
}

// handleUpload handles file upload
func (s *Server) handleUpload(c *fiber.Ctx) error {
	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "No file provided"})
	}

	// Validate file
	if err := config.ValidateUploadFile(file); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Generate safe filename and paths
	assetID := uuid.New().String()
	safeFilename := config.GetSafeFilename(file.Filename)
	
	// Create directory structure
	uploadDir := "storage/library/files"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create upload directory"})
	}

	// Save file
	filePath := filepath.Join(uploadDir, assetID+"_"+safeFilename)
	if err := c.SaveFile(file, filePath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save file"})
	}

	// Extract metadata
	metadata := extractMetadata(filePath, file)

	// Create asset record
	asset := models.Asset{
		ID:          assetID,
		Filename:    safeFilename,
		Title:       c.FormValue("title", safeFilename),
		Description: c.FormValue("description", ""),
		FileSize:    file.Size,
		MimeType:    file.Header.Get("Content-Type"),
		FilePath:    filePath,
		Metadata:    metadata,
		RelatedTo:   c.FormValue("related_to", ""),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Generate thumbnail for images
	if asset.IsImage() {
		if err := generateThumbnail(filePath, assetID); err == nil {
			asset.HasThumbnails = true
		}
	}

	// Save to database
	db := database.GetDB()
	if err := db.Create(&asset).Error; err != nil {
		// Clean up file if database save fails
		os.Remove(filePath)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save asset record"})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "File uploaded successfully",
		"asset":   asset,
	})
}

// handleListAssets handles listing assets with filters
func (s *Server) handleListAssets(c *fiber.Ctx) error {
	db := database.GetDB()
	
	// Build query with filters
	query := db.Model(&models.Asset{})
	
	// Filter by type
	if assetType := c.Query("type"); assetType != "" {
		switch assetType {
		case "image":
			query = query.Where("mime_type LIKE 'image/%'")
		case "document":
			query = query.Where("mime_type IN ('application/pdf', 'text/plain', 'text/csv', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document')")
		case "video":
			query = query.Where("mime_type LIKE 'video/%'")
		}
	}
	
	// Filter by search query
	if search := c.Query("q"); search != "" {
		query = query.Where("filename LIKE ? OR title LIKE ? OR description LIKE ?", 
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	
	// Filter by related_to
	if relatedTo := c.Query("related_to"); relatedTo != "" {
		query = query.Where("related_to = ?", relatedTo)
	}
	
	// Pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	offset := (page - 1) * limit
	
	// Get total count
	var total int64
	query.Count(&total)
	
	// Get assets
	var assets []models.Asset
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&assets).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch assets"})
	}
	
	return c.JSON(fiber.Map{
		"assets": assets,
		"pagination": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// handleGetAsset handles getting a specific asset
func (s *Server) handleGetAsset(c *fiber.Ctx) error {
	assetID := c.Params("id")
	
	db := database.GetDB()
	var asset models.Asset
	
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
	}
	
	return c.JSON(fiber.Map{"asset": asset})
}

// handleDeleteAsset handles deleting an asset
func (s *Server) handleDeleteAsset(c *fiber.Ctx) error {
	assetID := c.Params("id")
	
	db := database.GetDB()
	var asset models.Asset
	
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
	}
	
	// Delete file from storage
	if err := os.Remove(asset.FilePath); err != nil {
		// Log error but continue with database deletion
		fmt.Printf("Warning: Failed to delete file %s: %v\n", asset.FilePath, err)
	}
	
	// Delete thumbnail if exists
	if asset.HasThumbnails {
		thumbPath := filepath.Join("storage/library/thumbs", assetID+".jpg")
		os.Remove(thumbPath) // Ignore error
	}
	
	// Delete from database
	if err := db.Delete(&asset).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete asset"})
	}
	
	return c.JSON(fiber.Map{"message": "Asset deleted successfully"})
}

// handleServeFile serves the original file
func (s *Server) handleServeFile(c *fiber.Ctx) error {
	assetID := c.Params("id")
	
	db := database.GetDB()
	var asset models.Asset
	
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
	}
	
	// Check if file exists
	if _, err := os.Stat(asset.FilePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{"error": "File not found on disk"})
	}
	
	// Set appropriate headers
	c.Set("Content-Type", asset.MimeType)
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", asset.Filename))
	
	return c.SendFile(asset.FilePath)
}

// handleServeThumbnail serves thumbnail for images
func (s *Server) handleServeThumbnail(c *fiber.Ctx) error {
	assetID := c.Params("id")
	
	db := database.GetDB()
	var asset models.Asset
	
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
	}
	
	if !asset.HasThumbnails {
		return c.Status(404).JSON(fiber.Map{"error": "No thumbnail available"})
	}
	
	thumbPath := filepath.Join("storage/library/thumbs", assetID+".jpg")
	
	// Check if thumbnail exists
	if _, err := os.Stat(thumbPath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{"error": "Thumbnail not found"})
	}
	
	c.Set("Content-Type", "image/jpeg")
	return c.SendFile(thumbPath)
}

// ===== UTILITY FUNCTIONS =====

// extractMetadata extracts metadata from uploaded file
func extractMetadata(filePath string, fileHeader *multipart.FileHeader) string {
	metadata := make(map[string]interface{})
	
	// Basic metadata
	metadata["original_name"] = fileHeader.Filename
	metadata["upload_time"] = time.Now().Unix()
	
	// Try to extract image dimensions
	if strings.HasPrefix(fileHeader.Header.Get("Content-Type"), "image/") {
		if file, err := os.Open(filePath); err == nil {
			defer file.Close()
			if config, _, err := image.DecodeConfig(file); err == nil {
				metadata["width"] = config.Width
				metadata["height"] = config.Height
			}
		}
	}
	
	// Convert to JSON
	if jsonData, err := json.Marshal(metadata); err == nil {
		return string(jsonData)
	}
	
	return "{}"
}

// generateThumbnail generates a thumbnail for images
func generateThumbnail(filePath, assetID string) error {
	// Create thumbs directory
	thumbDir := "storage/library/thumbs"
	if err := os.MkdirAll(thumbDir, 0755); err != nil {
		return err
	}
	
	// Open original image
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	// Decode image
	img, format, err := image.Decode(file)
	if err != nil {
		return err
	}
	
	// Only process common formats
	if format != "jpeg" && format != "png" {
		return fmt.Errorf("unsupported format: %s", format)
	}
	
	// Resize to thumbnail (300px width, maintain aspect ratio)
	thumbnail := resize.Resize(300, 0, img, resize.Lanczos3)
	
	// Create thumbnail file
	thumbPath := filepath.Join(thumbDir, assetID+".jpg")
	thumbFile, err := os.Create(thumbPath)
	if err != nil {
		return err
	}
	defer thumbFile.Close()
	
	// Save as JPEG
	return jpeg.Encode(thumbFile, thumbnail, &jpeg.Options{Quality: 85})
}
