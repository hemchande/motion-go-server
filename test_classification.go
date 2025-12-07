package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	baseURL = "http://localhost:5004/api/v1"
)

type SubmitJobResponse struct {
	JobID      string `json:"job_id"`
	Status     string `json:"status"`
	FrameCount int    `json:"frame_count"`
	Message    string `json:"message"`
}

type JobStatusResponse struct {
	JobID          string      `json:"job_id"`
	Status         string      `json:"status"`
	CreatedAt      time.Time   `json:"created_at"`
	CompletedAt    *time.Time  `json:"completed_at,omitempty"`
	ProcessingTime float64     `json:"processing_time_ms,omitempty"`
	Result         interface{} `json:"result,omitempty"`
	Error          string      `json:"error,omitempty"`
}

type MetricsResponse struct {
	TotalJobs      int `json:"total_jobs"`
	Pending        int `json:"pending"`
	Processing     int `json:"processing"`
	Completed      int `json:"completed"`
	Failed         int `json:"failed"`
	QueueSize      int `json:"queue_size"`
	QueueCapacity  int `json:"queue_capacity"`
	WorkerPoolSize int `json:"worker_pool_size"`
	CacheSize      int `json:"cache_size"`
}

func main() {
	log.Println("🧪 Starting Classification Service Tests")
	log.Println("=" + string(bytes.Repeat([]byte("="), 60)))

	// Test 1: Check server health
	log.Println("\n📍 Test 1: Checking server health...")
	if !testServerHealth() {
		log.Println("❌ Server is not running. Please start the server first.")
		log.Println("   Run: cd gymnastics-go-server && go run cmd/server/main.go")
		return
	}
	log.Println("✅ Server is healthy")

	// Test 2: Get FineGym classes
	log.Println("\n📍 Test 2: Fetching FineGym classes...")
	classCount := testGetClasses()
	if classCount > 0 {
		log.Printf("✅ Retrieved %d gymnastics classes", classCount)
	} else {
		log.Println("⚠️  Could not retrieve classes")
	}

	// Test 3: Find test frames
	log.Println("\n📍 Test 3: Looking for test frames...")
	framesDir := findFramesDirectory()
	if framesDir == "" {
		log.Println("⚠️  No frames directory found. Creating test scenario...")
		log.Println("   Expected directories: frames_segment, test_frames, or frames")

		// Test with empty job for demonstration
		log.Println("\n📍 Test 4: Testing with sample paths (demonstration)...")
		testDemoClassification()
		return
	}

	frames := findTestFrames(framesDir)
	if len(frames) == 0 {
		log.Printf("⚠️  No frames found in %s", framesDir)
		return
	}
	log.Printf("✅ Found %d frames in %s", len(frames), framesDir)

	// Test 4: Submit classification job
	log.Println("\n📍 Test 4: Submitting classification job...")
	jobID := testSubmitJob(frames[:min(10, len(frames))]) // Test with first 10 frames
	if jobID == "" {
		log.Println("❌ Failed to submit job")
		return
	}
	log.Printf("✅ Job submitted: %s", jobID)

	// Test 5: Check job status
	log.Println("\n📍 Test 5: Monitoring job status...")
	testMonitorJob(jobID)

	// Test 6: Get final results
	log.Println("\n📍 Test 6: Retrieving final results...")
	testGetResults(jobID)

	// Test 7: Get metrics
	log.Println("\n📍 Test 7: Fetching service metrics...")
	testGetMetrics()

	// Test 8: List all jobs
	log.Println("\n📍 Test 8: Listing all jobs...")
	testListJobs()

	log.Println("\n" + string(bytes.Repeat([]byte("="), 60)))
	log.Println("✅ All tests completed!")
}

func testServerHealth() bool {
	resp, err := http.Get("http://localhost:5004/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func testGetClasses() int {
	resp, err := http.Get(baseURL + "/classify/classes")
	if err != nil {
		log.Printf("   Error: %v", err)
		return 0
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("   Error decoding: %v", err)
		return 0
	}

	if totalClasses, ok := result["total_classes"].(float64); ok {
		// Print some sample classes
		if classes, ok := result["classes"].(map[string]interface{}); ok {
			log.Println("   Sample classes:")
			count := 0
			for id, name := range classes {
				if count < 3 {
					log.Printf("   - Class %s: %s", id, name)
					count++
				}
			}
		}
		return int(totalClasses)
	}

	return 0
}

func findFramesDirectory() string {
	possibleDirs := []string{
		"frames_segment",
		"test_frames",
		"frames",
		"test_videos",
	}

	for _, dir := range possibleDirs {
		if _, err := os.Stat(dir); err == nil {
			return dir
		}
	}

	return ""
}

func findTestFrames(dir string) []string {
	patterns := []string{"*.png", "*.jpg", "*.jpeg"}
	frames := []string{}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(dir, pattern))
		if err == nil {
			frames = append(frames, matches...)
		}
	}

	return frames
}

