package handlers

import (
	"fmt"
	"log"
	"net/http"

	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

// OverlayHandler handles overlay generation requests
type OverlayHandler struct {
	overlayService *services.OverlayService
	dbService      services.DatabaseServiceInterface
}

// NewOverlayHandler creates a new overlay handler
func NewOverlayHandler(overlayService *services.OverlayService, dbService services.DatabaseServiceInterface) *OverlayHandler {
	return &OverlayHandler{
		overlayService: overlayService,
		dbService:      dbService,
	}
}

// GenerateOverlay handles POST /api/v1/overlay/generate
func (h *OverlayHandler) GenerateOverlay(c *gin.Context) {
	var request services.OverlayRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Generate overlay
	result, err := h.overlayService.GenerateOverlay(c.Request.Context(), &request)
	if err != nil {
		log.Printf("❌ Overlay generation failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Overlay generation failed: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GenerateOverlayForSession handles POST /api/v1/overlay/session/:session_id
func (h *OverlayHandler) GenerateOverlayForSession(c *gin.Context) {
	sessionID := c.Param("session_id")

	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session_id is required",
		})
		return
	}

	// NOTE: GenerateOverlayForSession disabled - no MongoDB persistence
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Session-based overlay generation requires MongoDB (not configured)",
		"suggestion": "Use POST /overlay/generate with direct video upload instead",
	})
	return

	// Return immediately (async response)
	c.JSON(http.StatusAccepted, gin.H{
		"status":     "processing",
		"session_id": sessionID,
		"message":    "Overlay generation started. Check back shortly for the result.",
	})
}

// ServeOverlay handles GET /api/v1/overlay/:filename
func (h *OverlayHandler) ServeOverlay(c *gin.Context) {
	filename := c.Param("filename")

	if filename == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "filename is required",
		})
		return
	}

	// Serve the file from comprehensive_overlays directory
	filePath := fmt.Sprintf("comprehensive_overlays/%s", filename)
	
	c.File(filePath)
}

