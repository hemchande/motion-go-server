package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gymnastics-go-server/internal/config"
	"gymnastics-go-server/internal/models"
	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	dbService        *services.DatabaseService
	pythonService    *services.PythonService
	cacheService     *services.CacheService
	cloudflareStream *services.CloudflareStreamService
	config           *config.Config
}

func NewVideoHandler(dbService *services.DatabaseService, pythonService *services.PythonService, cacheService *services.CacheService, cloudflareStream *services.CloudflareStreamService, cfg *config.Config) *VideoHandler {
	return &VideoHandler{
		dbService:        dbService,
		pythonService:    pythonService,
		cacheService:     cacheService,
		cloudflareStream: cloudflareStream,
		config:           cfg,
	}
}

// GetVideo streams video content with range support
func (vh *VideoHandler) GetVideo(c *gin.Context) {
	videoFilename := c.Query("video_filename")
	if videoFilename == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "video_filename parameter is required",
		})
		return
	}

	log.Printf("🎬 Requesting video: %s", videoFilename)

	// Priority 1: Try to get Cloudflare Stream URL first
	if vh.cloudflareStream != nil {
		streamURL, err := vh.getCloudflareStreamURL(videoFilename)
		if err == nil && streamURL != "" {
			log.Printf("🌊 Redirecting to Cloudflare Stream: %s", streamURL)
			c.Redirect(http.StatusFound, streamURL)
			return
		}
		log.Printf("⚠️ Cloudflare Stream not available for %s: %v", videoFilename, err)
	}

	// Priority 2: Check local cache
	if vh.cacheService != nil && vh.cacheService.IsCached(videoFilename) {
		cachePath, err := vh.cacheService.GetCachedVideo(videoFilename)
		if err == nil {
			log.Printf("📁 Serving from local cache: %s", videoFilename)
			c.File(cachePath)
			return
		}
	}

	// Try to find session by video filename
	var session *models.Session
	var err error
	if vh.dbService != nil {
		session, err = vh.dbService.GetSessionByVideoFilename(videoFilename)
		if err != nil {
			log.Printf("⚠️ Session lookup failed: %v", err)
		}
	} else {
		log.Printf("⚠️ Database service not available")
	}

	// Check for Range header
	rangeHeader := c.GetHeader("Range")
	start, end := int64(0), int64(0)
	hasRange := false

	if rangeHeader != "" {
		// Parse range header (e.g., "bytes=0-1023")
		parts := strings.Split(rangeHeader, "=")
		if len(parts) == 2 {
			rangeParts := strings.Split(parts[1], "-")
			if len(rangeParts) >= 1 {
				start, _ = strconv.ParseInt(rangeParts[0], 10, 64)
				if len(rangeParts) > 1 && rangeParts[1] != "" {
					end, _ = strconv.ParseInt(rangeParts[1], 10, 64)
				}
				hasRange = true
			}
		}
	}

	// Try GridFS first if session exists
	if session != nil && session.GridFSVideoID != "" {
		log.Printf("🔍 Trying GridFS for video ID: %s", session.GridFSVideoID)

		// Get video info
		videoInfo, err := vh.dbService.GetVideoInfoFromGridFS(session.GridFSVideoID)
		if err != nil {
			log.Printf("❌ Failed to get video info: %v", err)
		} else {
			log.Printf("📊 GridFS video info: %s, %d bytes", videoInfo.Filename, videoInfo.Length)

			// Check if video is too large
			if videoInfo.Length > vh.config.Video.MaxVideoSize {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{
					"error": "Video too large",
					"message": fmt.Sprintf("Video is %.1fMB, maximum size is %.1fMB",
						float64(videoInfo.Length)/1024/1024,
						float64(vh.config.Video.MaxVideoSize)/1024/1024),
					"suggestions": []string{
						"Try downloading the video instead of streaming",
						"Contact administrator for large video support",
					},
				})
				return
			}

			// Handle HEAD request
			if c.Request.Method == "HEAD" {
				c.Header("Content-Length", strconv.FormatInt(videoInfo.Length, 10))
				c.Header("Content-Type", "video/mp4")
				c.Header("Accept-Ranges", "bytes")
				c.Header("Cache-Control", "public, max-age=3600")
				c.Status(http.StatusOK)
				return
			}

			// Handle range request
			if hasRange {
				if end == 0 || end >= videoInfo.Length {
					end = videoInfo.Length - 1
				}
				contentLength := end - start + 1

				log.Printf("📊 Range request: %d-%d (%d bytes)", start, end, contentLength)

				// Stream the requested range
				data, err := vh.dbService.StreamVideoFromGridFS(session.GridFSVideoID, start, end)
				if err != nil {
					log.Printf("❌ Failed to stream video range: %v", err)
				} else {
					c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, videoInfo.Length))
					c.Header("Content-Length", strconv.FormatInt(contentLength, 10))
					c.Header("Content-Type", "video/mp4")
					c.Header("Accept-Ranges", "bytes")
					c.Header("Cache-Control", "public, max-age=3600")
					c.Data(http.StatusPartialContent, "video/mp4", data)
					return
				}
			} else {
				// Stream entire video
				log.Printf("🔄 Streaming entire video from GridFS: %s", videoInfo.Filename)

				data, err := vh.dbService.GetVideoFromGridFS(session.GridFSVideoID)
				if err != nil {
					log.Printf("❌ Failed to get video from GridFS: %v", err)
				} else {
					// Cache the video for future requests
					if vh.cacheService != nil {
						go func() {
							if err := vh.cacheService.CacheVideo(videoFilename, data); err != nil {
								log.Printf("⚠️ Failed to cache video: %v", err)
							}
						}()
					}

					c.Header("Content-Length", strconv.FormatInt(videoInfo.Length, 10))
					c.Header("Content-Type", "video/mp4")
					c.Header("Accept-Ranges", "bytes")
					c.Header("Cache-Control", "public, max-age=3600")
					c.Data(http.StatusOK, "video/mp4", data)
					return
				}
			}
		}
	}

	// Fallback: Try local file serving
	localVideoPath := vh.findLocalVideo(videoFilename)
	if localVideoPath != "" {
		log.Printf("📁 Serving video from local storage: %s", localVideoPath)

		// Get file info
		fileInfo, err := os.Stat(localVideoPath)
		if err != nil {
			log.Printf("❌ Failed to get file info: %v", err)
		} else {
			fileSize := fileInfo.Size()

			// Handle HEAD request
			if c.Request.Method == "HEAD" {
				c.Header("Content-Length", strconv.FormatInt(fileSize, 10))
				c.Header("Content-Type", "video/mp4")
				c.Header("Accept-Ranges", "bytes")
				c.Header("Cache-Control", "public, max-age=3600")
				c.Status(http.StatusOK)
				return
			}

			// Handle range request
			if hasRange {
				if end == 0 || end >= fileSize {
					end = fileSize - 1
				}

				file, err := os.Open(localVideoPath)
				if err != nil {
					log.Printf("❌ Failed to open file: %v", err)
				} else {
					defer file.Close()

					// Seek to start position
					file.Seek(start, 0)

					// Read the requested range
					contentLength := end - start + 1
					buffer := make([]byte, contentLength)
					n, err := file.Read(buffer)
					if err != nil && err != io.EOF {
						log.Printf("❌ Failed to read file: %v", err)
					} else {
						c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
						c.Header("Content-Length", strconv.FormatInt(contentLength, 10))
						c.Header("Content-Type", "video/mp4")
						c.Header("Accept-Ranges", "bytes")
						c.Header("Cache-Control", "public, max-age=3600")
						c.Data(http.StatusPartialContent, "video/mp4", buffer[:n])
						return
					}
				}
			} else {
				// Serve entire file
				c.File(localVideoPath)
				return
			}
		}
	}

	// Return error if video not found
	c.JSON(http.StatusNotFound, gin.H{
		"error":   "Video not found",
		"message": fmt.Sprintf("Video '%s' not found in local storage or database", videoFilename),
		"suggestions": []string{
			"Check if the video has been uploaded and processed",
			"Verify the video filename is correct",
			"Try re-uploading the video",
		},
	})
}

