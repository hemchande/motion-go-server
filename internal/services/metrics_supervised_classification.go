package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"time"
)

// MovementPattern represents detected movement patterns from pose analysis
type MovementPattern struct {
	FrameIndex      int     `json:"frame_index"`
	IsActive        bool    `json:"is_active"`        // True if significant movement detected
	IsTumbling      bool    `json:"is_tumbling"`      // True if tumbling pass detected
	LegMovement     bool    `json:"leg_movement"`     // True if legs are moving
	FlightPhase     bool    `json:"flight_phase"`     // True if in flight (no ground contact)
	Velocity        float64 `json:"velocity"`         // Overall body velocity
	LegVelocity     float64 `json:"leg_velocity"`     // Leg movement velocity
	TechniqueSpan   *Span   `json:"technique_span"`   // Detected technique span
	Confidence      float64 `json:"confidence"`        // Confidence in detection (0-1)
}

// Span represents a detected technique span
type Span struct {
	StartFrame int    `json:"start_frame"`
	EndFrame   int    `json:"end_frame"`
	Technique  string `json:"technique"`  // Detected technique type
	Confidence float64 `json:"confidence"` // Confidence in technique detection
}

// MetricsSupervisedClassifier uses pose metrics to detect technique spans
type MetricsSupervisedClassifier struct {
	metricsService *MetricsService
	httpClient     *http.Client
	prevKeypoints  []map[string]interface{} // Previous frame keypoints for velocity calculation
	prevMetrics    map[string]interface{}   // Previous frame metrics
}

