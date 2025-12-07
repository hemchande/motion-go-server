package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"gymnastics-go-server/internal/config"
)

type CDNService struct {
	config *config.Config
	client *http.Client
}

type CDNProvider interface {
	UploadVideo(filename string, data []byte) (string, error)
	GetVideoURL(filename string) string
	DeleteVideo(filename string) error
}

// CloudflareCDN implements CDNProvider for Cloudflare
type CloudflareCDN struct {
	accountID  string
	apiToken   string
	zoneID     string
	domain     string
	httpClient *http.Client
}

// AWSCloudFrontCDN implements CDNProvider for AWS CloudFront
type AWSCloudFrontCDN struct {
	distributionID string
	accessKey      string
	secretKey      string
	region         string
	bucketName     string
	httpClient     *http.Client
}

func NewCDNService(cfg *config.Config) *CDNService {
	return &CDNService{
		config: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NewCloudflareCDN creates a Cloudflare CDN instance
func NewCloudflareCDN(accountID, apiToken, zoneID, domain string) *CloudflareCDN {
	return &CloudflareCDN{
		accountID:  accountID,
		apiToken:   apiToken,
		zoneID:     zoneID,
		domain:     domain,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// UploadVideo uploads a video to Cloudflare
func (cf *CloudflareCDN) UploadVideo(filename string, data []byte) (string, error) {
	// Create a multipart form request
	var buf bytes.Buffer
	writer := io.MultiWriter(&buf)

	// Write multipart form data
	fmt.Fprintf(writer, "--boundary\r\n")
	fmt.Fprintf(writer, "Content-Disposition: form-data; name=\"file\"; filename=\"%s\"\r\n", filename)
	fmt.Fprintf(writer, "Content-Type: video/mp4\r\n\r\n")
	writer.Write(data)
	fmt.Fprintf(writer, "\r\n--boundary--\r\n")

	// Create request
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream", cf.accountID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Authorization", "Bearer "+cf.apiToken)
	req.Header.Set("Content-Type", "multipart/form-data; boundary=boundary")

	// Send request
	resp, err := cf.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result struct {
		Success bool `json:"success"`
		Result  struct {
			UID string `json:"uid"`
		} `json:"result"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if !result.Success {
		return "", fmt.Errorf("upload failed")
	}

	videoURL := fmt.Sprintf("https://%s/%s", cf.domain, result.Result.UID)
	log.Printf("📡 Video uploaded to CDN: %s", videoURL)
	return videoURL, nil
}

// GetVideoURL returns the CDN URL for a video
func (cf *CloudflareCDN) GetVideoURL(filename string) string {
	return fmt.Sprintf("https://%s/%s", cf.domain, filename)
}

// DeleteVideo deletes a video from Cloudflare
func (cf *CloudflareCDN) DeleteVideo(filename string) error {
	// Extract UID from filename if needed
	uid := filename

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/stream/%s", cf.accountID, uid)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+cf.apiToken)

	resp, err := cf.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed with status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("🗑️ Video deleted from CDN: %s", filename)
	return nil
}

// NewAWSCloudFrontCDN creates an AWS CloudFront CDN instance
func NewAWSCloudFrontCDN(distributionID, accessKey, secretKey, region, bucketName string) *AWSCloudFrontCDN {
	return &AWSCloudFrontCDN{
		distributionID: distributionID,
		accessKey:      accessKey,
		secretKey:      secretKey,
		region:         region,
		bucketName:     bucketName,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

// UploadVideo uploads a video to AWS S3 (simplified implementation)
func (aws *AWSCloudFrontCDN) UploadVideo(filename string, data []byte) (string, error) {
	// This is a simplified implementation
	// In production, you'd use the AWS SDK for Go
	log.Printf("📡 AWS CloudFront upload not implemented yet: %s", filename)
	return fmt.Sprintf("https://%s.cloudfront.net/%s", aws.distributionID, filename), nil
}

// GetVideoURL returns the CloudFront URL for a video
func (aws *AWSCloudFrontCDN) GetVideoURL(filename string) string {
	return fmt.Sprintf("https://%s.cloudfront.net/%s", aws.distributionID, filename)
}

// DeleteVideo deletes a video from AWS S3
func (aws *AWSCloudFrontCDN) DeleteVideo(filename string) error {
	// This is a simplified implementation
	// In production, you'd use the AWS SDK for Go
	log.Printf("🗑️ AWS CloudFront delete not implemented yet: %s", filename)
	return nil
}

// GetCDNProvider returns the configured CDN provider
func (cs *CDNService) GetCDNProvider() CDNProvider {
	// Check configuration for CDN provider
	// This is a simplified implementation
	// In production, you'd read from config

	// Example: Cloudflare configuration
	if cs.config.Server.Mode == "release" {
		// Return Cloudflare CDN for production
		return NewCloudflareCDN(
			"your-account-id",
			"your-api-token",
			"your-zone-id",
			"your-domain.com",
		)
	}

	// Return nil for development (no CDN)
	return nil
}

// UploadToCDN uploads a video to the configured CDN
func (cs *CDNService) UploadToCDN(filename string, data []byte) (string, error) {
	provider := cs.GetCDNProvider()
	if provider == nil {
		return "", fmt.Errorf("no CDN provider configured")
	}

	return provider.UploadVideo(filename, data)
}

// GetCDNURL returns the CDN URL for a video
func (cs *CDNService) GetCDNURL(filename string) string {
	provider := cs.GetCDNProvider()
	if provider == nil {
		return ""
	}

	return provider.GetVideoURL(filename)
}