// findLocalVideo searches for video in local directories
func (vh *VideoHandler) findLocalVideo(filename string) string {
	directories := []string{
		vh.config.Video.OutputDir,
		vh.config.Video.ProcessingDir,
	}

	for _, dir := range directories {
		if _, err := os.Stat(dir); err == nil {
			files, err := os.ReadDir(dir)
			if err != nil {
				continue
			}

			for _, file := range files {
				if file.Name() == filename || (strings.Contains(file.Name(), filename) && strings.HasSuffix(file.Name(), ".mp4")) {
					return filepath.Join(dir, file.Name())
				}
			}
		}
	}

	return ""
}

// GetCacheStats returns cache statistics
func (vh *VideoHandler) GetCacheStats(c *gin.Context) {
	if vh.cacheService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cache service not available",
		})
		return
	}

	stats := vh.cacheService.GetCacheStats()
	c.JSON(http.StatusOK, gin.H{
		"success":     true,
		"cache_stats": stats,
	})
}

// ClearCache clears the video cache
func (vh *VideoHandler) ClearCache(c *gin.Context) {
	if vh.cacheService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cache service not available",
		})
		return
	}

	// Get cache directory
	stats := vh.cacheService.GetCacheStats()
	cacheDir := stats["cache_dir"].(string)

	// Remove all files in cache directory
	err := filepath.Walk(cacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return os.Remove(path)
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to clear cache",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache cleared successfully",
	})
}

