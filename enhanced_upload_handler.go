package main

import (
	"fmt"
	"gymnastics-go-server/internal/config"
	"gymnastics-go-server/internal/models"
	"gymnastics-go-server/internal/services"
	"log"
	"time"
)

// EnhancedUploadHandler demonstrates how to integrate Cloudflare Stream with MongoDB
type EnhancedUploadHandler struct {
	dbService        *services.DatabaseService
	cloudflareStream *services.CloudflareStreamService
	config           *config.Config
}

// NewEnhancedUploadHandler creates a new enhanced upload handler
func NewEnhancedUploadHandler(dbService *services.DatabaseService, cloudflareStream *services.CloudflareStreamService, cfg *config.Config) *EnhancedUploadHandler {
	return &EnhancedUploadHandler{
		dbService:        dbService,
		cloudflareStream: cloudflareStream,
		config:           cfg,
	}
}

// UploadVideoWithCloudflareStream uploads a video to Cloudflare Stream and creates a MongoDB session
func (h *EnhancedUploadHandler) UploadVideoWithCloudflareStream(
	videoPath string,
	athleteName string,
	event string,
	sessionName string,
	description string,
) (*models.Session, error) {

	log.Printf("🚀 Starting enhanced upload process...")

	// Step 1: Upload video to Cloudflare Stream
	log.Printf("📤 Uploading video to Cloudflare Stream...")

	metadata := map[string]interface{}{
		"name":          sessionName,
		"athlete_name":  athleteName,
		"event":         event,
		"description":   description,
		"upload_source": "gymnastics_go_server",
	}

	streamVideo, err := h.cloudflareStream.UploadVideo(videoPath, metadata)
	if err != nil {
		return nil, fmt.Errorf("failed to upload video to Cloudflare Stream: %w", err)
	}

	log.Printf("✅ Video uploaded to Cloudflare Stream successfully!")
	log.Printf("📊 Cloudflare UID: %s", streamVideo.UID)
	log.Printf("📊 Video Size: %d bytes", streamVideo.Size)

	// Step 2: Generate streaming URL
	streamURL, err := h.cloudflareStream.GetVideoStreamURL(streamVideo.UID)
	if err != nil {
		log.Printf("⚠️ Failed to generate streaming URL: %v", err)
		streamURL = ""
	}

	// Step 3: Create session in MongoDB with Cloudflare Stream integration
	log.Printf("💾 Creating session in MongoDB...")

	session := &models.Session{
		AthleteName:            athleteName,
		SessionName:            sessionName,
		Event:                  event,
		Date:                   time.Now().Format("2006-01-02"),
		Duration:               fmt.Sprintf("%.1fs", streamVideo.Duration),
		OriginalFilename:       sessionName,
		ProcessedVideoFilename: sessionName,
		ProcessedVideoURL:      streamURL,
		Status:                 "uploaded",
		ProcessingStatus:       "completed",
		IsBinaryStored:         false, // Stored in Cloudflare Stream, not GridFS
		Meta: map[string]interface{}{
			// Cloudflare Stream integration fields
			"cloudflare_stream_id": streamVideo.ID,
			"cloudflare_uid":       streamVideo.UID,
			"upload_source":        "cloudflare_stream",
			"upload_timestamp":     time.Now(),
			"video_size":           streamVideo.Size,
			"video_duration":       streamVideo.Duration,
			"ready_to_stream":      streamVideo.ReadyToStream,
			"stream_url":           streamURL,
			"thumbnail":            streamVideo.Thumbnail,

			// Additional metadata
			"description":         description,
			"cloudflare_created":  streamVideo.Created,
			"cloudflare_modified": streamVideo.Modified,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Step 4: Save session to MongoDB
	sessionID, err := h.dbService.CreateSession(session)
	if err != nil {
		return nil, fmt.Errorf("failed to create session in MongoDB: %w", err)
	}

	log.Printf("✅ Session created in MongoDB successfully!")
	log.Printf("📊 Session ID: %s", sessionID)
	log.Printf("📊 Cloudflare UID: %s", streamVideo.UID)

	// Step 5: Retrieve and return the created session
	retrievedSession, err := h.dbService.GetSession(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve created session: %w", err)
	}

	return retrievedSession, nil
}

// GetVideoStreamURLFromSession retrieves the Cloudflare Stream URL from a MongoDB session
func (h *EnhancedUploadHandler) GetVideoStreamURLFromSession(sessionID string) (string, error) {
	session, err := h.dbService.GetSession(sessionID)
	if err != nil {
		return "", fmt.Errorf("failed to get session: %w", err)
	}

	if session.Meta == nil {
		return "", fmt.Errorf("session has no metadata")
	}

	cloudflareUID, ok := session.Meta["cloudflare_uid"].(string)
	if !ok || cloudflareUID == "" {
		return "", fmt.Errorf("no Cloudflare UID found in session metadata")
	}

	streamURL, err := h.cloudflareStream.GetVideoStreamURL(cloudflareUID)
	if err != nil {
		return "", fmt.Errorf("failed to generate streaming URL: %w", err)
	}

	return streamURL, nil
}

// GetVideoStreamURLFromFilename retrieves the Cloudflare Stream URL from a video filename
func (h *EnhancedUploadHandler) GetVideoStreamURLFromFilename(filename string) (string, error) {
	session, err := h.dbService.GetSessionByVideoFilename(filename)
	if err != nil {
		return "", fmt.Errorf("failed to get session by filename: %w", err)
	}

	if session.Meta == nil {
		return "", fmt.Errorf("session has no metadata")
	}

	cloudflareUID, ok := session.Meta["cloudflare_uid"].(string)
	if !ok || cloudflareUID == "" {
		return "", fmt.Errorf("no Cloudflare UID found in session metadata")
	}

	streamURL, err := h.cloudflareStream.GetVideoStreamURL(cloudflareUID)
	if err != nil {
		return "", fmt.Errorf("failed to generate streaming URL: %w", err)
	}

	return streamURL, nil
}

// ListSessionsWithCloudflareStream lists all sessions that have Cloudflare Stream integration
func (h *EnhancedUploadHandler) ListSessionsWithCloudflareStream() ([]*models.Session, error) {
	allSessions, err := h.dbService.GetAllSessions()
	if err != nil {
		return nil, fmt.Errorf("failed to get all sessions: %w", err)
	}

	var cloudflareSessions []*models.Session
	for _, session := range allSessions {
		if session.Meta != nil {
			if cloudflareUID, ok := session.Meta["cloudflare_uid"].(string); ok && cloudflareUID != "" {
				cloudflareSessions = append(cloudflareSessions, session)
			}
		}
	}

	return cloudflareSessions, nil
}

// TestEnhancedUpload demonstrates the enhanced upload process
func TestEnhancedUpload() {
	fmt.Println("🧪 Testing Enhanced Upload Handler...")

	// Load configuration
	cfg := config.Load()

	// Initialize services
	cloudflareStream := services.NewCloudflareStreamService(cfg)
	if cloudflareStream == nil {
		log.Println("❌ Cloudflare Stream service is nil")
		return
	}

	dbService, err := services.NewDatabaseService(cfg)
	if err != nil {
		log.Printf("❌ Database connection failed: %v", err)
		return
	}
	defer dbService.Close()

	// Create enhanced upload handler
	handler := NewEnhancedUploadHandler(dbService, cloudflareStream, cfg)

	// Test upload
	session, err := handler.UploadVideoWithCloudflareStream(
		"../compact_analytics_pdtyUo5UELk.mp4",
		"Enhanced Test Athlete",
		"Floor Exercise",
		"enhanced_upload_test.mp4",
		"Testing enhanced upload handler with MongoDB + Cloudflare Stream integration",
	)

	if err != nil {
		log.Printf("❌ Enhanced upload failed: %v", err)
		return
	}

	log.Printf("✅ Enhanced upload successful!")
	fmt.Printf("📊 Session ID: %s\n", session.ID.Hex())
	fmt.Printf("📊 Athlete: %s\n", session.AthleteName)
	fmt.Printf("📊 Event: %s\n", session.Event)

	if cloudflareUID, ok := session.Meta["cloudflare_uid"].(string); ok {
		fmt.Printf("📊 Cloudflare UID: %s\n", cloudflareUID)

		// Test getting streaming URL
		streamURL, err := handler.GetVideoStreamURLFromSession(session.ID.Hex())
		if err == nil {
			fmt.Printf("🌊 Stream URL: %s\n", streamURL)
		}
	}

	// Test listing sessions with Cloudflare Stream
	cloudflareSessions, err := handler.ListSessionsWithCloudflareStream()
	if err == nil {
		fmt.Printf("📋 Sessions with Cloudflare Stream: %d\n", len(cloudflareSessions))
	}
}

func main() {
	TestEnhancedUpload()
}












