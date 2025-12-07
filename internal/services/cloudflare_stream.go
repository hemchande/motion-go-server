package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"gymnastics-go-server/internal/config"
)

// CloudflareStreamService handles Cloudflare Stream API operations
type CloudflareStreamService struct {
	config     *config.Config
	httpClient *http.Client
	apiToken   string
	accountID  string
}

// StreamVideo represents a video in Cloudflare Stream
type StreamVideo struct {
	ID                string                 `json:"id"`
	UID               string                 `json:"uid"`
	Thumbnail         string                 `json:"thumbnail"`
	ReadyToStream     bool                   `json:"readyToStream"`
	Status            map[string]interface{} `json:"status"`
	Meta              map[string]interface{} `json:"meta"`
	Created           string                 `json:"created"`
	Modified          string                 `json:"modified"`
	Size              int64                  `json:"size"`
	Duration          float64                `json:"duration"`
	Input             map[string]interface{} `json:"input"`
	Playback          map[string]interface{} `json:"playback"`
	RequireSignedURLs bool                   `json:"requireSignedURLs"`
	AllowedOrigins    []string               `json:"allowedOrigins"`
	Watermark         map[string]interface{} `json:"watermark"`
}

// StreamUploadResponse represents the response from video upload
type StreamUploadResponse struct {
	Result  StreamVideo `json:"result"`
	Success bool        `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Messages []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"messages"`
}

// StreamListResponse represents the response from listing videos
type StreamListResponse struct {
	Result  []StreamVideo `json:"result"`
	Success bool          `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Messages []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"messages"`
	ResultInfo struct {
		Page       int `json:"page"`
		PerPage    int `json:"per_page"`
		Count      int `json:"count"`
		TotalCount int `json:"total_count"`
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

// StreamCopyRequest represents the request to copy a video from URL
type StreamCopyRequest struct {
	URL  string                 `json:"url"`
	Meta map[string]interface{} `json:"meta"`
}

// NewCloudflareStreamService creates a new Cloudflare Stream service
func NewCloudflareStreamService(cfg *config.Config) *CloudflareStreamService {
	apiToken := cfg.CDN.Cloudflare.APIToken
	accountID := cfg.CDN.Cloudflare.AccountID

	log.Printf("🔍 Debug: API Token length: %d", len(apiToken))
	log.Printf("🔍 Debug: Account ID: %s", accountID)
	log.Printf("🔍 Debug: Stream Enabled: %v", cfg.CDN.Cloudflare.StreamEnabled)

	if apiToken == "" || accountID == "" {
		log.Println("⚠️ Cloudflare Stream credentials not configured")
		log.Printf("🔍 Debug: API Token empty: %v, Account ID empty: %v", apiToken == "", accountID == "")
		return nil
	}

	log.Println("✅ Cloudflare Stream service initialized successfully")
	return &CloudflareStreamService{
		config:     cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		apiToken:   apiToken,
		accountID:  accountID,
	}
}

// UploadVideo uploads a video file to Cloudflare Stream
func (cs *CloudflareStreamService) UploadVideo(filePath string, metadata map[string]interface{}) (*StreamVideo, error) {
	if cs == nil {
		return nil, fmt.Errorf("Cloudflare Stream service not initialized")
	}

	// Open the video file
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open video file: %w", err)
	}
	defer file.Close()

	// Create multipart form data
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add the video file
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, fmt.Errorf("failed to copy file data: %w", err)
	}

	// Add metadata if provided
	if metadata != nil {
		metadataJSON, err := json.Marshal(metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal metadata: %w", err)
		}
		writer.WriteField("meta", string(metadataJSON))
	}

	writer.Close()

	// Create the request
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream", cs.accountID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cs.apiToken)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Send the request
	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse the response
	var uploadResp StreamUploadResponse
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !uploadResp.Success {
		return nil, fmt.Errorf("upload failed: %v", uploadResp.Errors)
	}

	log.Printf("✅ Video uploaded to Cloudflare Stream: %s", uploadResp.Result.ID)
	return &uploadResp.Result, nil
}

