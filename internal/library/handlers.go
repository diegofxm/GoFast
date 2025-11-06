package library

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/diegofxm/gofast/internal/database"
	"github.com/diegofxm/gofast/internal/middlewares"
	"github.com/diegofxm/gofast/internal/models"
	"github.com/diegofxm/gofast/internal/validators"
)

// LibraryHandler handles all library-related operations
type LibraryHandler struct {
	storage *StorageManager
}

// NewLibraryHandler creates a new library handler
func NewLibraryHandler() *LibraryHandler {
	return &LibraryHandler{
		storage: NewStorageManager(),
	}
}

// ensureMediaTable ensures the media table exists before database operations
func (lh *LibraryHandler) ensureMediaTable() error {
	return database.EnsureMediaTable()
}

// SetupRoutes sets up all library-related routes
func (lh *LibraryHandler) SetupRoutes(app *fiber.App, jwtSecret string) {
	library := app.Group("/api/library")

	// Add basic JWT authentication to library routes
	library.Use(middlewares.RequireAuth(jwtSecret))

	// Core endpoints
	library.Post("/upload", lh.HandleUpload)
	library.Get("/media", lh.HandleListAssets)
	library.Get("/media/:id", lh.HandleGetAsset)
	library.Delete("/media/:id", lh.HandleDeleteAsset)
	library.Get("/serve/:id", lh.HandleServeFile)
	library.Get("/thumbnail/:id", lh.HandleServeThumbnail)

	// Search and filter endpoints
	library.Get("/search", lh.HandleSearchAssets)
	library.Get("/filter", lh.HandleFilterAssets)

	// Batch operations
	library.Post("/batch/delete", lh.HandleBatchDelete)
	library.Post("/batch/move", lh.HandleBatchMove)
}

// HandleUpload handles file upload
func (lh *LibraryHandler) HandleUpload(c *fiber.Ctx) error {
	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "No file provided"})
	}

	// Validate file
	if err := validators.ValidateUploadFile(file); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	// Generate safe filename and paths
	assetID := uuid.New().String()
	safeFilename := validators.GetSafeFilename(file.Filename)

	// Save file using storage manager
	filePath, err := lh.storage.SaveFile(file, assetID, safeFilename)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save file: " + err.Error()})
	}

	// Get MIME type
	mimeType := file.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	// Create asset record
	asset := models.Asset{
		ID:        assetID,
		Filename:  safeFilename,
		FilePath:  filePath,
		FileSize:  file.Size,
		MimeType:  mimeType,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Generate thumbnail for images
	if strings.HasPrefix(mimeType, "image/") {
		thumbnailPath, err := lh.storage.GenerateThumbnail(filePath, assetID)
		if err != nil {
			log.Printf("Failed to generate thumbnail: %v", err)
		} else {
			asset.ThumbnailPath = thumbnailPath
		}
	}

	// Ensure media table exists (create on-demand)
	if err := lh.ensureMediaTable(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize media table: " + err.Error()})
	}

	// Save to database
	db := database.GetDB()
	if err := db.Create(&asset).Error; err != nil {
		// Clean up file if database save fails
		os.Remove(filePath)
		if asset.ThumbnailPath != "" {
			os.Remove(asset.ThumbnailPath)
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save asset metadata: " + err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"id":        asset.ID,
		"filename":  asset.Filename,
		"size":      asset.FileSize,
		"mime_type": asset.MimeType,
		"url":       "/api/library/serve/" + asset.ID,
		"thumbnail": func() string {
			if asset.ThumbnailPath != "" {
				return "/api/library/thumbnail/" + asset.ID
			}
			return ""
		}(),
		"created_at": asset.CreatedAt,
	})
}

