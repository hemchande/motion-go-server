package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

// ClassificationHandler handles frame classification requests
type ClassificationHandler struct {
	classificationService *services.ClassificationService
	videoProcessor        *services.VideoProcessorService
	metricsService        *services.MetricsService
}

// NewClassificationHandler creates a new classification handler
func NewClassificationHandler(classificationService *services.ClassificationService, videoProcessor *services.VideoProcessorService, metricsService *services.MetricsService) *ClassificationHandler {
	return &ClassificationHandler{
		classificationService: classificationService,
		videoProcessor:        videoProcessor,
		metricsService:        metricsService,
	}
}

// SubmitClassificationJob handles POST /api/v1/classify/submit
func (h *ClassificationHandler) SubmitClassificationJob(c *gin.Context) {
	var request struct {
		FramePaths []string `json:"frame_paths" binding:"required"`
		BatchSize  int      `json:"batch_size"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	if len(request.FramePaths) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "frame_paths cannot be empty",
		})
		return
	}

	// Set default batch size if not provided
	batchSize := request.BatchSize
	if batchSize <= 0 {
		batchSize = 15 // Default optimal batch size
	}

	// Validate frame paths exist
	validPaths := []string{}
	for _, path := range request.FramePaths {
		// You can add file existence check here if needed
		validPaths = append(validPaths, path)
	}

	// Submit job asynchronously
	jobID, err := h.classificationService.SubmitJob(c.Request.Context(), validPaths)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to submit job: %v", err),
		})
		return
	}

	log.Printf("📋 Classification job submitted: %s (%d frames, batch_size=%d)", jobID, len(validPaths), batchSize)

	c.JSON(http.StatusAccepted, gin.H{
		"job_id":      jobID,
		"status":      "pending",
		"frame_count": len(validPaths),
		"batch_size":  batchSize,
		"message":     "Job submitted successfully. Use GET /api/v1/classify/job/{job_id} to check status.",
	})
}

// GetClassificationJob handles GET /api/v1/classify/job/:job_id
func (h *ClassificationHandler) GetClassificationJob(c *gin.Context) {
	jobID := c.Param("job_id")

	job, err := h.classificationService.GetJob(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := gin.H{
		"job_id":     job.JobID,
		"status":     job.Status,
		"created_at": job.CreatedAt,
	}

	if job.Status == "completed" {
		response["result"] = job.Result
		response["completed_at"] = job.CompletedAt
		response["processing_time_ms"] = job.ProcessingTime
	} else if job.Status == "failed" {
		response["error"] = job.Error
	}

	c.JSON(http.StatusOK, response)
}

// ListClassificationJobs handles GET /api/v1/classify/jobs
func (h *ClassificationHandler) ListClassificationJobs(c *gin.Context) {
	jobs := h.classificationService.GetAllJobs()

	// Create summary
	summaries := make([]gin.H, 0, len(jobs))
	for _, job := range jobs {
		summary := gin.H{
			"job_id":      job.JobID,
			"status":      job.Status,
			"frame_count": len(job.FramePaths),
			"created_at":  job.CreatedAt,
		}

		if job.Status == "completed" {
			summary["completed_at"] = job.CompletedAt
			summary["processing_time_ms"] = job.ProcessingTime
			if job.Result != nil {
				summary["classifications_count"] = len(job.Result.FrameMappings)
			}
		} else if job.Status == "failed" {
			summary["error"] = job.Error
		}

		summaries = append(summaries, summary)
	}

	c.JSON(http.StatusOK, gin.H{
		"total_jobs": len(jobs),
		"jobs":       summaries,
	})
}

// GetClassificationMetrics handles GET /api/v1/classify/metrics
func (h *ClassificationHandler) GetClassificationMetrics(c *gin.Context) {
	metrics := h.classificationService.GetMetrics()
	c.JSON(http.StatusOK, metrics)
}

// GetFineGymClasses handles GET /api/v1/classify/classes
func (h *ClassificationHandler) GetFineGymClasses(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"total_classes": len(services.FineGymClasses),
		"classes":       services.FineGymClasses,
	})
}

// ClassifyFramesFromDirectory handles POST /api/v1/classify/directory
func (h *ClassificationHandler) ClassifyFramesFromDirectory(c *gin.Context) {
	var request struct {
		Directory  string `json:"directory" binding:"required"`
		Pattern    string `json:"pattern"` // e.g., "*.png", "*.jpg"
		StartFrame int    `json:"start_frame"`
		EndFrame   int    `json:"end_frame"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Default pattern
	if request.Pattern == "" {
		request.Pattern = "*.png"
	}

	// Find matching files
	pattern := filepath.Join(request.Directory, request.Pattern)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid pattern: %v", err),
		})
		return
	}

	if len(matches) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("No frames found matching pattern: %s", pattern),
		})
		return
	}

	// Filter by frame range if specified
	var filteredFrames []string
	if request.StartFrame > 0 || request.EndFrame > 0 {
		for _, match := range matches {
			// You can add frame number extraction logic here
			// For now, include all matches
			filteredFrames = append(filteredFrames, match)
		}
	} else {
		filteredFrames = matches
	}

	log.Printf("📁 Found %d frames in directory %s", len(filteredFrames), request.Directory)

	// Submit job
	jobID, err := h.classificationService.SubmitJob(c.Request.Context(), filteredFrames)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to submit job: %v", err),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"job_id":      jobID,
		"status":      "pending",
		"frame_count": len(filteredFrames),
		"directory":   request.Directory,
		"message":     "Job submitted successfully. Use GET /api/v1/classify/job/{job_id} to check status.",
	})
}

