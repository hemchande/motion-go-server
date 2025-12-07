package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"gymnastics-go-server/internal/models"
	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// CompleteAnalysisHandler handles the complete end-to-end pipeline
type CompleteAnalysisHandler struct {
	classificationService *services.ClassificationService
	videoProcessor        *services.VideoProcessorService
	metricsService        *services.MetricsService
	overlayService        *services.OverlayService
	dbService             services.DatabaseServiceInterface
}

// NewCompleteAnalysisHandler creates a new complete analysis handler
func NewCompleteAnalysisHandler(
	classificationService *services.ClassificationService,
	videoProcessor *services.VideoProcessorService,
	metricsService *services.MetricsService,
	overlayService *services.OverlayService,
	dbService services.DatabaseServiceInterface,
) *CompleteAnalysisHandler {
	return &CompleteAnalysisHandler{
		classificationService: classificationService,
		videoProcessor:        videoProcessor,
		metricsService:        metricsService,
		overlayService:        overlayService,
		dbService:             dbService,
	}
}

// CompleteAnalysisRequest represents the request for complete analysis
type CompleteAnalysisRequest struct {
	AthleteName     string `form:"athlete_name" binding:"required"`
	SessionType     string `form:"session_type"`
	SessionDate     string `form:"session_date"`
	FPS             int    `form:"fps"`
	AutoCleanup     bool   `form:"auto_cleanup"`
	GenerateOverlay bool   `form:"generate_overlay"` // Default true
	RunAgent        bool   `form:"run_agent"`        // Default true
	TechniqueLabel  string `form:"technique_label"`  // Optional: use label from filename for metrics
}

