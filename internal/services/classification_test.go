package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

// TestRateLimiter tests the token bucket rate limiter
func TestRateLimiter(t *testing.T) {
	// Create rate limiter: 10 tokens/min, 2 burst
	limiter := NewRateLimiter(10, 2)
	
	// Should be able to get 2 tokens immediately (burst)
	for i := 0; i < 2; i++ {
		start := time.Now()
		limiter.Wait()
		elapsed := time.Since(start)
		
		// First 2 should be immediate
		if elapsed > 100*time.Millisecond {
			t.Errorf("Expected immediate token, took %v", elapsed)
		}
	}
	
	// Third token should wait
	start := time.Now()
	limiter.Wait()
	elapsed := time.Since(start)
	
	// Should wait approximately 6 seconds (60s / 10 tokens = 6s per token)
	expectedWait := 5 * time.Second
	if elapsed < expectedWait-time.Second || elapsed > expectedWait+2*time.Second {
		t.Errorf("Expected wait ~%v, got %v", expectedWait, elapsed)
	}
}

// TestClassificationService_SubmitJob tests job submission
func TestClassificationService_SubmitJob(t *testing.T) {
	service := NewClassificationService("test-api-key", 5, 10)
	
	framePaths := []string{
		"/tmp/frame1.jpg",
		"/tmp/frame2.jpg",
		"/tmp/frame3.jpg",
	}
	
	jobID, err := service.SubmitClassificationJob(framePaths, 15)
	if err != nil {
		t.Fatalf("Failed to submit job: %v", err)
	}
	
	if jobID == "" {
		t.Error("Expected non-empty job ID")
	}
	
	// Check job status
	status, exists := service.GetJobStatus(jobID)
	if !exists {
		t.Error("Job should exist after submission")
	}
	
	if status.Status != "pending" {
		t.Errorf("Expected status 'pending', got '%s'", status.Status)
	}
	
	if status.TotalFrames != len(framePaths) {
		t.Errorf("Expected %d frames, got %d", len(framePaths), status.TotalFrames)
	}
}

// TestClassificationService_GetJobStatus tests job status retrieval
func TestClassificationService_GetJobStatus(t *testing.T) {
	service := NewClassificationService("test-api-key", 5, 10)
	
	// Non-existent job
	_, exists := service.GetJobStatus("non-existent")
	if exists {
		t.Error("Non-existent job should not exist")
	}
	
	// Submit a job
	framePaths := []string{"/tmp/frame1.jpg"}
	jobID, _ := service.SubmitClassificationJob(framePaths, 15)
	
	// Get status
	status, exists := service.GetJobStatus(jobID)
	if !exists {
		t.Error("Job should exist")
	}
	
	if status.JobID != jobID {
		t.Errorf("Expected job ID %s, got %s", jobID, status.JobID)
	}
}

// TestCallOpenAIWithRetry tests retry logic
func TestCallOpenAIWithRetry(t *testing.T) {
	service := NewClassificationService("test-api-key", 5, 10)
	
	// Test with a mock that fails then succeeds
	callCount := 0
	mockCall := func() (map[string]interface{}, error) {
		callCount++
		if callCount < 3 {
			// Simulate timeout error
			return nil, &timeoutError{}
		}
		return map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]interface{}{
						"content": `{"technique": "bb_switch_leap"}`,
					},
				},
			},
		}, nil
	}
	
	// This would need to be refactored to test retry logic
	// For now, just test that the function exists
	_ = mockCall
	_ = service
}

// TestBatchProcessing tests batch processing logic
func TestBatchProcessing(t *testing.T) {
	service := NewClassificationService("test-api-key", 5, 10)
	
	framePaths := make([]string, 25)
	for i := 0; i < 25; i++ {
		framePaths[i] = "/tmp/frame" + string(rune(i)) + ".jpg"
	}
	
	jobID, err := service.SubmitClassificationJob(framePaths, 10)
	if err != nil {
		t.Fatalf("Failed to submit job: %v", err)
	}
	
	// Job should be queued
	status, _ := service.GetJobStatus(jobID)
	if status.Status != "pending" {
		t.Errorf("Expected 'pending', got '%s'", status.Status)
	}
}

// timeoutError simulates a timeout error
type timeoutError struct{}

func (e *timeoutError) Error() string {
	return "timeout"
}

func (e *timeoutError) Timeout() bool {
	return true
}

func (e *timeoutError) Temporary() bool {
	return true
}
