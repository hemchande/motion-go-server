package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

// YouTubeHandler handles YouTube video downloads and classification
type YouTubeHandler struct {
	classificationService *services.ClassificationService
	videoProcessor        *services.VideoProcessorService
}

// NewYouTubeHandler creates a new YouTube handler
func NewYouTubeHandler(classificationService *services.ClassificationService, videoProcessor *services.VideoProcessorService) *YouTubeHandler {
	return &YouTubeHandler{
		classificationService: classificationService,
		videoProcessor:        videoProcessor,
	}
}

// ClassifyYouTubeVideo handles POST /api/v1/classify/youtube
func (h *YouTubeHandler) ClassifyYouTubeVideo(c *gin.Context) {
	var request struct {
		URL       string  `json:"url" binding:"required"`
		FPS       int     `json:"fps"`
		StartTime float64 `json:"start_time"`
		EndTime   float64 `json:"end_time"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Check if yt-dlp is available
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "yt-dlp not found. Please install it with: pip3 install yt-dlp",
		})
		return
	}

	// Check if ffmpeg is available
	if err := h.videoProcessor.CheckFFmpegAvailable(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Video processing not available: %v", err),
		})
		return
	}

	log.Printf("🌐 YouTube video requested: %s", request.URL)

	// Create temporary file for download
	timestamp := time.Now().UnixNano()
	tempVideoPath := filepath.Join(os.TempDir(), fmt.Sprintf("youtube_%d.mp4", timestamp))

	// Build yt-dlp command
	args := []string{
		"-f", "best[height<=720]", // Limit quality to 720p for faster downloads
		"-o", tempVideoPath,
		request.URL,
	}

	// Add time range if specified
	if request.StartTime > 0 || request.EndTime > 0 {
		startTime := request.StartTime
		endTime := request.EndTime
		if endTime > 0 {
			args = append([]string{
				"--download-sections",
				fmt.Sprintf("*%.1f-%.1f", startTime, endTime),
			}, args...)
		}
	}

	log.Printf("📥 Downloading YouTube video...")

	// Execute yt-dlp
	cmd := exec.Command("yt-dlp", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		os.Remove(tempVideoPath)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   fmt.Sprintf("Failed to download YouTube video: %v", err),
			"details": string(output),
		})
		return
	}

	log.Printf("✅ YouTube video downloaded to: %s", tempVideoPath)

	// Extract frames
	fps := request.FPS
	if fps == 0 {
		fps = 10 // default
	}

	log.Printf("🎬 Extracting frames (fps=%d)", fps)
	extractionResult, err := h.videoProcessor.ExtractFrames(tempVideoPath, fps, 0, 0)
	if err != nil {
		os.Remove(tempVideoPath)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to extract frames: %v", err),
		})
		return
	}

	// Clean up downloaded video
	os.Remove(tempVideoPath)

	log.Printf("✅ Extracted %d frames from YouTube video", extractionResult.TotalFrames)

	// Submit classification job
	jobID, err := h.classificationService.SubmitJob(c.Request.Context(), extractionResult.FramePaths)
	if err != nil {
		// Clean up frames on error
		h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to submit classification job: %v", err),
		})
		return
	}

	log.Printf("📋 Classification job submitted: %s", jobID)

	// Schedule cleanup after job completes
	go func() {
		// Wait for job to complete or timeout
		for i := 0; i < 360; i++ { // Check for 1 hour
			job, err := h.classificationService.GetJob(jobID)
			if err == nil && (job.Status == "completed" || job.Status == "failed") {
				log.Printf("🗑️  Cleaning up frames for YouTube job %s", jobID)
				h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
				return
			}
			time.Sleep(10 * time.Second)
		}
		// Cleanup anyway after timeout
		h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"job_id":             jobID,
		"status":             "pending",
		"frame_count":        extractionResult.TotalFrames,
		"frames_directory":   extractionResult.OutputDir,
		"video_info":         extractionResult.VideoInfo,
		"extraction_time_ms": extractionResult.ExtractionMs,
		"youtube_url":        request.URL,
		"message":            "YouTube video downloaded and processed successfully. Frames extracted and classification job submitted.",
	})
}