// AnalyzeVideoComplete handles POST /api/v1/analyze/complete
// This is the SINGLE endpoint that does everything:
// 1. Classification
// 2. Metrics
// 3. Agent Insights
// 4. Overlay Generation
func (h *CompleteAnalysisHandler) AnalyzeVideoComplete(c *gin.Context) {
	log.Println("🎯 Starting complete video analysis pipeline (FULLY ASYNC)...")

	// Parse request
	var req CompleteAnalysisRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid request: %v", err)})
		return
	}

	// Default values
	if req.FPS == 0 {
		req.FPS = 10
	}
	if req.SessionType == "" {
		req.SessionType = "Training"
	}
	if req.SessionDate == "" {
		req.SessionDate = time.Now().Format("2006-01-02")
	}
	if _, exists := c.GetPostForm("auto_cleanup"); !exists {
		req.AutoCleanup = true
	}
	if _, exists := c.GetPostForm("generate_overlay"); !exists {
		req.GenerateOverlay = true
	}
	if _, exists := c.GetPostForm("run_agent"); !exists {
		req.RunAgent = true
	}

	// Get uploaded file
	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "video file is required"})
		return
	}

	log.Printf("📹 Received video: %s (%.2f MB)", file.Filename, float64(file.Size)/1024/1024)

	// Save uploaded file temporarily
	tempPath := fmt.Sprintf("/tmp/%s_%d.mp4", file.Filename, time.Now().Unix())
	if err := c.SaveUploadedFile(file, tempPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save video"})
		return
	}

	// Generate job ID immediately
	jobID := fmt.Sprintf("job_%d", time.Now().UnixNano())

	log.Printf("💾 Saved to: %s", tempPath)
	log.Printf("🎫 Job ID: %s", jobID)

	// Initialize job status
	UpdateJobStatus(jobID, &JobStatus{
		JobID:        jobID,
		Status:       "processing",
		CurrentPhase: "initializing",
	})

	// Return IMMEDIATE response (NON-BLOCKING!)
	c.JSON(http.StatusAccepted, gin.H{
		"status":  "processing",
		"job_id":  jobID,
		"message": "Video uploaded successfully. Processing started in background.",
		"eta": gin.H{
			"classification_metrics": "30-40 seconds",
			"agent_insights":         "60-90 seconds",
			"overlay_video":          "3-4 minutes",
		},
		"check_status": fmt.Sprintf("GET /api/v1/analyze/status/%s", jobID),
	})

	// ALL PROCESSING IN BACKGROUND (FULLY ASYNC!)
	go func() {
		// Track total execution time
		pipelineStartTime := time.Now()
		
		// Panic recovery to prevent server crash
		defer func() {
			if r := recover(); r != nil {
				log.Printf("❌ [%s] PANIC in async pipeline: %v", jobID, r)
				UpdateJobStatus(jobID, &JobStatus{
					JobID:  jobID,
					Status: "failed",
					Error:  fmt.Sprintf("Pipeline panic: %v", r),
				})
			}
		}()
		
		log.Printf("🚀 [%s] Starting async pipeline...", jobID)
		defer func() {
			if req.AutoCleanup {
				if err := os.Remove(tempPath); err != nil {
					log.Printf("⚠️ [%s] Failed to remove temp video %s: %v", jobID, tempPath, err)
				}
			}
		}()

		// PHASE 1: Extract frames
		phase1Start := time.Now()
		log.Printf("🎬 [%s] Phase 1: Extracting frames...", jobID)
		extractionResult, err := h.videoProcessor.ExtractFrames(tempPath, req.FPS, 0.0, 0.0)
		if err != nil {
			log.Printf("❌ [%s] Frame extraction failed: %v", jobID, err)
			return
		}
		if req.AutoCleanup {
			defer func() {
				if err := h.videoProcessor.CleanupFrames(extractionResult.OutputDir); err != nil {
					log.Printf("⚠️ [%s] Failed to cleanup frames dir: %v", jobID, err)
				}
			}()
		}
		phase1Duration := time.Since(phase1Start)
		log.Printf("✅ [%s] Extracted %d frames in %v", jobID, extractionResult.TotalFrames, phase1Duration)

		// PHASE 2: Classification (optional if technique_label is provided)
		phase2Start := time.Now()
		var classificationResult *services.ClassificationResult
		var phase2Duration time.Duration
		if req.TechniqueLabel == "" {
			// Only run classification if no technique label provided
			log.Printf("🎯 [%s] Phase 2: Classifying frames...", jobID)
			UpdateJobStatus(jobID, &JobStatus{
				JobID:        jobID,
				Status:       "processing",
				CurrentPhase: "classifying_frames",
				TotalFrames:  extractionResult.TotalFrames,
			})
			ctx := context.Background()
			var err error
			classificationResult, err = h.ClassifyFramesSync(ctx, extractionResult.FramePaths)
			if err != nil {
				log.Printf("❌ [%s] Classification failed: %v", jobID, err)
				UpdateJobStatus(jobID, &JobStatus{
					JobID:  jobID,
					Status: "failed",
					Error:  fmt.Sprintf("Classification failed: %v", err),
				})
				return
			}
			phase2Duration = time.Since(phase2Start)
			log.Printf("✅ [%s] Classification complete: %d frames in %v", jobID, len(classificationResult.FrameMappings), phase2Duration)
		} else {
			// Skip classification - using technique label instead
			log.Printf("🏷️  [%s] Skipping classification - using technique label: %s", jobID, req.TechniqueLabel)
			classificationResult = &services.ClassificationResult{
				FrameMappings: make(map[string]services.FrameClassification),
				TotalFrames:   extractionResult.TotalFrames,
			}
			phase2Duration = time.Since(phase2Start)
			log.Printf("⏭️  [%s] Classification skipped in %v", jobID, phase2Duration)
		}

		// PHASE 3: Metrics
		phase3Start := time.Now()
		log.Printf("📊 [%s] Phase 3: Calculating metrics...", jobID)
		UpdateJobStatus(jobID, &JobStatus{
			JobID:        jobID,
			Status:       "processing",
			CurrentPhase: "calculating_metrics",
			TotalFrames:  extractionResult.TotalFrames,
			Classifications: len(classificationResult.FrameMappings),
		})
		
		// Use technique_label if provided, otherwise use classifications
		classifications := make([]string, len(extractionResult.FramePaths))
		if req.TechniqueLabel != "" {
			// Use technique label from filename for all frames
			log.Printf("🏷️  [%s] Using technique label for metrics: %s", jobID, req.TechniqueLabel)
			for i := range extractionResult.FramePaths {
				classifications[i] = req.TechniqueLabel
			}
		} else {
			// Use classifications from classification step
			for i, framePath := range extractionResult.FramePaths {
				frameName := filepath.Base(framePath)
				if frameClass, exists := classificationResult.FrameMappings[frameName]; exists {
					classifications[i] = frameClass.Action
				} else {
					classifications[i] = "unknown"
				}
			}
		}

		// Extract video filename for technique detection
		videoFilename := file.Filename
		if req.TechniqueLabel == "" {
			// If no technique label provided, use filename to extract technique
			videoFilename = file.Filename
		}
		
		// Update status before metrics call
		UpdateJobStatus(jobID, &JobStatus{
			JobID:        jobID,
			Status:       "processing",
			CurrentPhase: "calculating_metrics",
			TotalFrames:  extractionResult.TotalFrames,
			Classifications: len(classificationResult.FrameMappings),
		})
		
		metricsResults, err := h.metricsService.AnalyzeFrames(extractionResult.FramePaths, classifications, videoFilename)
		phase3Duration := time.Since(phase3Start)
		if err != nil {
			log.Printf("⚠️ [%s] Metrics calculation had issues: %v (took %v)", jobID, err, phase3Duration)
			UpdateJobStatus(jobID, &JobStatus{
				JobID:  jobID,
				Status: "failed",
				Error:  fmt.Sprintf("Metrics calculation failed: %v", err),
			})
			metricsResults = []services.MetricsResponse{}
		} else {
			log.Printf("✅ [%s] Metrics calculated: %d results in %v", jobID, len(metricsResults), phase3Duration)
			UpdateJobStatus(jobID, &JobStatus{
				JobID:        jobID,
				Status:       "processing",
				CurrentPhase: "metrics_completed",
				TotalFrames:  extractionResult.TotalFrames,
				Classifications: len(classificationResult.FrameMappings),
				MetricsCount: len(metricsResults),
			})
		}

		// PHASE 4: Save to MongoDB
		var sessionID string
		if h.dbService != nil {
			session := &models.Session{
				AthleteName:      req.AthleteName,
				SessionType:      req.SessionType,
				SessionDate:      req.SessionDate,
				OriginalFilename: file.Filename,
				Filename:         file.Filename,
				Status:           "completed",
			}

			sessionID, err = h.dbService.UpsertSessionByFilename(session)
			if err != nil {
				log.Printf("⚠️ [%s] Failed to create session: %v", jobID, err)
				sessionID = fmt.Sprintf("local_%d", time.Now().Unix())
			} else {
				// Save classification results
				classificationsMap := make(map[string]interface{})
				for frameName, frameClass := range classificationResult.FrameMappings {
					classificationsMap[frameName] = map[string]interface{}{
						"action":   frameClass.Action,
						"class_id": frameClass.ClassID,
					}
				}

				h.dbService.SaveClassificationResults(sessionID, map[string]interface{}{
					"frame_mappings": classificationsMap,
					"total_frames":   classificationResult.TotalFrames,
				})

				// Save metrics results
				metricsInterface := make([]interface{}, len(metricsResults))
				for i, m := range metricsResults {
					metricsInterface[i] = map[string]interface{}{
						"frame_number":     m.FrameNumber,
						"technique":        m.Technique,
						"metrics":          m.Metrics,
						"relevant_metrics": m.RelevantMetrics,
					}
				}
				h.dbService.SaveMetricsResults(sessionID, metricsInterface)

				log.Printf("✅ [%s] Saved to MongoDB: session %s", jobID, sessionID)
			}
		} else {
			sessionID = fmt.Sprintf("local_%d", time.Now().Unix())
			
			// Save to JSON files for overlay script when MongoDB is not available
			outputDir := filepath.Join("pipeline_test_output")
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				log.Printf("⚠️ [%s] Failed to create output dir: %v", jobID, err)
			} else {
				// Save classification results
				classificationsMap := make(map[string]interface{})
				for frameName, frameClass := range classificationResult.FrameMappings {
					classificationsMap[frameName] = map[string]interface{}{
						"action":   frameClass.Action,
						"class_id": frameClass.ClassID,
					}
				}
				
				classificationData := map[string]interface{}{
					"frame_mappings": classificationsMap,
					"total_frames":   classificationResult.TotalFrames,
				}
				
				classificationPath := filepath.Join(outputDir, "classification_results.json")
				if classificationJSON, err := json.MarshalIndent(classificationData, "", "  "); err == nil {
					if err := os.WriteFile(classificationPath, classificationJSON, 0644); err == nil {
						log.Printf("✅ [%s] Saved classification results to: %s", jobID, classificationPath)
					} else {
						log.Printf("⚠️ [%s] Failed to write classification file: %v", jobID, err)
					}
				}
				
				// Save metrics results
				metricsInterface := make([]interface{}, len(metricsResults))
				for i, m := range metricsResults {
					metricsInterface[i] = map[string]interface{}{
						"frame_number":     m.FrameNumber,
						"technique":        m.Technique,
						"metrics":          m.Metrics,
						"relevant_metrics": m.RelevantMetrics,
					}
				}
				
				metricsPath := filepath.Join(outputDir, "metrics_results.json")
				if metricsJSON, err := json.MarshalIndent(metricsInterface, "", "  "); err == nil {
					if err := os.WriteFile(metricsPath, metricsJSON, 0644); err == nil {
						log.Printf("✅ [%s] Saved metrics results to: %s", jobID, metricsPath)
					} else {
						log.Printf("⚠️ [%s] Failed to write metrics file: %v", jobID, err)
					}
				}
			}
		}

		// PHASE 5: Agent Insights
		phase5Start := time.Now()
		// Build session data - use technique_label if provided, otherwise use classification results
		sessionData := buildAgentSessionPayload(&req, file.Filename, sessionID, extractionResult.TotalFrames, classificationResult, metricsResults)
		
		// If using technique_label, update session data to reflect that
		if req.TechniqueLabel != "" {
			// Override techniques in session data with technique_label
			avgMetrics := aggregateMetricsForTechnique(metricsResults, req.TechniqueLabel)
			sessionData.Techniques = []agentTechniqueSummary{
				{
					TechniqueName: req.TechniqueLabel,
					FrameCount:    extractionResult.TotalFrames,
					AvgMetrics:    avgMetrics,
				},
			}
			log.Printf("🏷️  [%s] Agent insights will use technique: %s", jobID, req.TechniqueLabel)
		}

		var insightsOutputPath string
		var phase5Duration time.Duration
		if req.RunAgent {
			if len(sessionData.Techniques) == 0 {
				log.Printf("⚠️ [%s] Skipping agent insights (no metric data aggregated)", jobID)
				phase5Duration = time.Since(phase5Start)
			} else {
				log.Printf("🤖 [%s] Phase 5: Generating agent insights...", jobID)
				insightsOutputPath, err = h.generateAgentInsights(sessionID, sessionData)
				phase5Duration = time.Since(phase5Start)
				if err != nil {
					log.Printf("⚠️ [%s] Agent processing had issues: %v (took %v)", jobID, err, phase5Duration)
				} else {
					log.Printf("✅ [%s] Agent insights generated: %s in %v", jobID, insightsOutputPath, phase5Duration)
				}
			}
		} else {
			phase5Duration = time.Since(phase5Start)
			log.Printf("⏭️  [%s] Agent insights skipped in %v", jobID, phase5Duration)
		}

		// PHASE 6: Overlay Generation
		phase6Start := time.Now()
		var phase6Duration time.Duration
		if req.GenerateOverlay {
			log.Printf("🎬 [%s] Phase 6: Generating overlay video...", jobID)
			UpdateJobStatus(jobID, &JobStatus{
				JobID:        jobID,
				Status:       "processing",
				CurrentPhase: "generating_overlay",
				TotalFrames:  extractionResult.TotalFrames,
				Classifications: len(classificationResult.FrameMappings),
				MetricsCount: len(metricsResults),
			})
			overlayRequest := &services.OverlayRequest{
				VideoPath:    tempPath,
				SessionID:    sessionID,
				InsightsPath: insightsOutputPath,
			}

			result, err := h.overlayService.GenerateOverlay(context.Background(), overlayRequest)
			phase6Duration = time.Since(phase6Start)
			if err != nil {
				log.Printf("❌ [%s] Overlay generation failed: %v (took %v)", jobID, err, phase6Duration)
				UpdateJobStatus(jobID, &JobStatus{
					JobID:  jobID,
					Status: "failed",
					Error:  fmt.Sprintf("Overlay generation failed: %v", err),
				})
			} else {
				log.Printf("✅ [%s] Overlay generated: %s in %v", jobID, result.OutputPath, phase6Duration)
				UpdateJobStatus(jobID, &JobStatus{
					JobID:       jobID,
					Status:      "completed",
					SessionID:   sessionID,
					OverlayPath: result.OutputPath,
					TotalFrames: extractionResult.TotalFrames,
					Classifications: len(classificationResult.FrameMappings),
					MetricsCount: len(metricsResults),
				})
			}
		} else {
			phase6Duration = time.Since(phase6Start)
			log.Printf("🎬 [%s] Overlay generation skipped (generate_overlay=false) in %v", jobID, phase6Duration)
			UpdateJobStatus(jobID, &JobStatus{
				JobID:       jobID,
				Status:      "completed",
				SessionID:   sessionID,
				TotalFrames: extractionResult.TotalFrames,
				Classifications: len(classificationResult.FrameMappings),
				MetricsCount: len(metricsResults),
			})
		}

		totalDuration := time.Since(pipelineStartTime)
		log.Printf("🎉 [%s] COMPLETE PIPELINE FINISHED! Total execution time: %v", jobID, totalDuration)
		log.Printf("⏱️  [%s] Execution time breakdown:", jobID)
		log.Printf("   Phase 1 (Frame Extraction): %v", phase1Duration)
		if req.TechniqueLabel == "" {
			log.Printf("   Phase 2 (Classification): %v", phase2Duration)
		} else {
			log.Printf("   Phase 2 (Classification): skipped")
		}
		log.Printf("   Phase 3 (Metrics): %v", phase3Duration)
		log.Printf("   Phase 4 (MongoDB Save): completed")
		if req.RunAgent {
			log.Printf("   Phase 5 (Agent Insights): %v", phase5Duration)
		} else {
			log.Printf("   Phase 5 (Agent Insights): skipped")
		}
		if req.GenerateOverlay {
			log.Printf("   Phase 6 (Overlay): %v", phase6Duration)
		} else {
			log.Printf("   Phase 6 (Overlay): skipped")
		}
		log.Printf("   Total: %v", totalDuration)
	}()
}