// NewMetricsSupervisedClassifier creates a new metrics-supervised classifier
func NewMetricsSupervisedClassifier(metricsService *MetricsService) *MetricsSupervisedClassifier {
	return &MetricsSupervisedClassifier{
		metricsService: metricsService,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// DetectTechniqueSpans analyzes frames using pose metrics to detect technique spans
// This runs BEFORE OpenAI classification to identify active movement periods
func (msc *MetricsSupervisedClassifier) DetectTechniqueSpans(framePaths []string, fps float64) ([]Span, []MovementPattern, error) {
	log.Printf("🔍 Metrics-supervised classification: Analyzing %d frames for movement patterns...", len(framePaths))

	patterns := make([]MovementPattern, 0, len(framePaths))
	spans := make([]Span, 0)

	// Analyze frames in batches to detect movement patterns
	batchSize := 10
	for i := 0; i < len(framePaths); i += batchSize {
		end := i + batchSize
		if end > len(framePaths) {
			end = len(framePaths)
		}

		batchPatterns, err := msc.analyzeBatch(framePaths[i:end], i, fps)
		if err != nil {
			log.Printf("⚠️ Error analyzing batch %d-%d: %v", i, end, err)
			continue
		}

		patterns = append(patterns, batchPatterns...)
		
		// Keep last frame's keypoints for next batch (for velocity calculation)
		if len(batchPatterns) > 0 {
			// Store last frame's keypoints from this batch
			// We'll need to extract them from the last pattern
			// For now, keep previous frame data for cross-batch velocity
		}
	}

	// Detect technique spans from movement patterns
	spans = msc.detectSpansFromPatterns(patterns, fps)
	
	// Reset previous frame data after all batches are processed
	msc.prevKeypoints = nil
	msc.prevMetrics = nil

	log.Printf("✅ Detected %d technique spans from movement analysis", len(spans))
	return spans, patterns, nil
}

// analyzeBatch analyzes a batch of frames for movement patterns
func (msc *MetricsSupervisedClassifier) analyzeBatch(framePaths []string, startIndex int, fps float64) ([]MovementPattern, error) {
	patterns := make([]MovementPattern, 0, len(framePaths))

	for i, framePath := range framePaths {
		frameIndex := startIndex + i
		pattern, err := msc.analyzeFrame(framePath, frameIndex, fps)
		if err != nil {
			// Continue with default pattern if analysis fails
			pattern = MovementPattern{
				FrameIndex: frameIndex,
				IsActive:   false,
				Confidence: 0.0,
			}
		}
		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

// analyzeFrame analyzes a single frame for movement patterns using HRNet metrics
func (msc *MetricsSupervisedClassifier) analyzeFrame(framePath string, frameIndex int, fps float64) (MovementPattern, error) {
	// Call HRNet metrics server to get pose data
	// We use a lightweight call that just gets keypoints for movement detection
	keypoints, velocity, legVelocity, flightPhase, err := msc.getPoseMetrics(framePath, frameIndex)
	if err != nil {
		return MovementPattern{}, err
	}

	// Determine if frame shows active movement
	isActive := velocity > 0.05 || legVelocity > 0.03 // Thresholds for significant movement
	isTumbling := velocity > 0.15 && legVelocity > 0.08 // High velocity = tumbling
	legMovement := legVelocity > 0.03

	// Use keypoints to detect if person is in frame
	hasPerson := len(keypoints) > 0

	pattern := MovementPattern{
		FrameIndex:  frameIndex,
		IsActive:    isActive && hasPerson,
		IsTumbling:  isTumbling && hasPerson,
		LegMovement: legMovement && hasPerson,
		FlightPhase: flightPhase,
		Velocity:    velocity,
		LegVelocity: legVelocity,
		Confidence:  0.7, // Base confidence
	}

	// Increase confidence if multiple indicators agree
	if isActive && legMovement && hasPerson {
		pattern.Confidence = 0.9
	}

	return pattern, nil
}

// getPoseMetrics calls HRNet metrics server to get pose data for movement detection
func (msc *MetricsSupervisedClassifier) getPoseMetrics(framePath string, frameIndex int) ([]map[string]interface{}, float64, float64, bool, error) {
	// Read frame file and encode to base64
	frameData, err := readFrameFile(framePath)
	if err != nil {
		return nil, 0, 0, false, err
	}

	// Call HRNet metrics server with minimal request (just for pose detection)
	metricsURL := msc.metricsService.baseURL
	if metricsURL == "" {
		return nil, 0, 0, false, fmt.Errorf("metrics server URL not configured")
	}

	// Create minimal request for movement detection
	requestBody := map[string]interface{}{
		"frame_number": frameIndex,
		"technique":    "unknown", // We don't know technique yet
		"fps":          30.0,
		"image_base64": frameData,
	}

	jsonData, _ := json.Marshal(map[string]interface{}{
		"frames": []map[string]interface{}{requestBody},
	})
	req, err := http.NewRequest("POST", metricsURL+"/metrics/analyze", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, 0, 0, false, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := msc.httpClient.Do(req)
	if err != nil {
		return nil, 0, 0, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, 0, 0, false, fmt.Errorf("metrics server returned status %d", resp.StatusCode)
	}

	// Response is a list of MetricsResponse objects
	var metricsRespList []MetricsResponse
	if err := json.NewDecoder(resp.Body).Decode(&metricsRespList); err != nil {
		return nil, 0, 0, false, err
	}
	
	if len(metricsRespList) == 0 {
		return nil, 0, 0, false, fmt.Errorf("empty response from metrics server")
	}
	
	metricsResp := metricsRespList[0]

	// Extract keypoints and metrics
	keypoints := metricsResp.Keypoints
	if keypoints == nil {
		keypoints = []map[string]interface{}{}
	}
	metrics := metricsResp.Metrics
	if metrics == nil {
		metrics = make(map[string]interface{})
	}

	// Calculate velocity from keypoint movement (compare with previous frame)
	velocity := 0.0
	legVelocity := 0.0
	flightPhase := false

	if len(keypoints) > 0 && len(msc.prevKeypoints) > 0 {
		// Calculate velocity from keypoint displacement
		velocity = msc.calculateVelocity(keypoints, msc.prevKeypoints)
		legVelocity = msc.calculateLegVelocity(keypoints, msc.prevKeypoints)
	}

	// Detect flight phase from keypoint positions and metrics
	flightPhase = msc.detectFlightPhase(keypoints, metrics)

	// Update previous frame data
	msc.prevKeypoints = keypoints
	msc.prevMetrics = metrics

	return keypoints, velocity, legVelocity, flightPhase, nil
}

// detectSpansFromPatterns analyzes movement patterns to detect technique spans
func (msc *MetricsSupervisedClassifier) detectSpansFromPatterns(patterns []MovementPattern, fps float64) []Span {
	spans := make([]Span, 0)

	if len(patterns) == 0 {
		return spans
	}

	// Detect continuous active periods (technique spans)
	inSpan := false
	spanStart := 0
	minSpanFrames := int(fps * 0.3) // Minimum 0.3 seconds for a technique

	for i, pattern := range patterns {
		if pattern.IsActive && !inSpan {
			// Start of new span
			spanStart = i
			inSpan = true
		} else if !pattern.IsActive && inSpan {
			// End of span
			spanLength := i - spanStart
			if spanLength >= minSpanFrames {
				// Determine technique type from movement characteristics
				technique := msc.classifySpanTechnique(patterns[spanStart:i])
				confidence := msc.calculateSpanConfidence(patterns[spanStart:i])

				spans = append(spans, Span{
					StartFrame: spanStart,
					EndFrame:   i - 1,
					Technique:  technique,
					Confidence: confidence,
				})
			}
			inSpan = false
		}
	}

	// Handle span that extends to end of video
	if inSpan {
		spanLength := len(patterns) - spanStart
		if spanLength >= minSpanFrames {
			technique := msc.classifySpanTechnique(patterns[spanStart:])
			confidence := msc.calculateSpanConfidence(patterns[spanStart:])

			spans = append(spans, Span{
				StartFrame: spanStart,
				EndFrame:   len(patterns) - 1,
				Technique:  technique,
				Confidence: confidence,
			})
		}
	}

	return spans
}

// calculateVelocity calculates velocity from keypoint displacement between frames
func (msc *MetricsSupervisedClassifier) calculateVelocity(currKeypoints, prevKeypoints []map[string]interface{}) float64 {
	if len(currKeypoints) == 0 || len(prevKeypoints) == 0 {
		return 0.0
	}

	// Key joints for body velocity calculation
	bodyJoints := []string{"left_hip", "right_hip", "left_shoulder", "right_shoulder"}
	
	var totalDisplacement float64
	var count int

	for _, jointName := range bodyJoints {
		currKP := msc.findKeypoint(currKeypoints, jointName)
		prevKP := msc.findKeypoint(prevKeypoints, jointName)
		
		if currKP != nil && prevKP != nil {
			currX, currXOk := currKP["x"].(float64)
			currY, currYOk := currKP["y"].(float64)
			prevX, prevXOk := prevKP["x"].(float64)
			prevY, prevYOk := prevKP["y"].(float64)
			
			if currXOk && currYOk && prevXOk && prevYOk {
				dx := currX - prevX
				dy := currY - prevY
				displacement := math.Sqrt(dx*dx + dy*dy)
				totalDisplacement += displacement
				count++
			}
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalDisplacement / float64(count)
}

// calculateLegVelocity calculates leg velocity from ankle/knee movement
func (msc *MetricsSupervisedClassifier) calculateLegVelocity(currKeypoints, prevKeypoints []map[string]interface{}) float64 {
	if len(currKeypoints) == 0 || len(prevKeypoints) == 0 {
		return 0.0
	}

	legJoints := []string{"left_ankle", "right_ankle", "left_knee", "right_knee"}
	
	var totalDisplacement float64
	var count int

	for _, jointName := range legJoints {
		currKP := msc.findKeypoint(currKeypoints, jointName)
		prevKP := msc.findKeypoint(prevKeypoints, jointName)
		
		if currKP != nil && prevKP != nil {
			currX, currXOk := currKP["x"].(float64)
			currY, currYOk := currKP["y"].(float64)
			prevX, prevXOk := prevKP["x"].(float64)
			prevY, prevYOk := prevKP["y"].(float64)
			
			if currXOk && currYOk && prevXOk && prevYOk {
				dx := currX - prevX
				dy := currY - prevY
				displacement := math.Sqrt(dx*dx + dy*dy)
				totalDisplacement += displacement
				count++
			}
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalDisplacement / float64(count)
}

// detectFlightPhase detects if person is in flight phase
func (msc *MetricsSupervisedClassifier) detectFlightPhase(keypoints []map[string]interface{}, metrics map[string]interface{}) bool {
	// Method 1: Check height_from_beam metric
	if heightVal, ok := metrics["height_from_beam"].(float64); ok {
		if heightVal > 0.15 { // Significant height indicates flight
			return true
		}
	}

	// Method 2: Check hip position relative to ankles
	hipKP := msc.findKeypoint(keypoints, "left_hip")
	if hipKP == nil {
		hipKP = msc.findKeypoint(keypoints, "right_hip")
	}
	
	ankleKP := msc.findKeypoint(keypoints, "left_ankle")
	if ankleKP == nil {
		ankleKP = msc.findKeypoint(keypoints, "right_ankle")
	}

	if hipKP != nil && ankleKP != nil {
		hipY, hipOk := hipKP["y"].(float64)
		ankleY, ankleOk := ankleKP["y"].(float64)
		
		if hipOk && ankleOk {
			// Lower y = higher on screen
			// If hip is significantly higher than ankle, person is inverted (flight)
			if hipY < ankleY-0.1 {
				return true
			}
		}
	}

	// Method 3: Check hip_height_norm metric
	if hipHeight, ok := metrics["hip_height_norm"].(float64); ok {
		if hipHeight > 0.6 { // High hip position indicates flight
			return true
		}
	}

	return false
}

// findKeypoint finds a keypoint by name
func (msc *MetricsSupervisedClassifier) findKeypoint(keypoints []map[string]interface{}, name string) map[string]interface{} {
	for _, kp := range keypoints {
		if kpName, ok := kp["name"].(string); ok && kpName == name {
			return kp
		}
	}
	return nil
}

// classifySpanTechnique classifies technique type using metrics-based scoring (no filename dependency)
func (msc *MetricsSupervisedClassifier) classifySpanTechnique(spanPatterns []MovementPattern) string {
	if len(spanPatterns) == 0 {
		return "unknown"
	}

	// Get metrics for all frames in span (need to call metrics service)
	// For now, use movement characteristics
	tumblingCount := 0
	flightCount := 0
	legMovementCount := 0
	highVelocityCount := 0

	for _, p := range spanPatterns {
		if p.IsTumbling {
			tumblingCount++
		}
		if p.FlightPhase {
			flightCount++
		}
		if p.LegMovement {
			legMovementCount++
		}
		if p.Velocity > 0.15 {
			highVelocityCount++
		}
	}

	total := len(spanPatterns)
	flightRatio := float64(flightCount) / float64(total)
	rotationRatio := float64(tumblingCount) / float64(total)
	legMovementRatio := float64(legMovementCount) / float64(total)
	highVelocityRatio := float64(highVelocityCount) / float64(total)

	// Technique scoring (similar to Python version, but simplified without metrics)
	techniqueScores := make(map[string]int)

	// 1. BACK HANDSPRING - Flight + rotation + high velocity
	handspringScore := 0
	if flightRatio > 0.2 {
		handspringScore += 2
	}
	if rotationRatio > 0.2 {
		handspringScore += 2
	}
	if highVelocityRatio > 0.3 {
		handspringScore += 2
	}
	if legMovementRatio < 0.3 { // Not primarily leg movement
		handspringScore += 1
	}
	techniqueScores["bb_back_handspring"] = handspringScore

	// 2. AERIAL - High flight + moderate velocity
	aerialScore := 0
	if flightRatio > 0.3 {
		aerialScore += 3
	}
	if highVelocityRatio > 0.2 && highVelocityRatio < 0.5 {
		aerialScore += 2
	}
	if legMovementRatio < 0.3 {
		aerialScore += 1
	}
	techniqueScores["bb_front_aerial"] = aerialScore
	techniqueScores["bb_side_aerial"] = aerialScore

	// 3. SALTO - Very high flight + high velocity + rotation
	saltoScore := 0
	if flightRatio > 0.4 {
		saltoScore += 3
	}
	if highVelocityRatio > 0.4 {
		saltoScore += 2
	}
	if rotationRatio > 0.3 {
		saltoScore += 2
	}
	techniqueScores["bb_salto_backward"] = saltoScore

	// 4. LEAP/JUMP - Leg movement + moderate flight
	leapScore := 0
	if legMovementRatio > 0.5 {
		leapScore += 3
	}
	if flightRatio > 0.2 && flightRatio < 0.5 {
		leapScore += 2
	}
	if highVelocityRatio < 0.3 { // Not high velocity
		leapScore += 1
	}
	techniqueScores["bb_split_jump"] = leapScore
	techniqueScores["bb_ring_jump"] = leapScore

	// 5. TUMBLING PASS - High velocity + rotation
	if tumblingCount > total/2 {
		return "tumbling_pass"
	}

	// Find best scoring technique
	bestTechnique := "active_skill"
	bestScore := 0
	for tech, score := range techniqueScores {
		if score > bestScore {
			bestScore = score
			bestTechnique = tech
		}
	}

	// Only return specific technique if score is high enough
	if bestScore >= 4 {
		return bestTechnique
	}

	// Fallback to generic categories
	if flightRatio > 0.3 {
		return "aerial_skill"
	}
	if legMovementRatio > 0.5 {
		return "leap_jump"
	}

	return "active_skill"
}

// calculateSpanConfidence calculates confidence in detected span
func (msc *MetricsSupervisedClassifier) calculateSpanConfidence(spanPatterns []MovementPattern) float64 {
	if len(spanPatterns) == 0 {
		return 0.0
	}

	// Average confidence of patterns in span
	totalConfidence := 0.0
	for _, p := range spanPatterns {
		totalConfidence += p.Confidence
	}

	return totalConfidence / float64(len(spanPatterns))
}

// readFrameFile reads a frame file and returns base64 encoded data
func readFrameFile(framePath string) (string, error) {
	data, err := os.ReadFile(framePath)
	if err != nil {
		return "", fmt.Errorf("failed to read frame file: %w", err)
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

