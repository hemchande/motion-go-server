package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestCompleteAnalysisHandler_Health tests the health endpoint
func TestCompleteAnalysisHandler_Health(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	handler := NewCompleteAnalysisHandler(nil, nil, nil, nil)
	router.GET("/health", handler.HealthCheck)
	
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

// TestCompleteAnalysisHandler_CompleteAnalysis tests the complete analysis endpoint
func TestCompleteAnalysisHandler_CompleteAnalysis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	handler := NewCompleteAnalysisHandler(nil, nil, nil, nil)
	router.POST("/api/v1/analyze/complete", handler.CompleteAnalysis)
	
	// Create a minimal valid request
	requestBody := map[string]interface{}{
		"generate_overlay": false,
		"generate_agent_insights": false,
	}
	
	jsonData, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/api/v1/analyze/complete", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Should return 202 Accepted (async job)
	assert.Equal(t, http.StatusAccepted, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "processing", response["status"])
	assert.NotEmpty(t, response["job_id"])
}

// TestJobStatus_UpdateAndGet tests job status tracking
func TestJobStatus_UpdateAndGet(t *testing.T) {
	jobID := "test_job_123"
	
	status := &JobStatus{
		JobID:        jobID,
		Status:       "processing",
		CurrentPhase: "extracting_frames",
		TotalFrames:  100,
	}
	
	// Update status
	UpdateJobStatus(jobID, status)
	
	// Get status
	globalStatusTracker.mutex.RLock()
	retrieved, exists := globalStatusTracker.jobs[jobID]
	globalStatusTracker.mutex.RUnlock()
	
	assert.True(t, exists)
	assert.Equal(t, jobID, retrieved.JobID)
	assert.Equal(t, "processing", retrieved.Status)
	assert.Equal(t, "extracting_frames", retrieved.CurrentPhase)
	assert.Equal(t, 100, retrieved.TotalFrames)
}

// TestStatusHandler_GetAnalysisStatus tests the status endpoint
func TestStatusHandler_GetAnalysisStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Set up a test job
	jobID := "test_job_456"
	UpdateJobStatus(jobID, &JobStatus{
		JobID:     jobID,
		Status:    "processing",
		TotalFrames: 50,
	})
	
	router := gin.New()
	statusHandler := NewStatusHandler()
	router.GET("/api/v1/analyze/status/:job_id", statusHandler.GetAnalysisStatus)
	
	req, _ := http.NewRequest("GET", "/api/v1/analyze/status/"+jobID, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response JobStatus
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, jobID, response.JobID)
	assert.Equal(t, "processing", response.Status)
}

// TestStatusHandler_GetAnalysisStatus_NotFound tests 404 for non-existent job
func TestStatusHandler_GetAnalysisStatus_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	router := gin.New()
	statusHandler := NewStatusHandler()
	router.GET("/api/v1/analyze/status/:job_id", statusHandler.GetAnalysisStatus)
	
	req, _ := http.NewRequest("GET", "/api/v1/analyze/status/nonexistent", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusNotFound, w.Code)
	
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "job not found", response["error"])
}

