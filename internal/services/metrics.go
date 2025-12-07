package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"gymnastics-go-server/internal/config"
)

// MetricsService handles communication with the metrics server
type MetricsService struct {
	baseURL    string
	httpClient *http.Client
	dbService  DatabaseServiceInterface // MongoDB service interface
}

// MetricsRequest represents a request to the metrics server
type MetricsRequest struct {
	Frames []FrameData `json:"frames"`
}

// FrameData represents a frame with classification for metrics calculation
type FrameData struct {
	FrameNumber  int    `json:"frame_number"`
	Technique    string `json:"technique"`
	ImageBase64  string `json:"image_base64,omitempty"`
	VideoFilename string `json:"video_filename,omitempty"` // Optional: used to extract technique if technique is "unknown"
}

// MetricsResponse represents the response from the metrics server
type MetricsResponse struct {
	FrameNumber          int                      `json:"frame_number"`
	Technique            string                   `json:"technique"`
	Metrics              map[string]interface{}   `json:"metrics"`
	RelevantMetrics      []string                 `json:"relevant_metrics"`
	Keypoints            []map[string]interface{} `json:"keypoints,omitempty"`
	OverlayImageBase64   string                   `json:"overlay_image_base64,omitempty"`
	Instances            []map[string]interface{} `json:"instances,omitempty"`
	PrimaryInstanceIndex int                      `json:"primary_instance_index,omitempty"`
}

// NewMetricsService creates a new metrics service
func NewMetricsService(cfg *config.Config) *MetricsService {
	// Priority: METRICS_SERVER_URL env var > ANALYTICS_SERVICE_URL env var > config > default local
	baseURL := os.Getenv("METRICS_SERVER_URL")
	if baseURL == "" {
		baseURL = os.Getenv("ANALYTICS_SERVICE_URL")
	}
	if baseURL == "" {
		baseURL = cfg.AnalyticsServiceURL
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8100" // Default to local HRNet server
	}

	// Remove trailing slash
	if len(baseURL) > 0 && baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}

	service := &MetricsService{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 300 * time.Second, // 5 minutes for video processing
		},
	}

	log.Printf("📊 Metrics service initialized (url: %s)", baseURL)
	return service
}

// SetDatabaseService sets the database service for saving results
func (ms *MetricsService) SetDatabaseService(dbService DatabaseServiceInterface) {
	ms.dbService = dbService
	log.Println("✅ Database service connected to metrics service")
}