// HandleListAssets handles listing assets with pagination
func (lh *LibraryHandler) HandleListAssets(c *fiber.Ctx) error {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Ensure media table exists
	if err := lh.ensureMediaTable(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to initialize media table"})
	}

	// Get assets from database
	db := database.GetDB()
	var assets []models.Asset
	var total int64

	// Count total assets
	db.Model(&models.Asset{}).Count(&total)

	// Get paginated assets
	if err := db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&assets).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch assets"})
	}

	// Format response
	data := make([]fiber.Map, len(assets))
	for i, asset := range assets {
		data[i] = fiber.Map{
			"id":        asset.ID,
			"filename":  asset.Filename,
			"size":      asset.FileSize,
			"mime_type": asset.MimeType,
			"url":       "/api/library/serve/" + asset.ID,
			"thumbnail": func() string {
				if asset.ThumbnailPath != "" {
					return "/api/library/thumbnail/" + asset.ID
				}
				return ""
			}(),
			"created_at": asset.CreatedAt,
		}
	}

	return c.JSON(fiber.Map{
		"data": data,
		"pagination": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// HandleGetAsset handles getting a single asset
func (lh *LibraryHandler) HandleGetAsset(c *fiber.Ctx) error {
	assetID := c.Params("id")
	if assetID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Asset ID is required"})
	}

	// Get asset from database
	db := database.GetDB()
	var asset models.Asset
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch asset"})
	}

	return c.JSON(fiber.Map{
		"id":        asset.ID,
		"filename":  asset.Filename,
		"size":      asset.FileSize,
		"mime_type": asset.MimeType,
		"url":       "/api/library/serve/" + asset.ID,
		"thumbnail": func() string {
			if asset.ThumbnailPath != "" {
				return "/api/library/thumbnail/" + asset.ID
			}
			return ""
		}(),
		"created_at": asset.CreatedAt,
		"updated_at": asset.UpdatedAt,
	})
}

// HandleDeleteAsset handles deleting an asset
func (lh *LibraryHandler) HandleDeleteAsset(c *fiber.Ctx) error {
	assetID := c.Params("id")
	if assetID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Asset ID is required"})
	}

	// Get asset from database
	db := database.GetDB()
	var asset models.Asset
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch asset"})
	}

	// Delete files from storage
	if err := lh.storage.DeleteFile(asset.FilePath); err != nil {
		log.Printf("Failed to delete file %s: %v", asset.FilePath, err)
	}

	if asset.ThumbnailPath != "" {
		if err := lh.storage.DeleteFile(asset.ThumbnailPath); err != nil {
			log.Printf("Failed to delete thumbnail %s: %v", asset.ThumbnailPath, err)
		}
	}

	// Delete from database
	if err := db.Delete(&asset).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete asset"})
	}

	return c.SendStatus(204)
}

// HandleServeFile handles serving files
func (lh *LibraryHandler) HandleServeFile(c *fiber.Ctx) error {
	assetID := c.Params("id")
	if assetID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Asset ID is required"})
	}

	// Get asset from database
	db := database.GetDB()
	var asset models.Asset
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch asset"})
	}

	// Check if file exists
	if _, err := os.Stat(asset.FilePath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{"error": "File not found on disk"})
	}

	// Set appropriate headers
	c.Set("Content-Type", asset.MimeType)
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", asset.Filename))

	// Serve the file
	return c.SendFile(asset.FilePath)
}

// HandleServeThumbnail handles serving thumbnails
func (lh *LibraryHandler) HandleServeThumbnail(c *fiber.Ctx) error {
	assetID := c.Params("id")
	if assetID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Asset ID is required"})
	}

	// Get asset from database
	db := database.GetDB()
	var asset models.Asset
	if err := db.First(&asset, "id = ?", assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Asset not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch asset"})
	}

	// Check if thumbnail exists
	if asset.ThumbnailPath == "" {
		return c.Status(404).JSON(fiber.Map{"error": "Thumbnail not available"})
	}

	if _, err := os.Stat(asset.ThumbnailPath); os.IsNotExist(err) {
		return c.Status(404).JSON(fiber.Map{"error": "Thumbnail not found on disk"})
	}

	// Set appropriate headers
	c.Set("Content-Type", "image/jpeg")
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"thumb_%s\"", asset.Filename))

	// Serve the thumbnail
	return c.SendFile(asset.ThumbnailPath)
}