// ClassifyFramesSync is a helper that waits for classification to complete
func (h *CompleteAnalysisHandler) ClassifyFramesSync(ctx context.Context, framePaths []string) (*services.ClassificationResult, error) {
	// Submit job
	jobID, err := h.classificationService.SubmitJob(ctx, framePaths)
	if err != nil {
		return nil, err
	}

	// Poll for completion (with timeout)
	timeout := time.After(900 * time.Second) // 15 minute timeout (allows for longer OpenAI processing)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, fmt.Errorf("classification timeout after 15 minutes")
		case <-ticker.C:
			job, err := h.classificationService.GetJob(jobID)
			if err != nil || job == nil {
				continue // Job not found yet, keep polling
			}

			if job.Status == "completed" {
				return job.Result, nil
			}
			if job.Status == "failed" {
				return nil, fmt.Errorf("classification failed: %s", job.Error)
			}
		}
	}
}

// Helper to get classification list
func getClassificationList(result *services.ClassificationResult) []string {
	if result == nil {
		return []string{}
	}

	classMap := make(map[string]bool)
	for _, frameClass := range result.FrameMappings {
		classMap[frameClass.Action] = true
	}

	classList := []string{}
	for class := range classMap {
		classList = append(classList, class)
	}

	return classList
}

type agentTechniqueSummary struct {
	TechniqueName string             `json:"technique_name"`
	FrameCount    int                `json:"frame_count"`
	AvgMetrics    map[string]float64 `json:"avg_metrics"`
}