// UploadVideo handles video upload
func (vh *VideoHandler) UploadVideo(c *gin.Context) {
	// Get form data
	athleteName := c.PostForm("athlete_name")
	event := c.PostForm("event")
	sessionName := c.PostForm("session_name")
	autoAnalyzeStr := c.PostForm("auto_analyze")

	if athleteName == "" {
		athleteName = "Unknown Athlete"
	}
	if event == "" {
		event = "Floor Exercise"
	}
	if sessionName == "" {
		sessionName = fmt.Sprintf("%s - %s", athleteName, event)
	}

	autoAnalyze := autoAnalyzeStr == "true"

	// Get uploaded file
	file, header, err := c.Request.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No video file provided",
		})
		return
	}
	defer file.Close()

	log.Printf("📤 Uploading video: %s", header.Filename)
	log.Printf("👤 Athlete: %s", athleteName)
	log.Printf("🏃 Event: %s", event)
	log.Printf("📝 Session: %s", sessionName)
	log.Printf("🔄 Auto-analyze: %t", autoAnalyze)

	// Read file data
	fileData, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read uploaded file",
		})
		return
	}

	// Upload to GridFS
	metadata := map[string]interface{}{
		"athlete_name":      athleteName,
		"event":             event,
		"session_name":      sessionName,
		"original_filename": header.Filename,
		"upload_timestamp":  time.Now().Format(time.RFC3339),
	}

	videoID, err := vh.dbService.UploadVideoToGridFS(header.Filename, fileData, metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to upload video to database",
		})
		return
	}

	// Create session record
	session := &models.Session{
		UserID:                 "demo_user",
		AthleteName:            athleteName,
		SessionName:            sessionName,
		Event:                  event,
		Date:                   time.Now().Format("2006-01-02"),
		Duration:               "00:00",
		OriginalFilename:       header.Filename,
		ProcessedVideoFilename: header.Filename,
		ProcessedVideoURL:      fmt.Sprintf("http://localhost:%s/getVideo?video_filename=%s", vh.config.Server.Port, header.Filename),
		AnalyticsFilename:      "",
		AnalyticsURL:           "",
		MotionIQ:               0.0,
		ACLRisk:                0.0,
		Precision:              0.0,
		Power:                  0.0,
		TumblingPercentage:     0.0,
		Status:                 "uploaded",
		ProcessingProgress:     0.0,
		TotalFrames:            0,
		FPS:                    0.0,
		HasLandmarks:           false,
		LandmarkConfidence:     0.0,
		Notes:                  fmt.Sprintf("Video uploaded: %s", header.Filename),
		CoachNotes:             "",
		Highlights:             []string{},
		AreasForImprovement:    []string{},
		GridFSVideoID:          videoID,
		GridFSAnalyticsID:      "",
		IsBinaryStored:         true,
		ProcessingStatus:       "uploaded",
	}

	sessionID, err := vh.dbService.CreateSession(session)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create session",
		})
		return
	}

	log.Printf("✅ Session created with ID: %s", sessionID)

	// Auto-analyze if requested
	if autoAnalyze {
		go vh.processVideoAsync(sessionID, header.Filename, athleteName, event, sessionName)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"session_id": sessionID,
		"video_id":   videoID,
		"message": "Video uploaded successfully" + func() string {
			if autoAnalyze {
				return " and analysis started"
			}
			return ""
		}(),
		"timestamp":     time.Now().Format(time.RFC3339),
		"auto_analysis": autoAnalyze,
	})
}

