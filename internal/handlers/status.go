package handlers

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

// JobStatus tracks the status of async jobs
type JobStatus struct {
	JobID           string `json:"job_id"`
	Status          string `json:"status"` // "processing", "completed", "failed"
	SessionID       string `json:"session_id,omitempty"`
	CurrentPhase    string `json:"current_phase,omitempty"`
	TotalFrames     int    `json:"total_frames,omitempty"`
	Classifications int    `json:"classifications,omitempty"`
	MetricsCount    int    `json:"metrics_count,omitempty"`
	OverlayPath     string `json:"overlay_path,omitempty"`
	Error           string `json:"error,omitempty"`
}

// StatusTracker manages job statuses
type StatusTracker struct {
	jobs  map[string]*JobStatus
	mutex sync.RWMutex
}

var globalStatusTracker = &StatusTracker{
	jobs: make(map[string]*JobStatus),
}

// UpdateJobStatus updates the status of a job
func (st *StatusTracker) UpdateJobStatus(jobID string, status *JobStatus) {
	st.mutex.Lock()
	defer st.mutex.Unlock()
	st.jobs[jobID] = status
}

// UpdateJobStatus is a convenience function to update job status using the global tracker
func UpdateJobStatus(jobID string, status *JobStatus) {
	globalStatusTracker.UpdateJobStatus(jobID, status)
}

// GetJobStatus retrieves the status of a job
func (st *StatusTracker) GetJobStatus(jobID string) (*JobStatus, bool) {
	st.mutex.RLock()
	defer st.mutex.RUnlock()
	status, exists := st.jobs[jobID]
	return status, exists
}

// StatusHandler handles status check requests
type StatusHandler struct{}

// NewStatusHandler creates a new status handler
func NewStatusHandler() *StatusHandler {
	return &StatusHandler{}
}

// GetAnalysisStatus handles GET /api/v1/analyze/status/:job_id
func (h *StatusHandler) GetAnalysisStatus(c *gin.Context) {
	jobID := c.Param("job_id")

	status, exists := globalStatusTracker.GetJobStatus(jobID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "job not found",
		})
		return
	}

	c.JSON(http.StatusOK, status)
}