// HandleSearchAssets handles searching assets
func (lh *LibraryHandler) HandleSearchAssets(c *fiber.Ctx) error {
	query := c.Query("q", "")
	if query == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Search query is required"})
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Search assets
	db := database.GetDB()
	var assets []models.Asset
	var total int64

	searchQuery := "%" + query + "%"

	// Count total matching assets
	db.Model(&models.Asset{}).Where("filename LIKE ?", searchQuery).Count(&total)

	// Get paginated search results
	if err := db.Where("filename LIKE ?", searchQuery).
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&assets).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to search assets"})
	}

	// Format response
	data := make([]fiber.Map, len(assets))
	for i, asset := range assets {
		data[i] = fiber.Map{
			"id":        asset.ID,
			"filename":  asset.Filename,
			"size":      asset.FileSize,
			"mime_type": asset.MimeType,
			"url":       "/api/library/serve/" + asset.ID,
			"thumbnail": func() string {
				if asset.ThumbnailPath != "" {
					return "/api/library/thumbnail/" + asset.ID
				}
				return ""
			}(),
			"created_at": asset.CreatedAt,
		}
	}

	return c.JSON(fiber.Map{
		"data": data,
		"pagination": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
		"query": query,
	})
}

// HandleFilterAssets handles filtering assets by type
func (lh *LibraryHandler) HandleFilterAssets(c *fiber.Ctx) error {
	mimeType := c.Query("type", "")
	if mimeType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Filter type is required"})
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Filter assets
	db := database.GetDB()
	var assets []models.Asset
	var total int64

	filterQuery := mimeType + "%"

	// Count total matching assets
	db.Model(&models.Asset{}).Where("mime_type LIKE ?", filterQuery).Count(&total)

	// Get paginated filter results
	if err := db.Where("mime_type LIKE ?", filterQuery).
		Offset(offset).Limit(limit).
		Order("created_at DESC").
		Find(&assets).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to filter assets"})
	}

	// Format response
	data := make([]fiber.Map, len(assets))
	for i, asset := range assets {
		data[i] = fiber.Map{
			"id":        asset.ID,
			"filename":  asset.Filename,
			"size":      asset.FileSize,
			"mime_type": asset.MimeType,
			"url":       "/api/library/serve/" + asset.ID,
			"thumbnail": func() string {
				if asset.ThumbnailPath != "" {
					return "/api/library/thumbnail/" + asset.ID
				}
				return ""
			}(),
			"created_at": asset.CreatedAt,
		}
	}

	return c.JSON(fiber.Map{
		"data": data,
		"pagination": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + int64(limit) - 1) / int64(limit),
		},
		"filter": mimeType,
	})
}

// HandleBatchDelete handles batch deletion of assets
func (lh *LibraryHandler) HandleBatchDelete(c *fiber.Ctx) error {
	var request struct {
		IDs []string `json:"ids"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if len(request.IDs) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "No asset IDs provided"})
	}

	// Get assets from database
	db := database.GetDB()
	var assets []models.Asset
	if err := db.Where("id IN ?", request.IDs).Find(&assets).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch assets"})
	}

	deleted := 0
	errors := []string{}

	// Delete each asset
	for _, asset := range assets {
		// Delete files from storage
		if err := lh.storage.DeleteFile(asset.FilePath); err != nil {
			errors = append(errors, fmt.Sprintf("Failed to delete file %s: %v", asset.Filename, err))
			continue
		}

		if asset.ThumbnailPath != "" {
			if err := lh.storage.DeleteFile(asset.ThumbnailPath); err != nil {
				log.Printf("Failed to delete thumbnail %s: %v", asset.ThumbnailPath, err)
			}
		}

		// Delete from database
		if err := db.Delete(&asset).Error; err != nil {
			errors = append(errors, fmt.Sprintf("Failed to delete asset %s: %v", asset.Filename, err))
			continue
		}

		deleted++
	}

	response := fiber.Map{
		"deleted": deleted,
		"total":   len(request.IDs),
	}

	if len(errors) > 0 {
		response["errors"] = errors
	}

	return c.JSON(response)
}

// HandleBatchMove handles batch moving of assets (placeholder for future implementation)
func (lh *LibraryHandler) HandleBatchMove(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "Batch move not implemented yet"})
}