// processVideoAsync processes video in the background
func (vh *VideoHandler) processVideoAsync(sessionID, filename, athleteName, event, sessionName string) {
	log.Printf("🔄 Starting async video processing: %s", filename)

	// Update session status
	vh.dbService.UpdateSession(sessionID, map[string]interface{}{
		"status":            "processing",
		"processing_status": "analyzing",
		"notes":             fmt.Sprintf("Async analysis started: %s", filename),
	})

	// Get video from GridFS
	videoData, err := vh.dbService.GetVideoFromGridFS(sessionID) // This would need to be fixed to get the actual video ID
	if err != nil {
		log.Printf("❌ Failed to get video for processing: %v", err)
		vh.dbService.UpdateSession(sessionID, map[string]interface{}{
			"status":            "failed",
			"processing_status": "failed",
			"notes":             fmt.Sprintf("Failed to get video: %v", err),
		})
		return
	}

	// Save video to temp file
	tempPath := filepath.Join(vh.config.Video.TempDir, fmt.Sprintf("temp_%d_%s", time.Now().Unix(), filename))
	if err := os.WriteFile(tempPath, videoData, 0644); err != nil {
		log.Printf("❌ Failed to save temp video: %v", err)
		return
	}
	defer os.Remove(tempPath)

	// Process video with Python
	outputName := fmt.Sprintf("processed_%s", filename)
	result, err := vh.pythonService.ProcessVideoWithAnalytics(tempPath, outputName)
	if err != nil {
		log.Printf("❌ Video processing failed: %v", err)
		vh.dbService.UpdateSession(sessionID, map[string]interface{}{
			"status":            "failed",
			"processing_status": "failed",
			"notes":             fmt.Sprintf("Processing failed: %v", err),
		})
		return
	}

	if result.Success {
		log.Printf("✅ Video processing completed: %s", filename)

		// Update session with results
		updateData := map[string]interface{}{
			"status":                   "completed",
			"processing_status":        "completed",
			"processed_video_filename": result.OutputVideo,
			"duration":                 result.Duration,
			"total_frames":             result.TotalFrames,
			"fps":                      result.FPS,
			"motion_iq":                result.MotionIQ,
			"acl_risk":                 result.ACLRisk,
			"precision":                result.Precision,
			"power":                    result.Power,
			"tumbling_percentage":      result.TumblingPercentage,
			"has_landmarks":            result.HasLandmarks,
			"landmark_confidence":      result.LandmarkConfidence,
			"highlights":               result.Highlights,
			"areas_for_improvement":    result.AreasForImprovement,
			"notes":                    fmt.Sprintf("Video processed successfully: %s", filename),
		}

		vh.dbService.UpdateSession(sessionID, updateData)
	} else {
		log.Printf("❌ Video processing failed: %s", result.Error)
		vh.dbService.UpdateSession(sessionID, map[string]interface{}{
			"status":            "failed",
			"processing_status": "failed",
			"notes":             fmt.Sprintf("Processing failed: %s", result.Error),
		})
	}
}

// GetSessions returns all sessions
func (vh *VideoHandler) GetSessions(c *gin.Context) {
	if vh.dbService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Database service not available",
		})
		return
	}

	sessions, err := vh.dbService.GetAllSessions()
	if err != nil {
		log.Printf("❌ Failed to get sessions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve sessions",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"sessions": sessions,
		"count":    len(sessions),
	})
}