// CopyVideoFromURL copies a video from a URL to Cloudflare Stream
func (cs *CloudflareStreamService) CopyVideoFromURL(videoURL string, metadata map[string]interface{}) (*StreamVideo, error) {
	if cs == nil {
		return nil, fmt.Errorf("Cloudflare Stream service not initialized")
	}

	// Prepare the request body
	copyReq := StreamCopyRequest{
		URL:  videoURL,
		Meta: metadata,
	}

	reqBody, err := json.Marshal(copyReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create the request
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream/copy", cs.accountID)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cs.apiToken)
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse the response
	var uploadResp StreamUploadResponse
	if err := json.Unmarshal(body, &uploadResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !uploadResp.Success {
		return nil, fmt.Errorf("copy failed: %v", uploadResp.Errors)
	}

	log.Printf("✅ Video copied to Cloudflare Stream: %s", uploadResp.Result.ID)
	return &uploadResp.Result, nil
}

// GetVideo retrieves video information from Cloudflare Stream
func (cs *CloudflareStreamService) GetVideo(videoID string) (*StreamVideo, error) {
	if cs == nil {
		return nil, fmt.Errorf("Cloudflare Stream service not initialized")
	}

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream/%s", cs.accountID, videoID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cs.apiToken)

	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var streamResp StreamUploadResponse
	if err := json.Unmarshal(body, &streamResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !streamResp.Success {
		return nil, fmt.Errorf("get video failed: %v", streamResp.Errors)
	}

	return &streamResp.Result, nil
}

// ListVideos lists videos in Cloudflare Stream
func (cs *CloudflareStreamService) ListVideos(limit int) ([]StreamVideo, error) {
	if cs == nil {
		return nil, fmt.Errorf("Cloudflare Stream service not initialized")
	}

	if limit <= 0 {
		limit = 100
	}

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream?per_page=%d", cs.accountID, limit)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cs.apiToken)

	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var listResp StreamListResponse
	if err := json.Unmarshal(body, &listResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !listResp.Success {
		return nil, fmt.Errorf("list videos failed: %v", listResp.Errors)
	}

	return listResp.Result, nil
}

// GetVideoDownloadURL gets the download URL for a video
func (cs *CloudflareStreamService) GetVideoDownloadURL(videoID string) (string, error) {
	if cs == nil {
		return "", fmt.Errorf("Cloudflare Stream service not initialized")
	}

	video, err := cs.GetVideo(videoID)
	if err != nil {
		return "", err
	}

	// Extract the download URL from the video object
	if playback, ok := video.Playback["hls"].(string); ok {
		return playback, nil
	}

	return "", fmt.Errorf("no download URL found for video %s", videoID)
}

// GetVideoStreamURL gets the streaming URL for a video
func (cs *CloudflareStreamService) GetVideoStreamURL(videoID string) (string, error) {
	if cs == nil {
		return "", fmt.Errorf("Cloudflare Stream service not initialized")
	}

	video, err := cs.GetVideo(videoID)
	if err != nil {
		return "", err
	}

	// Extract the streaming URL from the video object
	if playback, ok := video.Playback["hls"].(string); ok {
		return playback, nil
	}

	return "", fmt.Errorf("no streaming URL found for video %s", videoID)
}

// DeleteVideo deletes a video from Cloudflare Stream
func (cs *CloudflareStreamService) DeleteVideo(videoID string) error {
	if cs == nil {
		return fmt.Errorf("Cloudflare Stream service not initialized")
	}

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream/%s", cs.accountID, videoID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cs.apiToken)

	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed with status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("✅ Video deleted from Cloudflare Stream: %s", videoID)
	return nil
}

// IsVideoReady checks if a video is ready for streaming
func (cs *CloudflareStreamService) IsVideoReady(videoID string) (bool, error) {
	if cs == nil {
		return false, fmt.Errorf("Cloudflare Stream service not initialized")
	}

	video, err := cs.GetVideo(videoID)
	if err != nil {
		return false, err
	}

	return video.ReadyToStream, nil
}

// WaitForVideoReady waits for a video to be ready for streaming
func (cs *CloudflareStreamService) WaitForVideoReady(videoID string, timeout time.Duration) error {
	if cs == nil {
		return fmt.Errorf("Cloudflare Stream service not initialized")
	}

	start := time.Now()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ready, err := cs.IsVideoReady(videoID)
			if err != nil {
				return err
			}
			if ready {
				log.Printf("✅ Video %s is ready for streaming", videoID)
				return nil
			}
		case <-time.After(timeout):
			return fmt.Errorf("timeout waiting for video %s to be ready", videoID)
		}

		if time.Since(start) > timeout {
			return fmt.Errorf("timeout waiting for video %s to be ready", videoID)
		}
	}
}