func testSubmitJob(frames []string) string {
	// Convert to absolute paths
	absFrames := make([]string, len(frames))
	for i, frame := range frames {
		abs, _ := filepath.Abs(frame)
		absFrames[i] = abs
	}

	requestBody := map[string]interface{}{
		"frame_paths": absFrames,
	}

	jsonData, _ := json.Marshal(requestBody)

	resp, err := http.Post(
		baseURL+"/classify/submit",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		log.Printf("   Error: %v", err)
		return ""
	}
	defer resp.Body.Close()

	var result SubmitJobResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("   Error decoding: %v", err)
		return ""
	}

	log.Printf("   Job ID: %s", result.JobID)
	log.Printf("   Status: %s", result.Status)
	log.Printf("   Frames: %d", result.FrameCount)

	return result.JobID
}

func testMonitorJob(jobID string) {
	maxAttempts := 60 // 2 minutes max
	attempt := 0

	for attempt < maxAttempts {
		resp, err := http.Get(baseURL + "/classify/job/" + jobID)
		if err != nil {
			log.Printf("   Error: %v", err)
			return
		}

		var status JobStatusResponse
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if err := json.Unmarshal(body, &status); err != nil {
			log.Printf("   Error decoding: %v", err)
			return
		}

		log.Printf("   [%2d] Status: %-12s", attempt+1, status.Status)

		if status.Status == "completed" {
			log.Printf("   ✅ Job completed in %.2f ms", status.ProcessingTime)
			return
		} else if status.Status == "failed" {
			log.Printf("   ❌ Job failed: %s", status.Error)
			return
		}

		time.Sleep(2 * time.Second)
		attempt++
	}

	log.Println("   ⚠️  Job did not complete within timeout")
}

func testGetResults(jobID string) {
	resp, err := http.Get(baseURL + "/classify/job/" + jobID)
	if err != nil {
		log.Printf("   Error: %v", err)
		return
	}
	defer resp.Body.Close()

	var status JobStatusResponse
	body, _ := io.ReadAll(resp.Body)

	if err := json.Unmarshal(body, &status); err != nil {
		log.Printf("   Error decoding: %v", err)
		return
	}

	if status.Status != "completed" {
		log.Printf("   Job status: %s", status.Status)
		return
	}

	// Parse result
	if resultMap, ok := status.Result.(map[string]interface{}); ok {
		if frameMappings, ok := resultMap["frame_mappings"].(map[string]interface{}); ok {
			log.Printf("   Total classifications: %d", len(frameMappings))

			// Show first 5 classifications
			log.Println("   Sample classifications:")
			count := 0
			for frameName, classification := range frameMappings {
				if count < 5 {
					if classMap, ok := classification.(map[string]interface{}); ok {
						action := classMap["action"]
						classID := classMap["class_id"]
						log.Printf("   - %s: [%v] %s", frameName, classID, action)
					}
					count++
				}
			}
		}

		if avgBatchMs, ok := resultMap["avg_batch_ms"].(float64); ok {
			log.Printf("   Average batch time: %.2f ms", avgBatchMs)
		}
	}

	// Save full results to file
	outputFile := fmt.Sprintf("classification_results_%s.json", jobID)
	if err := os.WriteFile(outputFile, body, 0644); err == nil {
		log.Printf("   📄 Full results saved to: %s", outputFile)
	}
}

func testGetMetrics() {
	resp, err := http.Get(baseURL + "/classify/metrics")
	if err != nil {
		log.Printf("   Error: %v", err)
		return
	}
	defer resp.Body.Close()

	var metrics MetricsResponse
	if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
		log.Printf("   Error decoding: %v", err)
		return
	}

	log.Printf("   Total jobs: %d", metrics.TotalJobs)
	log.Printf("   ├─ Completed: %d", metrics.Completed)
	log.Printf("   ├─ Processing: %d", metrics.Processing)
	log.Printf("   ├─ Pending: %d", metrics.Pending)
	log.Printf("   └─ Failed: %d", metrics.Failed)
	log.Printf("   Queue: %d/%d", metrics.QueueSize, metrics.QueueCapacity)
	log.Printf("   Workers: %d", metrics.WorkerPoolSize)
	log.Printf("   Cache size: %d", metrics.CacheSize)
}

func testListJobs() {
	resp, err := http.Get(baseURL + "/classify/jobs")
	if err != nil {
		log.Printf("   Error: %v", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("   Error decoding: %v", err)
		return
	}

	if totalJobs, ok := result["total_jobs"].(float64); ok {
		log.Printf("   Total jobs: %d", int(totalJobs))

		if jobs, ok := result["jobs"].([]interface{}); ok {
			for i, job := range jobs {
				if jobMap, ok := job.(map[string]interface{}); ok {
					jobID := jobMap["job_id"]
					status := jobMap["status"]
					frameCount := jobMap["frame_count"]
					log.Printf("   %d. Job %s - Status: %s - Frames: %.0f", i+1, jobID, status, frameCount)
				}
			}
		}
	}
}

func testDemoClassification() {
	log.Println("   This is a demonstration of the API structure.")
	log.Println("   To test with real frames:")
	log.Println("   1. Create a 'frames_segment' directory")
	log.Println("   2. Add PNG/JPG frames")
	log.Println("   3. Re-run this test")

	log.Println("\n   Testing metrics endpoint...")
	testGetMetrics()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