// GetSession returns a specific session by ID
func (vh *VideoHandler) GetSession(c *gin.Context) {
	sessionID := c.Param("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session_id parameter is required",
		})
		return
	}

	if vh.dbService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Database service not available",
		})
		return
	}

	session, err := vh.dbService.GetSession(sessionID)
	if err != nil {
		log.Printf("❌ Failed to get session: %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Session not found",
		})
		return
	}

	c.JSON(http.StatusOK, session)
}

// GetProcessedVideos returns all processed videos
func (vh *VideoHandler) GetProcessedVideos(c *gin.Context) {
	if vh.dbService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Database service not available",
		})
		return
	}

	videos, err := vh.dbService.GetProcessedVideos()
	if err != nil {
		log.Printf("❌ Failed to get processed videos: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve processed videos",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"processed_videos": videos,
		"count":            len(videos),
	})
}

// GetPerFrameStatistics returns analytics data for a video
func (vh *VideoHandler) GetPerFrameStatistics(c *gin.Context) {
	videoFilename := c.Query("video_filename")
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	if videoFilename == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "video_filename parameter is required",
		})
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	// Find session
	var session *models.Session
	if vh.dbService != nil {
		session, err = vh.dbService.GetSessionByVideoFilename(videoFilename)
		if err != nil {
			log.Printf("⚠️ Session lookup failed: %v", err)
		}
	}

	if session == nil || session.GridFSAnalyticsID == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Analytics not found",
			"message": fmt.Sprintf("No analytics found for video '%s'", videoFilename),
		})
		return
	}

	// Get analytics from GridFS
	analytics, err := vh.dbService.GetAnalyticsFromGridFS(session.GridFSAnalyticsID)
	if err != nil {
		log.Printf("❌ Failed to get analytics: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve analytics",
		})
		return
	}

	// Extract frame data
	frameData := analytics.FrameData
	totalFrames := len(frameData)

	// Apply pagination
	start := offset
	end := offset + limit
	if end > totalFrames {
		end = totalFrames
	}

	var paginatedFrames []models.FrameData
	if start < totalFrames {
		paginatedFrames = frameData[start:end]
	}

	response := gin.H{
		"video_filename":  videoFilename,
		"total_frames":    totalFrames,
		"returned_frames": len(paginatedFrames),
		"frame_data":      paginatedFrames,
		"pagination": gin.H{
			"limit":    limit,
			"offset":   offset,
			"has_more": end < totalFrames,
			"next_offset": func() interface{} {
				if end < totalFrames {
					return end
				}
				return nil
			}(),
		},
	}

	c.JSON(http.StatusOK, response)
}