type agentSessionPayload struct {
	SessionID             string                  `json:"session_id"`
	AthleteName           string                  `json:"athlete_name"`
	SessionType           string                  `json:"session_type"`
	SessionDate           string                  `json:"session_date"`
	VideoFilename         string                  `json:"video_filename"`
	TotalFrames           int                     `json:"total_frames"`
	Techniques            []agentTechniqueSummary `json:"techniques"`
	ClassificationSummary map[string]int          `json:"classification_summary"`
}

func buildAgentSessionPayload(req *CompleteAnalysisRequest, videoFilename, sessionID string, totalFrames int, classificationResult *services.ClassificationResult, metricsResults []services.MetricsResponse) *agentSessionPayload {
	payload := &agentSessionPayload{
		SessionID:             sessionID,
		AthleteName:           req.AthleteName,
		SessionType:           req.SessionType,
		SessionDate:           req.SessionDate,
		VideoFilename:         videoFilename,
		TotalFrames:           totalFrames,
		Techniques:            aggregateMetricsForAgent(metricsResults),
		ClassificationSummary: summarizeClassifications(classificationResult),
	}
	return payload
}

// aggregateMetricsForTechnique aggregates metrics for a specific technique
func aggregateMetricsForTechnique(metrics []services.MetricsResponse, technique string) map[string]float64 {
	if len(metrics) == 0 {
		return make(map[string]float64)
	}

	metricTotals := make(map[string]float64)
	metricCounts := make(map[string]int)

	for _, m := range metrics {
		if m.Technique != technique {
			continue
		}
		for key, value := range m.Metrics {
			if numValue, ok := value.(float64); ok {
				metricTotals[key] += numValue
				metricCounts[key]++
			}
		}
	}

	avgMetrics := make(map[string]float64)
	for key, total := range metricTotals {
		if count := metricCounts[key]; count > 0 {
			avgMetrics[key] = total / float64(count)
		}
	}

	return avgMetrics
}