// AnalyzeFrames sends frames with classifications to the metrics server
// Uses batching to avoid buffer overflow issues with large frame counts
func (ms *MetricsService) AnalyzeFrames(framePaths []string, classifications []string, videoFilename string) ([]MetricsResponse, error) {
	if len(framePaths) != len(classifications) {
		return nil, fmt.Errorf("frame paths and classifications must have same length")
	}

	if len(framePaths) == 0 {
		return nil, fmt.Errorf("no frames to analyze")
	}

	// Batch size: 30 frames per request to avoid buffer overflow
	// Testing showed: 10-50 frames work, 146 frames causes "No buffer space available"
	const batchSize = 30
	url := fmt.Sprintf("%s/metrics/analyze", ms.baseURL)
	
	log.Printf("📊 Processing %d frames in batches of %d", len(framePaths), batchSize)

	allResults := make([]MetricsResponse, 0, len(framePaths))
	
	// Process frames in batches
	for batchStart := 0; batchStart < len(framePaths); batchStart += batchSize {
		batchEnd := batchStart + batchSize
		if batchEnd > len(framePaths) {
			batchEnd = len(framePaths)
		}
		
		batchFrames := framePaths[batchStart:batchEnd]
		batchClassifications := classifications[batchStart:batchEnd]
		
		log.Printf("📦 Processing batch: frames %d-%d (%d frames)", batchStart, batchEnd-1, len(batchFrames))

		// Prepare frames with base64-encoded images
		frames := make([]FrameData, 0, len(batchFrames))

		for i, framePath := range batchFrames {
			// Read frame and encode as base64
			imageData, err := os.ReadFile(framePath)
			if err != nil {
				log.Printf("⚠️  Failed to read frame %s: %v", framePath, err)
				continue
			}

			// Encode to base64
			imageBase64 := base64.StdEncoding.EncodeToString(imageData)

			frames = append(frames, FrameData{
				FrameNumber:   batchStart + i, // Use original frame number
				Technique:    batchClassifications[i],
				ImageBase64:  "data:image/jpeg;base64," + imageBase64,
				VideoFilename: videoFilename, // Pass video filename for technique extraction
			})
		}

		if len(frames) == 0 {
			log.Printf("⚠️  Batch %d-%d had no valid frames, skipping", batchStart, batchEnd-1)
			continue
		}

		// Create request for this batch
		request := MetricsRequest{
			Frames: frames,
		}

		jsonData, err := json.Marshal(request)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal batch request: %w", err)
		}

		// Send batch to metrics server with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second) // 5 minute timeout per batch
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create batch request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := ms.httpClient.Do(req)
		if err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return nil, fmt.Errorf("metrics server request timeout after 5 minutes for batch %d-%d", batchStart, batchEnd-1)
			}
			return nil, fmt.Errorf("failed to call metrics server for batch %d-%d: %w", batchStart, batchEnd-1, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("metrics server returned error %d for batch %d-%d: %s", resp.StatusCode, batchStart, batchEnd-1, string(body))
		}

		// Parse response
		var batchResults []MetricsResponse
		if err := json.NewDecoder(resp.Body).Decode(&batchResults); err != nil {
			return nil, fmt.Errorf("failed to decode batch response: %w", err)
		}

		allResults = append(allResults, batchResults...)
		log.Printf("✅ Batch %d-%d: received metrics for %d frames", batchStart, batchEnd-1, len(batchResults))
	}

	log.Printf("✅ Received metrics for %d total frames (processed in %d batches)", len(allResults), (len(framePaths)+batchSize-1)/batchSize)

	// Save to MongoDB if database service is available
	if ms.dbService != nil {
		go func() {
			// Convert results to interface slice for MongoDB
			metricsInterface := make([]interface{}, len(allResults))
			for i, r := range allResults {
				metricsInterface[i] = map[string]interface{}{
					"frame_number":           r.FrameNumber,
					"technique":              r.Technique,
					"metrics":                r.Metrics,
					"relevant_metrics":       r.RelevantMetrics,
					"keypoints":              r.Keypoints,
					"overlay_image_base64":   r.OverlayImageBase64,
					"instances":              r.Instances,
					"primary_instance_index": r.PrimaryInstanceIndex,
				}
			}

			// Try to determine session ID from frame paths or classifications
			// For now, we'll use a placeholder - this should be passed from the caller
			// TODO: Pass sessionID from classification job metadata
			sessionID := "auto_save_" + fmt.Sprintf("%d", time.Now().Unix())

			if err := ms.dbService.SaveMetricsResults(sessionID, metricsInterface); err != nil {
				log.Printf("⚠️ Failed to save metrics to MongoDB: %v", err)
			}
		}()
	}

	return allResults, nil
}

// AnalyzeFramesWithSession saves results to a specific session
func (ms *MetricsService) AnalyzeFramesWithSession(framePaths []string, classifications []string, sessionID string, videoFilename string) ([]MetricsResponse, error) {
	results, err := ms.AnalyzeFrames(framePaths, classifications, videoFilename)
	if err != nil {
		return nil, err
	}

	// Save to MongoDB with specific session ID
	if ms.dbService != nil && sessionID != "" {
		metricsInterface := make([]interface{}, len(results))
		for i, r := range results {
			metricsInterface[i] = map[string]interface{}{
				"frame_number":           r.FrameNumber,
				"technique":              r.Technique,
				"metrics":                r.Metrics,
				"relevant_metrics":       r.RelevantMetrics,
				"keypoints":              r.Keypoints,
				"overlay_image_base64":   r.OverlayImageBase64,
				"instances":              r.Instances,
				"primary_instance_index": r.PrimaryInstanceIndex,
			}
		}

		if err := ms.dbService.SaveMetricsResults(sessionID, metricsInterface); err != nil {
			log.Printf("⚠️ Failed to save metrics to MongoDB session %s: %v", sessionID, err)
		} else {
			log.Printf("💾 Metrics results saved to MongoDB session: %s", sessionID)
		}
	}

	return results, nil
}

// HealthCheck checks if the metrics server is available
func (ms *MetricsService) HealthCheck() error {
	url := fmt.Sprintf("%s/health", ms.baseURL)
	resp, err := ms.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("metrics server health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("metrics server returned status %d", resp.StatusCode)
	}

	return nil
}

// GetMetricsForFrame gets metrics for a single frame
func (ms *MetricsService) GetMetricsForFrame(framePath string, technique string, frameNumber int, fps float64) (*MetricsResponse, error) {
	// Read frame and encode as base64
	imageData, err := os.ReadFile(framePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read frame: %w", err)
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	// Create request
	request := MetricsRequest{
		Frames: []FrameData{
			{
				FrameNumber: frameNumber,
				Technique:   technique,
				ImageBase64: "data:image/jpeg;base64," + imageBase64,
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send to metrics server
	url := fmt.Sprintf("%s/metrics/analyze", ms.baseURL)
	resp, err := ms.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to call metrics server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("metrics server returned error %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var results []MetricsResponse
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no results returned from metrics server")
	}

	return &results[0], nil
}
