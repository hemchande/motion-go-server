package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// OverlayService handles generation of comprehensive overlay videos
type OverlayService struct {
	pythonScriptPath string
	outputDir        string
	metricsURL       string // HRNet metrics server URL
}

// OverlayRequest contains the information needed to generate an overlay video
type OverlayRequest struct {
	VideoPath            string                 `json:"video_path"`
	SessionID            string                 `json:"session_id"`
	ClassificationResults map[string]interface{} `json:"classification_results"`
	MetricsResults       []interface{}          `json:"metrics_results"`
	InsightsPath         string                 `json:"insights_path"` // Path to agent insights JSON
}

// OverlayResult contains the result of overlay generation
type OverlayResult struct {
	Success      bool   `json:"success"`
	OutputPath   string `json:"output_path"`
	VideoPath    string `json:"video_path"`
	ProcessingMs int64  `json:"processing_ms"`
	Error        string `json:"error,omitempty"`
}

// NewOverlayService creates a new overlay service
func NewOverlayService(pythonScriptPath, outputDir string) *OverlayService {
	if pythonScriptPath == "" {
		// Default to script in project root
		pythonScriptPath = "generate_comprehensive_overlay_api.py"
	}
	if outputDir == "" {
		outputDir = "comprehensive_overlays"
	}

	// Get metrics URL from environment or use default
	metricsURL := os.Getenv("ANALYTICS_SERVICE_URL")
	if metricsURL == "" {
		metricsURL = os.Getenv("METRICS_SERVER_URL")
	}
	if metricsURL == "" {
		metricsURL = "http://127.0.0.1:8100" // Default HRNet metrics server
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Printf("⚠️  Warning: Could not create overlay output dir: %v", err)
	}

	log.Printf("✅ Overlay service initialized")
	log.Printf("   Script: %s", pythonScriptPath)
	log.Printf("   Output: %s", outputDir)
	log.Printf("   Metrics URL: %s", metricsURL)

	return &OverlayService{
		pythonScriptPath: pythonScriptPath,
		outputDir:        outputDir,
		metricsURL:       metricsURL,
	}
}

// GenerateOverlay generates a comprehensive overlay video
// The Python script includes improved pose overlay logic:
// - Retry logic for HRNet failures (up to 2 retries)
// - Fallback pose drawing from keypoints when overlay images are missing
// - Previous frame pose reuse for continuity when HRNet fails
// - Better error handling for shape mismatch errors
func (s *OverlayService) GenerateOverlay(ctx context.Context, request *OverlayRequest) (*OverlayResult, error) {
	startTime := time.Now()

	log.Printf("🎬 Generating comprehensive overlay for session: %s", request.SessionID)

	// Validate inputs
	if request.VideoPath == "" {
		return nil, fmt.Errorf("video_path is required")
	}
	if request.SessionID == "" {
		return nil, fmt.Errorf("session_id is required")
	}

	// Check if video file exists
	if _, err := os.Stat(request.VideoPath); err != nil {
		return nil, fmt.Errorf("video file not found: %s", request.VideoPath)
	}

	// Check if insights file exists
	if request.InsightsPath != "" {
		if _, err := os.Stat(request.InsightsPath); err != nil {
			log.Printf("⚠️  Insights file not found: %s, continuing without insights", request.InsightsPath)
			request.InsightsPath = ""
		}
	}

	// Prepare output path
	videoFilename := filepath.Base(request.VideoPath)
	videoName := videoFilename[:len(videoFilename)-len(filepath.Ext(videoFilename))]
	outputFilename := fmt.Sprintf("COMPREHENSIVE_%s_%s.mp4", videoName, request.SessionID)
	outputPath := filepath.Join(s.outputDir, outputFilename)

	// For now, skip temp JSON file - pass data directly via command line args
	// (Simplifies implementation and avoids file I/O issues)
	// videoFilename is already extracted above
	
	// Call Python script with metrics URL and video filename
	cmd := exec.CommandContext(ctx, "python3", s.pythonScriptPath,
		"--video", request.VideoPath,
		"--session-id", request.SessionID,
		"--output", outputPath,
		"--metrics-url", s.metricsURL,
		"--video-filename", videoFilename)

	// Capture output
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("❌ Overlay generation failed: %v", err)
		log.Printf("   Output: %s", string(output))
		return &OverlayResult{
			Success: false,
			Error:   fmt.Sprintf("Python script failed: %v - %s", err, string(output)),
		}, err
	}

	processingMs := time.Since(startTime).Milliseconds()

	log.Printf("✅ Overlay generated successfully in %dms", processingMs)
	log.Printf("   Output: %s", outputPath)
	log.Printf("   Python output: %s", string(output))

	return &OverlayResult{
		Success:      true,
		OutputPath:   outputPath,
		VideoPath:    outputPath,
		ProcessingMs: processingMs,
	}, nil
}

// GenerateOverlayForSession generates overlay for an existing session
// NOTE: Disabled - not using MongoDB for this deployment
// func (s *OverlayService) GenerateOverlayForSession(ctx context.Context, sessionID string, dbService DatabaseServiceInterface) (*OverlayResult, error) {
// 	return nil, fmt.Errorf("GenerateOverlayForSession not implemented - no database persistence")
// }

// TmpDir returns a temp directory for overlay service
func (s *OverlayService) TmpDir() string {
	tmpDir := filepath.Join(s.outputDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		log.Printf("⚠️  Failed to create tmp dir: %v", err)
	}
	return tmpDir
}

// MakeDirAll is a helper to create directories
func MakeDirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