// ClassifyVideo handles POST /api/v1/classify/video
func (h *ClassificationHandler) ClassifyVideo(c *gin.Context) {
	// Check if ffmpeg is available
	if err := h.videoProcessor.CheckFFmpegAvailable(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Video processing not available: %v", err),
		})
		return
	}

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(500 << 20); err != nil { // 500MB max
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Failed to parse form: %v", err),
		})
		return
	}

	// Get video file
	file, header, err := c.Request.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No video file provided. Use 'video' field in multipart form.",
		})
		return
	}
	defer file.Close()

	// Get optional parameters
	fps := 10 // default
	if fpsStr := c.PostForm("fps"); fpsStr != "" {
		fmt.Sscanf(fpsStr, "%d", &fps)
	}

	var startTime, endTime float64
	if startStr := c.PostForm("start_time"); startStr != "" {
		fmt.Sscanf(startStr, "%f", &startTime)
	}
	if endStr := c.PostForm("end_time"); endStr != "" {
		fmt.Sscanf(endStr, "%f", &endTime)
	}

	autoCleanup := true
	if cleanupStr := c.PostForm("auto_cleanup"); cleanupStr == "false" {
		autoCleanup = false
	}

	log.Printf("📹 Received video upload: %s (%.2f MB)", header.Filename, float64(header.Size)/(1024*1024))

	// Save uploaded file temporarily
	timestamp := time.Now().UnixNano()
	tempVideoPath := filepath.Join(os.TempDir(), fmt.Sprintf("upload_%d_%s", timestamp, header.Filename))
	out, err := os.Create(tempVideoPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to save video: %v", err),
		})
		return
	}

	_, err = out.ReadFrom(file)
	out.Close()
	if err != nil {
		os.Remove(tempVideoPath)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to write video: %v", err),
		})
		return
	}

	log.Printf("💾 Video saved to: %s", tempVideoPath)

	// Extract frames
	log.Printf("🎬 Extracting frames (fps=%d, start=%.2f, end=%.2f)", fps, startTime, endTime)
	extractionResult, err := h.videoProcessor.ExtractFrames(tempVideoPath, fps, startTime, endTime)
	if err != nil {
		os.Remove(tempVideoPath)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to extract frames: %v", err),
		})
		return
	}

	// Clean up video file
	os.Remove(tempVideoPath)

	log.Printf("✅ Extracted %d frames from video", extractionResult.TotalFrames)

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

	// Wait for classification to complete (with timeout)
	log.Printf("⏳ Waiting for classification to complete...")
	maxWaitTime := 10 * time.Minute
	checkInterval := 2 * time.Second
	classStartTime := time.Now()

	var classificationResult *services.ClassificationResult
	var classifications []string

	for time.Since(classStartTime) < maxWaitTime {
		job, err := h.classificationService.GetJob(jobID)
		if err != nil {
			log.Printf("⚠️  Error getting job status: %v", err)
			break
		}

		if job.Status == "completed" && job.Result != nil {
			classificationResult = job.Result
			log.Printf("✅ Classification completed in %.2f seconds", time.Since(classStartTime).Seconds())

			// Extract classifications in frame order
			classifications = make([]string, len(extractionResult.FramePaths))
			for i, framePath := range extractionResult.FramePaths {
				frameName := filepath.Base(framePath)
				if mapping, ok := classificationResult.FrameMappings[frameName]; ok {
					classifications[i] = mapping.Action
				} else {
					classifications[i] = "unknown"
				}
			}
			break
		} else if job.Status == "failed" {
			log.Printf("❌ Classification job failed")
			h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Classification job failed",
			})
			return
		}

		time.Sleep(checkInterval)
	}

	// If classification didn't complete, return job ID for polling
	if classificationResult == nil {
		log.Printf("⏱️  Classification taking longer than expected, returning job ID for polling")
		c.JSON(http.StatusAccepted, gin.H{
			"job_id":           jobID,
			"session_id":       fmt.Sprintf("local_%s", jobID), // Add session_id even when pending
			"status":           "processing",
			"frame_count":      extractionResult.TotalFrames,
			"frames_directory": extractionResult.OutputDir,
			"auto_cleanup":     autoCleanup,
			"mongodb_available": false,
			"message":          "Classification in progress. Use GET /api/v1/classify/job/:job_id to check status.",
		})

		// Schedule cleanup if requested
		if autoCleanup {
			go func() {
				for i := 0; i < 360; i++ {
					job, err := h.classificationService.GetJob(jobID)
					if err == nil && (job.Status == "completed" || job.Status == "failed") {
						log.Printf("🗑️  Cleaning up frames for job %s", jobID)
						h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
						return
					}
					time.Sleep(10 * time.Second)
				}
				h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
			}()
		}
		return
	}

	// Now call metrics server with frames and classifications
	var metricsResults []services.MetricsResponse
	if h.metricsService != nil {
		log.Printf("📊 Calling metrics server for technique-specific metrics...")
		// Use video filename for technique extraction if available
		videoFilename := header.Filename
		metrics, err := h.metricsService.AnalyzeFrames(extractionResult.FramePaths, classifications, videoFilename)
		if err != nil {
			log.Printf("⚠️  Metrics calculation failed: %v", err)
			// Continue without metrics
		} else {
			metricsResults = metrics
			log.Printf("✅ Received metrics for %d frames", len(metricsResults))
		}
	}

	// Combine classification and metrics into single response
	combinedFrames := make([]map[string]interface{}, len(extractionResult.FramePaths))
	for i, framePath := range extractionResult.FramePaths {
		frameName := filepath.Base(framePath)
		frameData := map[string]interface{}{
			"frame_number": i,
			"frame_path":   framePath,
			"frame_name":   frameName,
		}

		// Add classification
		if mapping, ok := classificationResult.FrameMappings[frameName]; ok {
			frameData["classification"] = map[string]interface{}{
				"action":   mapping.Action,
				"class_id": mapping.ClassID,
			}
		}

		// Add metrics if available
		if i < len(metricsResults) && len(metricsResults[i].Metrics) > 0 {
			frameData["metrics"] = metricsResults[i].Metrics
			frameData["relevant_metrics"] = metricsResults[i].RelevantMetrics
		}

		combinedFrames[i] = frameData
	}

	// Schedule cleanup if requested
	if autoCleanup {
		go func() {
			time.Sleep(60 * time.Second) // Give client time to receive response
			log.Printf("🗑️  Cleaning up frames for job %s", jobID)
			h.videoProcessor.CleanupFrames(extractionResult.OutputDir)
		}()
	}

	// Get athlete info from form
	athleteName := c.PostForm("athlete_name")
	if athleteName == "" {
		athleteName = "Unknown Athlete"
	}
	sessionDate := c.PostForm("session_date")
	if sessionDate == "" {
		sessionDate = time.Now().Format("2006-01-02")
	}
	sessionType := c.PostForm("session_type")
	if sessionType == "" {
		sessionType = "Training"
	}

	// Always return combined results to client (with or without MongoDB)
	log.Printf("📤 Returning results with %d frames, %d classifications, %d metrics", 
		len(combinedFrames), len(classifications), len(metricsResults))
	
	response := gin.H{
		"job_id":         jobID,
		"status":         "completed",
		"total_frames":   extractionResult.TotalFrames,
		"frames":         combinedFrames,
		"classification": classificationResult,
		"classifications": classifications,
		"metrics":        metricsResults,
		"athlete_name":   athleteName,
		"video_filename": header.Filename,
		"session_date":   sessionDate,
		"session_type":   sessionType,
		"timestamp":      time.Now().Format(time.RFC3339),
		"mongodb_available": false,
	}
	
	// Add helpful note about MongoDB status
	response["note"] = "✅ Classification and metrics completed. Results returned as JSON. MongoDB unavailable - results not persisted to database."
	
	// Generate a pseudo session_id for client compatibility (even without MongoDB)
	response["session_id"] = fmt.Sprintf("local_%s", jobID)
	
	c.JSON(http.StatusOK, response)
}