// UploadVideoToStream uploads a video to Cloudflare Stream
func (vh *VideoHandler) UploadVideoToStream(c *gin.Context) {
	if vh.cloudflareStream == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cloudflare Stream service not available",
		})
		return
	}

	// Parse multipart form
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Failed to parse multipart form",
			"message": err.Error(),
		})
		return
	}

	// Get video file
	files := form.File["video"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No video file provided",
		})
		return
	}

	file := files[0]

	// Get metadata
	athleteName := c.PostForm("athlete_name")
	event := c.PostForm("event")
	description := c.PostForm("description")

	// Save uploaded file temporarily
	tempPath := filepath.Join(vh.config.Video.TempDir, file.Filename)
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to save uploaded file",
			"message": err.Error(),
		})
		return
	}
	defer os.Remove(tempPath) // Clean up temp file

	// Prepare metadata for Cloudflare Stream
	metadata := map[string]interface{}{
		"name": file.Filename,
	}
	if athleteName != "" {
		metadata["athlete_name"] = athleteName
	}
	if event != "" {
		metadata["event"] = event
	}
	if description != "" {
		metadata["description"] = description
	}

	// Upload to Cloudflare Stream
	streamVideo, err := vh.cloudflareStream.UploadVideo(tempPath, metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to upload video to Cloudflare Stream",
			"message": err.Error(),
		})
		return
	}

	// Get streaming URL
	streamURL, err := vh.cloudflareStream.GetVideoStreamURL(streamVideo.ID)
	if err != nil {
		log.Printf("⚠️ Failed to get streaming URL: %v", err)
		streamURL = ""
	}

	// Create a session in the database with Cloudflare Stream ID
	var sessionID string
	if vh.dbService != nil {
		session := &models.Session{
			AthleteName:            athleteName,
			SessionName:            fmt.Sprintf("Cloudflare Stream - %s", file.Filename),
			Event:                  event,
			Date:                   time.Now().Format("2006-01-02"),
			Duration:               fmt.Sprintf("%.1fs", streamVideo.Duration),
			OriginalFilename:       file.Filename,
			ProcessedVideoFilename: file.Filename,
			ProcessedVideoURL:      streamURL,
			Status:                 "uploaded",
			ProcessingStatus:       "completed",
			IsBinaryStored:         false, // Stored in Cloudflare Stream, not GridFS
			Meta: map[string]interface{}{
				"cloudflare_stream_id": streamVideo.ID,
				"cloudflare_uid":       streamVideo.UID,
				"upload_source":        "cloudflare_stream",
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		sessionID, err = vh.dbService.CreateSession(session)
		if err != nil {
			log.Printf("⚠️ Failed to create session: %v", err)
		} else {
			log.Printf("✅ Session created with Cloudflare Stream ID: %s", sessionID)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Video uploaded to Cloudflare Stream successfully",
		"session_id": sessionID,
		"video": gin.H{
			"id":              streamVideo.ID,
			"uid":             streamVideo.UID,
			"filename":        file.Filename,
			"size":            streamVideo.Size,
			"duration":        streamVideo.Duration,
			"ready_to_stream": streamVideo.ReadyToStream,
			"stream_url":      streamURL,
			"thumbnail":       streamVideo.Thumbnail,
			"created":         streamVideo.Created,
		},
	})
}

// GetStreamVideo gets video information from Cloudflare Stream
func (vh *VideoHandler) GetStreamVideo(c *gin.Context) {
	if vh.cloudflareStream == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cloudflare Stream service not available",
		})
		return
	}

	videoID := c.Param("video_id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Video ID is required",
		})
		return
	}

	video, err := vh.cloudflareStream.GetVideo(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Video not found",
			"message": err.Error(),
		})
		return
	}

	// Get streaming URL
	streamURL, err := vh.cloudflareStream.GetVideoStreamURL(videoID)
	if err != nil {
		log.Printf("⚠️ Failed to get streaming URL: %v", err)
		streamURL = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"video": gin.H{
			"id":              video.ID,
			"uid":             video.UID,
			"size":            video.Size,
			"duration":        video.Duration,
			"ready_to_stream": video.ReadyToStream,
			"stream_url":      streamURL,
			"thumbnail":       video.Thumbnail,
			"created":         video.Created,
			"meta":            video.Meta,
		},
	})
}

// ListStreamVideos lists videos from Cloudflare Stream
func (vh *VideoHandler) ListStreamVideos(c *gin.Context) {
	if vh.cloudflareStream == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cloudflare Stream service not available",
		})
		return
	}

	limit := 100
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	videos, err := vh.cloudflareStream.ListVideos(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to list videos",
			"message": err.Error(),
		})
		return
	}

	// Convert to response format
	var videoList []gin.H
	for _, video := range videos {
		streamURL, _ := vh.cloudflareStream.GetVideoStreamURL(video.ID)

		videoList = append(videoList, gin.H{
			"id":              video.ID,
			"uid":             video.UID,
			"size":            video.Size,
			"duration":        video.Duration,
			"ready_to_stream": video.ReadyToStream,
			"stream_url":      streamURL,
			"thumbnail":       video.Thumbnail,
			"created":         video.Created,
			"meta":            video.Meta,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"videos":  videoList,
		"count":   len(videoList),
	})
}

