package services

import (
	"fmt"
	"log"
	"math"
	"sort"
)

// ExecutionPhase represents a detected execution phase
type ExecutionPhase struct {
	StartFrame    int     `json:"start_frame"`
	EndFrame      int     `json:"end_frame"`
	StartTime     float64 `json:"start_time"`
	EndTime       float64 `json:"end_time"`
	Duration      float64 `json:"duration"`
	Phase         string  `json:"phase"` // preparation, execution, completion
	Velocity      float64 `json:"velocity"`
	Acceleration  float64 `json:"acceleration"`
}

// MotionDataPoint represents motion metrics for a single frame
type MotionDataPoint struct {
	FrameIndex    int     `json:"frame_index"`
	Timestamp     float64 `json:"timestamp"`
	TotalVelocity float64 `json:"total_velocity"`
	BodyVelocity  float64 `json:"body_velocity"`
	LegVelocity   float64 `json:"leg_velocity"`
	Acceleration  float64 `json:"acceleration"`
	Keypoints     []map[string]interface{} `json:"keypoints,omitempty"`
}

// ExecutionPhaseDetector detects execution phases from motion data
type ExecutionPhaseDetector struct {
	metricsService *MetricsService
}

// NewExecutionPhaseDetector creates a new execution phase detector
func NewExecutionPhaseDetector(metricsService *MetricsService) *ExecutionPhaseDetector {
	return &ExecutionPhaseDetector{
		metricsService: metricsService,
	}
}

// DetectExecutionPhases analyzes motion data to detect execution start and stop
func (epd *ExecutionPhaseDetector) DetectExecutionPhases(
	framePaths []string,
	fps float64,
) (*ExecutionPhase, []MotionDataPoint, error) {
	log.Printf("🔍 Detecting execution phases from %d frames (fps: %.1f)", len(framePaths), fps)

	// Step 1: Extract motion data from frames
	motionData, err := epd.extractMotionData(framePaths, fps)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to extract motion data: %w", err)
	}

	if len(motionData) < 3 {
		return nil, motionData, fmt.Errorf("insufficient motion data: %d frames", len(motionData))
	}

	// Step 2: Calculate velocities and accelerations
	epd.calculateVelocitiesAndAccelerations(motionData)

	// Step 3: Smooth signals
	velocities := epd.smoothSignal(epd.getVelocities(motionData), 5)
	accelerations := epd.smoothSignal(epd.getAccelerations(motionData), 3)

	// Step 4: Detect execution phase
	executionPhase := epd.detectExecutionPhase(motionData, velocities, accelerations, fps)

	return executionPhase, motionData, nil
}

// extractMotionData extracts motion metrics from frames using HRNet
func (epd *ExecutionPhaseDetector) extractMotionData(framePaths []string, fps float64) ([]MotionDataPoint, error) {
	motionData := make([]MotionDataPoint, 0, len(framePaths))

	for i, framePath := range framePaths {
		// Get metrics for this frame
		metricsResp, err := epd.metricsService.GetMetricsForFrame(framePath, "unknown", i, fps)
		if err != nil {
			log.Printf("⚠️ Failed to get metrics for frame %d: %v", i, err)
			// Continue with zero velocity
			motionData = append(motionData, MotionDataPoint{
				FrameIndex:    i,
				Timestamp:     float64(i) / fps,
				TotalVelocity: 0.0,
				BodyVelocity:  0.0,
				LegVelocity:   0.0,
			})
			continue
		}

		// Calculate velocity from keypoints (simplified - would need previous frame for real velocity)
		velocity := epd.calculateFrameVelocity(metricsResp.Keypoints)

		motionData = append(motionData, MotionDataPoint{
			FrameIndex:    i,
			Timestamp:     float64(i) / fps,
			TotalVelocity: velocity,
			BodyVelocity:  velocity * 0.7, // Estimate
			LegVelocity:   velocity * 0.3, // Estimate
			Keypoints:     metricsResp.Keypoints,
		})
	}

	return motionData, nil
}