func aggregateMetricsForAgent(metrics []services.MetricsResponse) []agentTechniqueSummary {
	if len(metrics) == 0 {
		return nil
	}

	type accumulator struct {
		frameCount   int
		metricTotals map[string]float64
		metricCounts map[string]int
	}

	groups := make(map[string]*accumulator)

	for _, frame := range metrics {
		technique := frame.Technique
		if technique == "" {
			technique = "unknown"
		}

		acc, exists := groups[technique]
		if !exists {
			acc = &accumulator{
				metricTotals: make(map[string]float64),
				metricCounts: make(map[string]int),
			}
			groups[technique] = acc
		}

		acc.frameCount++

		for metricName, rawValue := range frame.Metrics {
			val, ok := toFloat64(rawValue)
			if !ok {
				continue
			}
			acc.metricTotals[metricName] += val
			acc.metricCounts[metricName]++
		}
	}

	results := make([]agentTechniqueSummary, 0, len(groups))
	for technique, acc := range groups {
		avgMetrics := make(map[string]float64)
		for metricName, total := range acc.metricTotals {
			count := acc.metricCounts[metricName]
			if count == 0 {
				continue
			}
			avgMetrics[metricName] = total / float64(count)
		}

		results = append(results, agentTechniqueSummary{
			TechniqueName: technique,
			FrameCount:    acc.frameCount,
			AvgMetrics:    avgMetrics,
		})
	}

	return results
}