// getCloudflareStreamURL attempts to find a Cloudflare Stream URL for the given video filename
func (vh *VideoHandler) getCloudflareStreamURL(videoFilename string) (string, error) {
	if vh.cloudflareStream == nil {
		return "", fmt.Errorf("Cloudflare Stream service not available")
	}

	// First, try to find the video in our database to get the Cloudflare Stream ID
	if vh.dbService != nil {
		session, err := vh.dbService.GetSessionByVideoFilename(videoFilename)
		if err == nil && session != nil {
			// Check if session has a Cloudflare Stream ID
			if streamID, ok := session.Meta["cloudflare_stream_id"].(string); ok && streamID != "" {
				streamURL, err := vh.cloudflareStream.GetVideoStreamURL(streamID)
				if err == nil {
					return streamURL, nil
				}
			}
		}
	}

	// If not found in database, try to list videos and find by filename
	videos, err := vh.cloudflareStream.ListVideos(100)
	if err != nil {
		return "", fmt.Errorf("failed to list Cloudflare Stream videos: %w", err)
	}

	// Search for video by filename in metadata
	for _, video := range videos {
		if video.Meta != nil {
			if name, ok := video.Meta["name"].(string); ok && name == videoFilename {
				streamURL, err := vh.cloudflareStream.GetVideoStreamURL(video.ID)
				if err == nil {
					return streamURL, nil
				}
			}
		}
	}

	return "", fmt.Errorf("video not found in Cloudflare Stream")
}

// SyncVideoToCloudflareStream uploads an existing video to Cloudflare Stream
func (vh *VideoHandler) SyncVideoToCloudflareStream(c *gin.Context) {
	videoFilename := c.Query("video_filename")
	if videoFilename == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "video_filename parameter is required",
		})
		return
	}

	if vh.cloudflareStream == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Cloudflare Stream service not available",
		})
		return
	}

	// Find the session
	var session *models.Session
	var err error
	if vh.dbService != nil {
		session, err = vh.dbService.GetSessionByVideoFilename(videoFilename)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Session not found",
				"message": err.Error(),
			})
			return
		}
	}

	// Get video data from GridFS
	var videoData []byte
	if vh.dbService != nil && session != nil && session.GridFSVideoID != "" {
		videoData, err = vh.dbService.GetVideoFromGridFS(session.GridFSVideoID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to get video from GridFS",
				"message": err.Error(),
			})
			return
		}
	} else {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Video not found in GridFS",
		})
		return
	}

	// Save video data to temp file
	tempPath := filepath.Join(vh.config.Video.TempDir, fmt.Sprintf("sync_%d_%s", time.Now().Unix(), videoFilename))
	if err := os.WriteFile(tempPath, videoData, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create temp file",
			"message": err.Error(),
		})
		return
	}
	defer os.Remove(tempPath)

	// Prepare metadata
	metadata := map[string]interface{}{
		"name":         videoFilename,
		"athlete_name": session.AthleteName,
		"event":        session.Event,
		"session_id":   session.ID.Hex(),
		"sync_source":  "gridfs",
	}

	// Upload to Cloudflare Stream
	streamVideo, err := vh.cloudflareStream.UploadVideo(tempPath, metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to upload video to Cloudflare Stream",
			"message": err.Error(),
		})
		return
	}

	// Get streaming URL
	streamURL, err := vh.cloudflareStream.GetVideoStreamURL(streamVideo.ID)
	if err != nil {
		log.Printf("⚠️ Failed to get streaming URL: %v", err)
		streamURL = ""
	}

	// Update session with Cloudflare Stream ID
	if vh.dbService != nil && session != nil {
		updateData := map[string]interface{}{
			"meta.cloudflare_stream_id":  streamVideo.ID,
			"meta.cloudflare_uid":        streamVideo.UID,
			"meta.cloudflare_stream_url": streamURL,
			"meta.sync_timestamp":        time.Now(),
			"processed_video_url":        streamURL,
		}

		err = vh.dbService.UpdateSession(session.ID.Hex(), updateData)
		if err != nil {
			log.Printf("⚠️ Failed to update session: %v", err)
		} else {
			log.Printf("✅ Session updated with Cloudflare Stream ID: %s", streamVideo.ID)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Video synced to Cloudflare Stream successfully",
		"session_id": session.ID.Hex(),
		"video": gin.H{
			"id":              streamVideo.ID,
			"uid":             streamVideo.UID,
			"filename":        videoFilename,
			"size":            streamVideo.Size,
			"duration":        streamVideo.Duration,
			"ready_to_stream": streamVideo.ReadyToStream,
			"stream_url":      streamURL,
			"thumbnail":       streamVideo.Thumbnail,
			"created":         streamVideo.Created,
		},
	})
}