// calculateFrameVelocity estimates velocity from keypoint positions
// This is a simplified version - real velocity requires comparing with previous frame
func (epd *ExecutionPhaseDetector) calculateFrameVelocity(keypoints []map[string]interface{}) float64 {
	if len(keypoints) == 0 {
		return 0.0
	}

	// Calculate spread of keypoints as a proxy for movement
	var sumX, sumY float64
	var count int

	for _, kp := range keypoints {
		x, okX := kp["x"].(float64)
		y, okY := kp["y"].(float64)
		if okX && okY && x > 0 && y > 0 {
			sumX += x
			sumY += y
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	// Use variance as a proxy for movement
	meanX := sumX / float64(count)
	meanY := sumY / float64(count)

	var variance float64
	for _, kp := range keypoints {
		x, okX := kp["x"].(float64)
		y, okY := kp["y"].(float64)
		if okX && okY && x > 0 && y > 0 {
			dx := x - meanX
			dy := y - meanY
			variance += dx*dx + dy*dy
		}
	}

	return math.Sqrt(variance / float64(count))
}

// calculateVelocitiesAndAccelerations calculates velocities and accelerations from motion data
func (epd *ExecutionPhaseDetector) calculateVelocitiesAndAccelerations(motionData []MotionDataPoint) {
	for i := 1; i < len(motionData); i++ {
		prev := motionData[i-1]
		curr := motionData[i]

		dt := curr.Timestamp - prev.Timestamp
		if dt > 0 {
			// Calculate velocity change
			dv := curr.TotalVelocity - prev.TotalVelocity
			acceleration := dv / dt
			motionData[i].Acceleration = acceleration
		}
	}
}

// smoothSignal applies moving average smoothing
func (epd *ExecutionPhaseDetector) smoothSignal(values []float64, windowSize int) []float64 {
	if len(values) < windowSize {
		return values
	}

	smoothed := make([]float64, len(values))
	for i := range values {
		start := i - windowSize/2
		if start < 0 {
			start = 0
		}
		end := i + windowSize/2 + 1
		if end > len(values) {
			end = len(values)
		}
		
		var sum float64
		for j := start; j < end; j++ {
			sum += values[j]
		}
		smoothed[i] = sum / float64(end-start)
	}

	return smoothed
}

// detectExecutionPhase detects execution start and stop using velocity-based analysis
func (epd *ExecutionPhaseDetector) detectExecutionPhase(
	motionData []MotionDataPoint,
	velocities []float64,
	accelerations []float64,
	fps float64,
) *ExecutionPhase {
	if len(velocities) == 0 {
		return nil
	}

	// Find peak velocity
	peakIdx := 0
	peakVel := velocities[0]
	for i, v := range velocities {
		if v > peakVel {
			peakVel = v
			peakIdx = i
		}
	}

	// Calculate thresholds
	velocityMean := epd.mean(velocities)
	velocityStd := epd.std(velocities, velocityMean)
	velocityThreshold := velocityMean + 0.3*velocityStd
	peakBasedThreshold := peakVel * 0.35

	// Use the lower threshold
	threshold := math.Min(velocityThreshold, peakBasedThreshold)

	// Find periods above threshold
	aboveThreshold := make([]bool, len(velocities))
	for i, v := range velocities {
		aboveThreshold[i] = v > threshold
	}

	// Find period containing peak
	var executionStart, executionStop int
	inPeriod := false
	periodStart := 0

	for i, isHigh := range aboveThreshold {
		if isHigh && !inPeriod {
			periodStart = i
			inPeriod = true
		} else if !isHigh && inPeriod {
			// Check if this period contains the peak
			if periodStart <= peakIdx && i > peakIdx {
				executionStart = periodStart
				executionStop = i - 1
				break
			}
			inPeriod = false
		}
	}

	// Handle period extending to end
	if inPeriod && periodStart <= peakIdx {
		executionStart = periodStart
		executionStop = len(velocities) - 1
	}

	// Extend stop detection
	baselineVel := epd.percentile(velocities, 10)
	stopThreshold := math.Max(baselineVel*2.0, peakVel*0.15)

	for i := executionStop + 1; i < len(velocities); i++ {
		if velocities[i] < stopThreshold {
			// Check if sustained
			lookAhead := 6
			if lookAhead > len(velocities)-i {
				lookAhead = len(velocities) - i
			}
			lowCount := 0
			for j := i; j < i+lookAhead && j < len(velocities); j++ {
				if velocities[j] < stopThreshold*1.3 {
					lowCount++
				}
			}
			if lowCount >= int(float64(lookAhead)*0.65) {
				executionStop = i
				break
			}
		}
	}

	// Ensure minimum duration (2.0s for back handsprings, etc.)
	startTimestamp := motionData[executionStart].Timestamp
	targetStopTimestamp := startTimestamp + 2.0

	// Find frame closest to target timestamp
	minStopFrame := executionStop
	minTimestampDiff := math.Abs(motionData[executionStop].Timestamp - targetStopTimestamp)

	for i := executionStop; i < len(motionData); i++ {
		timestampDiff := math.Abs(motionData[i].Timestamp - targetStopTimestamp)
		if timestampDiff < minTimestampDiff {
			minTimestampDiff = timestampDiff
			minStopFrame = i
		}
		if motionData[i].Timestamp > targetStopTimestamp+0.2 {
			break
		}
	}

	executionStop = minStopFrame

	// Create execution phase
	if executionStart < len(motionData) && executionStop < len(motionData) {
		startData := motionData[executionStart]
		stopData := motionData[executionStop]

		return &ExecutionPhase{
			StartFrame:   executionStart,
			EndFrame:     executionStop,
			StartTime:    startData.Timestamp,
			EndTime:      stopData.Timestamp,
			Duration:     stopData.Timestamp - startData.Timestamp,
			Phase:        "execution",
			Velocity:     velocities[executionStart],
			Acceleration: accelerations[executionStart],
		}
	}

	return nil
}

// Helper functions
func (epd *ExecutionPhaseDetector) getVelocities(motionData []MotionDataPoint) []float64 {
	velocities := make([]float64, len(motionData))
	for i, m := range motionData {
		velocities[i] = m.TotalVelocity
	}
	return velocities
}

func (epd *ExecutionPhaseDetector) getAccelerations(motionData []MotionDataPoint) []float64 {
	accelerations := make([]float64, len(motionData))
	for i, m := range motionData {
		accelerations[i] = m.Acceleration
	}
	return accelerations
}

func (epd *ExecutionPhaseDetector) mean(values []float64) float64 {
	if len(values) == 0 {
		return 0.0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func (epd *ExecutionPhaseDetector) std(values []float64, mean float64) float64 {
	if len(values) == 0 {
		return 0.0
	}
	var sumSqDiff float64
	for _, v := range values {
		diff := v - mean
		sumSqDiff += diff * diff
	}
	return math.Sqrt(sumSqDiff / float64(len(values)))
}

func (epd *ExecutionPhaseDetector) percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0.0
	}
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	idx := int(float64(len(sorted)) * p / 100.0)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}