func summarizeClassifications(result *services.ClassificationResult) map[string]int {
	summary := make(map[string]int)
	if result == nil {
		return summary
	}

	for _, frameClass := range result.FrameMappings {
		summary[frameClass.Action]++
	}
	return summary
}

func toFloat64(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

func (h *CompleteAnalysisHandler) generateAgentInsights(sessionID string, payload *agentSessionPayload) (string, error) {
	if payload == nil {
		return "", fmt.Errorf("session payload is nil")
	}

	// Check if Vercel agent service URL is configured
	agentServiceURL := os.Getenv("AGENT_SERVICE_URL")
	if agentServiceURL != "" {
		// Use Vercel serverless function
		return h.generateAgentInsightsVercel(sessionID, payload, agentServiceURL)
	}

	// Fallback to local Python script
	return h.generateAgentInsightsLocal(sessionID, payload)
}

func (h *CompleteAnalysisHandler) generateAgentInsightsVercel(sessionID string, payload *agentSessionPayload, serviceURL string) (string, error) {
	// Prepare request payload
	requestPayload := map[string]interface{}{
		"session_data": payload,
	}

	jsonData, err := json.Marshal(requestPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Call Vercel function
	resp, err := http.Post(serviceURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to call agent service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("agent service returned error %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode agent response: %w", err)
	}

	// Save response to file
	outputDir := filepath.Join("pipeline_test_output")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create agent output dir: %w", err)
	}
	outputPath := filepath.Join(outputDir, fmt.Sprintf("%s_agent_insights.json", sessionID))

	outputData := map[string]interface{}{
		"session_id":    sessionID,
		"generated_at":  time.Now().UTC().Format(time.RFC3339),
		"success":       result["success"],
		"insights":      result["insights"],
		"improvement_insights": result["insights"], // Also support this format
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(outputData); err != nil {
		return "", fmt.Errorf("failed to write output file: %w", err)
	}

	return outputPath, nil
}

func (h *CompleteAnalysisHandler) generateAgentInsightsLocal(sessionID string, payload *agentSessionPayload) (string, error) {
	sessionDataPath := filepath.Join(os.TempDir(), fmt.Sprintf("%s_session.json", sessionID))
	if err := writeAgentSessionPayload(sessionDataPath, payload); err != nil {
		return "", fmt.Errorf("failed to write session data: %w", err)
	}
	defer os.Remove(sessionDataPath)

	outputDir := filepath.Join("pipeline_test_output")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create agent output dir: %w", err)
	}
	outputPath := filepath.Join(outputDir, fmt.Sprintf("%s_agent_insights.json", sessionID))

	cmd := exec.Command("python3", "run_agent_standalone.py",
		"--session-data", sessionDataPath,
		"--output", outputPath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("agent script failed: %v (output: %s)", err, string(output[:min(400, len(output))]))
	}

	return outputPath, nil
}

func writeAgentSessionPayload(path string, payload *agentSessionPayload) error {
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
