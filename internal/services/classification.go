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
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gymnastics-go-server/internal/models"
)

// FineGymClasses contains SIMPLIFIED gymnastics technique classifications
// Focused on common beam skills for better accuracy
var FineGymClasses = map[int]string{
	0: "transition",

	// AERIALS (no hands)
	1: "bb_front_aerial",
	2: "bb_side_aerial",

	// FLICFLACS / BACK HANDSPRINGS (with hands)
	3: "bb_back_handspring",
	4: "bb_flicflac",

	// SALTOS (flips with no hands)
	5: "bb_salto_forward",
	6: "bb_salto_backward",

	// JUMPS & LEAPS
	7:  "bb_split_leap",
	8:  "bb_split_jump",
	9:  "bb_ring_jump",
	10: "bb_ring_leap",
	11: "bb_straddle_jump",

	// SALTOS - SPECIFIC POSITIONS
	15: "bb_salto_backward_layout", // Layout position (stretched - advanced)
	16: "bb_back_tuck",             // Back salto in tucked position (knees to chest)

	// TURNS
	12: "bb_pirouette",
	13: "bb_wolf_turn",
	14: "bb_turn_360",

	// FLOOR SKILLS (for reference)
	20: "fx_front_aerial",
	21: "fx_side_aerial",
	22: "fx_back_handspring",
	23: "fx_salto_forward",
	24: "fx_salto_backward",
	25: "fx_double_salto_backward",
}

// ClassificationJob represents a frame classification job
type ClassificationJob struct {
	JobID          string                `json:"job_id"`
	FramePaths     []string              `json:"frame_paths"`
	Status         string                `json:"status"` // pending, processing, completed, failed
	Result         *ClassificationResult `json:"result,omitempty"`
	Error          string                `json:"error,omitempty"`
	CreatedAt      time.Time             `json:"created_at"`
	CompletedAt    *time.Time            `json:"completed_at,omitempty"`
	ProcessingTime float64               `json:"processing_time_ms,omitempty"`
}

// ClassificationResult contains the classification output
type ClassificationResult struct {
	FrameMappings  map[string]FrameClassification `json:"frame_mappings"`
	BatchResults   []BatchResult                  `json:"batch_results"`
	TotalFrames    int                            `json:"total_frames"`
	BatchCount     int                            `json:"batch_count"`
	AverageBatchMs float64                        `json:"avg_batch_ms"`
}

// FrameClassification represents a single frame's classification
type FrameClassification struct {
	FrameName string `json:"frame_name"`
	Action    string `json:"action"`
	ClassID   int    `json:"class_id"`
}

// BatchResult represents results from processing one batch
type BatchResult struct {
	BatchNum        int                   `json:"batch_num"`
	FrameNames      []string              `json:"frame_names"`
	Classifications []FrameClassification `json:"classifications"`
	ProcessingMs    float64               `json:"processing_ms"`
}

// OpenAIRequest represents the structure for OpenAI Vision API request
type OpenAIRequest struct {
	Model       string          `json:"model"`
	Messages    []OpenAIMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens"`
	Temperature float64         `json:"temperature"`
}

// OpenAIMessage represents a message in the OpenAI API
type OpenAIMessage struct {
	Role    string        `json:"role"`
	Content []interface{} `json:"content"`
}

// OpenAITextContent represents text content
type OpenAITextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// OpenAIImageContent represents image content
type OpenAIImageContent struct {
	Type     string               `json:"type"`
	ImageURL OpenAIImageURLDetail `json:"image_url"`
}

// OpenAIImageURLDetail contains the image URL
type OpenAIImageURLDetail struct {
	URL string `json:"url"`
}

// OpenAIResponse represents the response from OpenAI
type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// RateLimiter implements a token bucket rate limiter
type RateLimiter struct {
	tokens     chan struct{}
	refillRate time.Duration
	maxTokens  int
	mu         sync.Mutex
	lastRefill time.Time
}

// NewRateLimiter creates a new rate limiter
// rpm: requests per minute
// burst: maximum concurrent requests allowed
func NewRateLimiter(rpm int, burst int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, burst),
		refillRate: time.Minute / time.Duration(rpm),
		maxTokens:  burst,
		lastRefill: time.Now(),
	}

	// Fill initial tokens
	for i := 0; i < burst; i++ {
		rl.tokens <- struct{}{}
	}

	// Start refill goroutine
	go rl.refill()

	return rl
}

// refill continuously refills tokens at the specified rate
func (rl *RateLimiter) refill() {
	ticker := time.NewTicker(rl.refillRate)
	defer ticker.Stop()

	for range ticker.C {
		select {
		case rl.tokens <- struct{}{}:
			// Token added
		default:
			// Bucket full, skip
		}
	}
}

// Wait blocks until a token is available
func (rl *RateLimiter) Wait() {
	<-rl.tokens
}

// ClassificationService handles asynchronous frame classification
type ClassificationService struct {
	apiKey                      string
	jobs                        map[string]*ClassificationJob
	jobsMutex                   sync.RWMutex
	jobQueue                    chan *ClassificationJob
	workerPool                  int
	batchSize                   int
	httpClient                  *http.Client
	cache                       map[string]*ClassificationResult
	cacheMutex                  sync.RWMutex
	dbService                   DatabaseServiceInterface     // MongoDB service interface
	rateLimiter                 *RateLimiter                 // Global rate limiter for OpenAI API
	metricsSupervisedClassifier *MetricsSupervisedClassifier // Metrics-supervised pre-classifier
	executionPhaseDetector      *ExecutionPhaseDetector      // Execution phase detector
}

// NewClassificationService creates a new classification service
func NewClassificationService(apiKey string, workerPool int) *ClassificationService {
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}

	// Rate limiter: 50 RPM with burst of 10 concurrent requests
	// Conservative to avoid hitting rate limits (Tier 1 is 60 RPM)
	// Burst allows for concurrent workers while respecting overall rate
	rateLimiter := NewRateLimiter(50, 10)

	service := &ClassificationService{
		apiKey:      apiKey,
		jobs:        make(map[string]*ClassificationJob),
		jobQueue:    make(chan *ClassificationJob, 100),
		workerPool:  workerPool,
		batchSize:   5, // Optimized: Smaller batches = faster individual responses
		rateLimiter: rateLimiter,
		httpClient: &http.Client{
			Timeout: 180 * time.Second, // Increased from 120s to 180s for slower responses
		},
		cache: make(map[string]*ClassificationResult),
	}

	// Start worker goroutines
	for i := 0; i < workerPool; i++ {
		go service.worker(i)
	}

	log.Printf("🎯 Classification service started with %d workers", workerPool)
	log.Printf("🚦 Rate limiter: 50 RPM, burst: 10 concurrent")
	return service
}

// SetMetricsService sets the metrics service for metrics-supervised classification
func (cs *ClassificationService) SetMetricsService(metricsService *MetricsService) {
	cs.metricsSupervisedClassifier = NewMetricsSupervisedClassifier(metricsService)
	cs.executionPhaseDetector = NewExecutionPhaseDetector(metricsService)
	log.Println("✅ Metrics-supervised classifier and execution phase detector initialized")
}

// SetDatabaseService sets the database service for saving results
func (cs *ClassificationService) SetDatabaseService(dbService DatabaseServiceInterface) {
	cs.dbService = dbService
	log.Println("✅ Database service connected to classification service")
}

// SubmitJob submits a new classification job
func (cs *ClassificationService) SubmitJob(ctx context.Context, framePaths []string) (string, error) {
	jobID := fmt.Sprintf("job_%d", time.Now().UnixNano())

	job := &ClassificationJob{
		JobID:      jobID,
		FramePaths: framePaths,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	cs.jobsMutex.Lock()
	cs.jobs[jobID] = job
	cs.jobsMutex.Unlock()

	// Send to queue (non-blocking with context)
	select {
	case cs.jobQueue <- job:
		log.Printf("📋 Job %s queued with %d frames", jobID, len(framePaths))
	case <-ctx.Done():
		return "", fmt.Errorf("context cancelled while queuing job")
	default:
		return "", fmt.Errorf("job queue is full")
	}

	return jobID, nil
}

// worker processes classification jobs from the queue
func (cs *ClassificationService) worker(workerID int) {
	log.Printf("👷 Worker %d started", workerID)

	for job := range cs.jobQueue {
		log.Printf("👷 Worker %d processing job %s", workerID, job.JobID)

		// Update job status
		cs.updateJobStatus(job.JobID, "processing")

		startTime := time.Now()

		// STEP 1: Execution phase detection (if available)
		// This identifies the execution window to focus classification on active frames
		var executionPhase *ExecutionPhase
		var framesToClassify []string
		if cs.executionPhaseDetector != nil {
			log.Printf("🔍 [%s] Step 1: Detecting execution phases...", job.JobID)
			phase, _, err := cs.executionPhaseDetector.DetectExecutionPhases(job.FramePaths, 30.0) // Default 30 fps
			if err != nil {
				log.Printf("⚠️ [%s] Execution phase detection failed: %v (classifying all frames)", job.JobID, err)
				framesToClassify = job.FramePaths
			} else if phase != nil {
				executionPhase = phase
				log.Printf("✅ [%s] Execution phase detected: frames %d-%d (%.2fs-%.2fs, duration: %.2fs)",
					job.JobID, phase.StartFrame, phase.EndFrame, phase.StartTime, phase.EndTime, phase.Duration)

				// Focus classification on execution phase frames (with some padding)
				startIdx := phase.StartFrame - 5
				if startIdx < 0 {
					startIdx = 0
				}
				endIdx := phase.EndFrame + 5
				if endIdx >= len(job.FramePaths) {
					endIdx = len(job.FramePaths) - 1
				}
				framesToClassify = job.FramePaths[startIdx : endIdx+1]
				log.Printf("📊 [%s] Classifying %d frames (execution phase + padding) out of %d total",
					job.JobID, len(framesToClassify), len(job.FramePaths))
			} else {
				framesToClassify = job.FramePaths
			}
		} else {
			framesToClassify = job.FramePaths
		}

		// STEP 2: Metrics-supervised pre-classification (if available)
		// This detects technique spans using pose movement patterns BEFORE OpenAI
		var detectedSpans []Span
		if cs.metricsSupervisedClassifier != nil {
			log.Printf("🔍 [%s] Step 2: Metrics-supervised span detection...", job.JobID)
			spans, _, err := cs.metricsSupervisedClassifier.DetectTechniqueSpans(framesToClassify, 30.0)
			if err != nil {
				log.Printf("⚠️ [%s] Metrics-supervised detection failed: %v (continuing with OpenAI)", job.JobID, err)
			} else {
				detectedSpans = spans
				log.Printf("✅ [%s] Detected %d technique spans from movement analysis", job.JobID, len(detectedSpans))

				// Log detected spans
				for _, span := range detectedSpans {
					log.Printf("   📍 Span: frames %d-%d (%s, confidence: %.2f)",
						span.StartFrame, span.EndFrame, span.Technique, span.Confidence)
				}
			}
		}

		// STEP 3: Detect technique subparts (takeoff, flight, landing) using metrics
		var subparts map[int]string // frame index -> subpart name
		if executionPhase != nil && cs.metricsSupervisedClassifier != nil {
			log.Printf("🔍 [%s] Step 3: Detecting technique subparts...", job.JobID)
			subparts = cs.detectTechniqueSubparts(framesToClassify, executionPhase)
			log.Printf("✅ [%s] Detected subparts for %d frames", job.JobID, len(subparts))
		}

		// STEP 4: Process the frames with OpenAI (focused on execution phase)
		// Pass execution phase and subparts to improve prompting
		result, err := cs.classifyFramesWithContext(framesToClassify, executionPhase, detectedSpans, subparts)

		processingTime := time.Since(startTime).Milliseconds()

		// Update job with result
		cs.jobsMutex.Lock()
		if err != nil {
			job.Status = "failed"
			job.Error = err.Error()
			log.Printf("❌ Worker %d: Job %s failed: %v", workerID, job.JobID, err)
		} else {
			job.Status = "completed"
			job.Result = result
			job.ProcessingTime = float64(processingTime)
			completedAt := time.Now()
			job.CompletedAt = &completedAt

			// Cache the result
			cs.cacheMutex.Lock()
			cs.cache[job.JobID] = result
			cs.cacheMutex.Unlock()

			log.Printf("✅ Worker %d: Job %s completed in %dms", workerID, job.JobID, processingTime)

			// Save to MongoDB if database service is available
			if cs.dbService != nil {
				go func(jobID string, result *ClassificationResult) {
					if err := cs.saveClassificationToMongoDB(jobID, result); err != nil {
						log.Printf("⚠️ Failed to save classification to MongoDB: %v", err)
					}
				}(job.JobID, result)
			}
		}
		cs.jobsMutex.Unlock()
	}
}

// classifyFramesWithContext processes frames with execution phase and subpart context
func (cs *ClassificationService) classifyFramesWithContext(
	framePaths []string,
	executionPhase *ExecutionPhase,
	detectedSpans []Span,
	subparts map[int]string,
) (*ClassificationResult, error) {
	// For now, delegate to classifyFrames but we'll enhance the prompt
	// TODO: Enhance prompt with execution phase and subpart information
	return cs.classifyFrames(framePaths)
}

// detectTechniqueSubparts detects subparts (takeoff, flight, landing) using metrics
func (cs *ClassificationService) detectTechniqueSubparts(
	framePaths []string,
	executionPhase *ExecutionPhase,
) map[int]string {
	subparts := make(map[int]string)

	if executionPhase == nil || len(framePaths) == 0 {
		return subparts
	}

	// Divide execution phase into thirds: takeoff, flight, landing
	executionFrames := executionPhase.EndFrame - executionPhase.StartFrame + 1
	third := executionFrames / 3

	// Mark frames in execution phase
	for i := 0; i < len(framePaths) && i <= executionPhase.EndFrame; i++ {
		if i < executionPhase.StartFrame {
			subparts[i] = "preparation"
		} else if i < executionPhase.StartFrame+third {
			subparts[i] = "takeoff"
		} else if i < executionPhase.StartFrame+2*third {
			subparts[i] = "flight"
		} else if i <= executionPhase.EndFrame {
			subparts[i] = "landing"
		} else {
			subparts[i] = "completion"
		}
	}

	return subparts
}

// classifyFrames processes batches of frames using PARALLEL OpenAI Vision API calls
func (cs *ClassificationService) classifyFrames(framePaths []string) (*ClassificationResult, error) {
	result := &ClassificationResult{
		FrameMappings: make(map[string]FrameClassification),
		BatchResults:  []BatchResult{},
		TotalFrames:   len(framePaths),
	}

	totalBatches := (len(framePaths) + cs.batchSize - 1) / cs.batchSize
	result.BatchCount = totalBatches

	log.Printf("🚀 Starting PARALLEL batch processing (%d batches)", totalBatches)

	// Create channels for parallel processing
	type batchJob struct {
		paths    []string
		batchNum int
	}

	jobs := make(chan batchJob, totalBatches)
	results := make(chan BatchResult, totalBatches)
	errors := make(chan error, totalBatches)

	// Number of concurrent batch workers
	// Rate limiting is handled globally by rateLimiter, so we can use more workers
	// Workers will wait for rate limiter tokens, allowing better concurrency
	numBatchWorkers := 10 // Increased from 5, rate limiter will control actual API calls
	if totalBatches < numBatchWorkers {
		numBatchWorkers = totalBatches // Don't spawn more workers than batches
	}

	log.Printf("⚡ Using %d parallel workers for batch processing (rate limited to 50 RPM)", numBatchWorkers)

	// Start batch worker goroutines (NESTED PARALLELISM!)
	var wg sync.WaitGroup
	for w := 0; w < numBatchWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobs {
				log.Printf("👷 Batch Worker %d: Processing batch %d/%d (%d frames)",
					workerID, job.batchNum, totalBatches, len(job.paths))

				batchStart := time.Now()
				batchResult, err := cs.processBatch(job.paths, job.batchNum)
				batchTime := time.Since(batchStart).Milliseconds()

				if err != nil {
					log.Printf("⚠️ Batch Worker %d: Batch %d error: %v", workerID, job.batchNum, err)
					errors <- err
					continue
				}

				batchResult.ProcessingMs = float64(batchTime)
				results <- *batchResult

				log.Printf("✅ Batch Worker %d: Batch %d complete in %dms",
					workerID, job.batchNum, batchTime)
			}
		}(w)
	}

	// Submit all batch jobs
	batchNum := 1
	for batchIdx := 0; batchIdx < len(framePaths); batchIdx += cs.batchSize {
		end := batchIdx + cs.batchSize
		if end > len(framePaths) {
			end = len(framePaths)
		}

		jobs <- batchJob{
			paths:    framePaths[batchIdx:end],
			batchNum: batchNum,
		}
		batchNum++
	}
	close(jobs)

	// Wait for all batch workers to complete
	go func() {
		wg.Wait()
		close(results)
		close(errors)
	}()

	// Collect results
	var totalBatchTime float64
	batchResultsMap := make(map[int]*BatchResult) // Preserve order

	for batchResult := range results {
		totalBatchTime += batchResult.ProcessingMs
		batchResultsMap[batchResult.BatchNum] = &batchResult
	}

	// Sort results by batch number to maintain order
	for i := 1; i <= totalBatches; i++ {
		if batchResult, exists := batchResultsMap[i]; exists {
			result.BatchResults = append(result.BatchResults, *batchResult)

			// Add to frame mappings
			for _, classification := range batchResult.Classifications {
				result.FrameMappings[classification.FrameName] = classification
			}
		}
	}

	// Check for errors
	errorCount := len(errors)
	successCount := len(result.BatchResults)

	if errorCount > 0 {
		log.Printf("⚠️ %d/%d batches failed", errorCount, totalBatches)
	}

	if successCount == 0 {
		return nil, fmt.Errorf("all batches failed")
	}

	if len(result.BatchResults) > 0 {
		result.AverageBatchMs = totalBatchTime / float64(len(result.BatchResults))
	}

	log.Printf("🎉 Parallel processing complete: %d/%d batches succeeded (avg: %.0fms/batch)",
		successCount, totalBatches, result.AverageBatchMs)

	return result, nil
}

// processBatch processes a single batch of frames
func (cs *ClassificationService) processBatch(framePaths []string, batchNum int) (*BatchResult, error) {
	// Encode all frames to base64
	base64Frames := make([]string, 0, len(framePaths))
	frameNames := make([]string, 0, len(framePaths))

	for _, path := range framePaths {
		base64Str, err := cs.encodeFrame(path)
		if err != nil {
			log.Printf("⚠️ Error encoding frame %s: %v", path, err)
			continue
		}
		base64Frames = append(base64Frames, base64Str)
		frameNames = append(frameNames, filepath.Base(path))
	}

	// Create OpenAI request with TREE OF THOUGHT for constrained skill set
	classesJSON, _ := json.MarshalIndent(FineGymClasses, "", "  ")
	instruction := fmt.Sprintf(
		"You are a gymnastics skill classifier using a TREE OF THOUGHT approach for BALANCE BEAM routines.\n"+
			"You will see consecutive frames showing a skill progression.\n\n"+

			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"🌳 TREE OF THOUGHT: 4-LEVEL HIERARCHICAL CLASSIFICATION\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+

			"LEVEL 1: APPARATUS\n"+
			"├─ BB: Balance Beam\n"+
			"└─ TR: Transition (non-skill movement)\n\n"+

			"LEVEL 2: ELEMENT CATEGORY (if BB)\n"+
			"├─ dance: Leaps, jumps (artistic elements)\n"+
			"├─ turn: Pivots and spins\n"+
			"└─ tumbling: Acrobatic flips and rotations\n\n"+

			"LEVEL 3: MOVEMENT TYPE\n"+
			"For DANCE:\n"+
			"  ├─ leap: One-foot takeoff → airborne → one-foot landing\n"+
			"  └─ jump: Two-foot takeoff → airborne → two-foot landing\n\n"+

			"For TURN:\n"+
			"  ├─ pirouette: Full 360° turn, upright\n"+
			"  └─ wolf_turn: Turn with bent leg, crouched position\n\n"+

			"For TUMBLING:\n"+
			"  ├─ aerial: NO hand support, continuous flow (front/side)\n"+
			"  ├─ flicflac: WITH hand support, backward (back handspring)\n"+
			"  └─ salto: NO hand support, complete flip (forward/backward)\n\n"+

			"⚠️  CRITICAL: SALTO vs BACK HANDSPRING (Most Common Confusion)\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"THIS IS THE #1 CLASSIFICATION ERROR - READ CAREFULLY!\n\n"+

			"BACK HANDSPRING (bb_back_handspring) - WITH HANDS:\n"+
			"  Visual Sequence:\n"+
			"    1. Athlete jumps backward\n"+
			"    2. ✋ HANDS TOUCH BEAM (you will see hands placed on beam!)\n"+
			"    3. Body passes through handstand (inverted with hand support)\n"+
			"    4. Pushes off hands and lands on feet\n"+
			"  KEY: If you see HANDS ON THE BEAM → It's a handspring!\n\n"+

			"BACK SALTO/TUCK (bb_salto_backward, bb_back_tuck) - NO HANDS:\n"+
			"  Visual Sequence:\n"+
			"    1. Athlete jumps backward from feet\n"+
			"    2. 🚫 NEVER touches beam with hands (stays fully airborne!)\n"+
			"    3. Body rotates in air (may be tucked, piked, or layout)\n"+
			"    4. Lands directly on feet (no hand phase)\n"+
			"  KEY: If NO hands touch beam and athlete is airborne → It's a salto!\n\n"+

			"🔍 HOW TO TELL THE DIFFERENCE:\n"+
			"  Look at the middle frames of the skill:\n"+
			"  • Do you see HANDS touching the beam surface? → bb_back_handspring (3)\n"+
			"  • Do you see athlete FULLY IN AIR with NO beam contact? → bb_salto or bb_back_tuck (5/6/16)\n"+
			"  • Is the beam visible BETWEEN the athlete and camera with no contact? → Salto!\n"+
			"  • Are hands visible pressing on beam? → Handspring!\n\n"+

			"⚠️  CRITICAL RULE:\n"+
			"IF HANDS TOUCH BEAM WHILE INVERTED = bb_back_handspring (3)\n"+
			"IF NO HAND CONTACT AND AIRBORNE = bb_salto_backward (6) or bb_back_tuck (16)\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+

			"LEVEL 4: TECHNICAL DETAILS\n"+
			"For LEAPS/JUMPS:\n"+
			"  • split: Legs 180° apart, straight\n"+
			"  • ring: Back leg bent forming \"ring\" shape\n\n"+

			"For AERIALS:\n"+
			"  • front_aerial: Forward rotation\n"+
			"  • side_aerial: Sideways rotation\n\n"+

			"For SALTOS:\n"+
			"  • salto_forward: Forward flip\n"+
			"  • salto_backward: Backward flip\n\n"+

			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"🎯 CLASSIFICATION PROCESS: Follow This Decision Tree\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+

			"STEP 1: Is this a SKILL or TRANSITION?\n"+
			"   ⚠️  IMPORTANT: Skills include the ENTIRE sequence (preparation + execution + landing)\n"+
			"   • If standing/walking with NO skill preparation visible → 'transition' (class_id: 0)\n"+
			"   • If preparing for a skill (arm swing, knee bend, lean back) → Part of SKILL\n"+
			"   • If executing ANY acrobatic movement → SKILL\n"+
			"   • If landing FROM a skill → Part of SKILL\n"+
			"   • Only mark 'transition' if clearly BEFORE or AFTER a complete skill sequence\n\n"+

			"   🎯 SKILL BOUNDARIES (Critical for Saltos):\n"+
			"     Salto starts at: Takeoff preparation (arm swing, knee bend)\n"+
			"     Salto includes: Takeoff + airborne rotation + landing absorption\n"+
			"     Salto ends at: Standing still AFTER landing is complete\n"+
			"     ⚠️  If athlete is bending knees to jump → Already part of salto!\n"+
			"     ⚠️  If athlete is still balancing after landing → Still part of salto!\n\n"+

			"STEP 2: What CATEGORY is this?\n"+
			"   Question: Is body upright or inverted?\n"+
			"   • Body UPRIGHT + legs moving artistically → DANCE category\n"+
			"   • Body UPRIGHT + spinning on one foot → TURN category\n"+
			"   • Body INVERTED (upside down) → TUMBLING category\n\n"+

			"STEP 3: What MOVEMENT TYPE?\n"+
			"   For DANCE:\n"+
			"     Q: How many feet for takeoff?\n"+
			"     • One foot → leap\n"+
			"     • Two feet → jump\n\n"+

			"   For TURN:\n"+
			"     Q: What's the body position?\n"+
			"     • Upright, spinning → pirouette\n"+
			"     • Crouched, one leg bent → wolf_turn\n\n"+

			"   For TUMBLING:\n"+
			"     Q: Do HANDS touch the beam while inverted?\n"+
			"     • YES, hands on beam → flicflac (back handspring)\n"+
			"     • NO hands, continuous → aerial\n"+
			"     • NO hands, complete flip → salto\n\n"+

			"STEP 4: What are the TECHNICAL DETAILS?\n"+
			"   For leap/jump:\n"+
			"     Q: What's the leg position in air?\n"+
			"     • Legs 180° split → split_leap or split_jump\n"+
			"     • Back leg bent (ring shape) → ring_leap or ring_jump\n\n"+

			"   For aerial:\n"+
			"     Q: Which direction?\n"+
			"     • Forward rotation → bb_front_aerial\n"+
			"     • Sideways rotation → bb_side_aerial\n\n"+

			"   For salto:\n"+
			"     Q: Which direction?\n"+
			"     • Forward flip → bb_salto_forward\n"+
			"     • Backward flip → Choose body position below\n\n"+

			"     Q: What's the body position? (for backward saltos)\n"+
			"     LAYOUT POSITION (bb_salto_backward_layout - class_id: 15):\n"+
			"       ✅ Legs are STRAIGHT (knees extended, no bending visible)\n"+
			"       ✅ Legs are TOGETHER (not spread apart)\n"+
			"       ✅ Body is ARCHED (extended, not curled up)\n"+
			"       ✅ Toes are POINTED\n"+
			"       ✅ Full body extension visible (looks like a straight line)\n"+
			"       → Use: bb_salto_backward_layout (15)\n\n"+

			"     TUCK POSITION (bb_back_tuck - class_id: 16) - MOST COMMON FOR SALTOS:\n"+
			"       🔄 Knees are BENT to chest (tight tuck visible)\n"+
			"       🔄 Body is COMPACT (curled into ball shape)\n"+
			"       🔄 Knees clearly visible near chest/shoulders\n"+
			"       🔄 Hips bent <100° (closed position)\n"+
			"       🔄 Compact rotation (faster spin due to tight position)\n"+
			"       ⚠️  CRITICAL: NO HANDS touch beam! (if hands touch = handspring, NOT tuck!)\n"+
			"       ⚠️  Athlete is FULLY AIRBORNE (can see beam below with no contact)\n"+
			"       ⚠️  Common mistake: This is often confused with handspring!\n"+
			"       ⚠️  Key visual: Body in ball shape IN THE AIR, not on beam\n"+
			"       → Use: bb_back_tuck (16)\n\n"+

			"     PIKE POSITION (bb_salto_backward - class_id: 6):\n"+
			"       • Legs are STRAIGHT but bent at hips (pike fold)\n"+
			"       • Body folded in half (not curled like tuck)\n"+
			"       • Legs together and extended\n"+
			"       → Use: bb_salto_backward (6)\n\n"+

			"   For flicflac:\n"+
			"     → bb_back_handspring or bb_flicflac\n\n"+

			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"⚠️  CRITICAL RULES FOR ACCURATE CLASSIFICATION\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+

			"1. FRAME CONTINUITY: ALL consecutive frames of the SAME skill MUST have IDENTICAL classification\n"+

			"2. SKILL BOUNDARIES (EXTENDED - Not Just Peak!):\n"+
			"   ⚠️  Skills include MORE than just the peak moment:\n"+
			"   • Preparation phase: Arm swing, knee bend, body positioning\n"+
			"   • Execution phase: The main skill (flip, leap, turn)\n"+
			"   • Landing phase: Touchdown + balance stabilization\n"+
			"   \n"+
			"   Example for SALTO (20-40 frames typical):\n"+
			"   Frames 1-5:   Knee bend + arm swing → salto (preparation)\n"+
			"   Frames 6-15:  Airborne rotation → salto (execution)\n"+
			"   Frames 16-20: Landing + balance → salto (landing)\n"+
			"   ❌ DON'T mark frames 1-5 as 'transition' - they're part of the salto!\n\n"+

			"3. LOOK ACROSS FRAMES: Analyze movement progression (frame N-1 → N → N+1)\n"+
			"   • If frame N shows knee bend and frame N+2 shows airborne → N is skill prep\n"+
			"   • If frame N shows landing and frame N-2 shows airborne → N is skill landing\n\n"+

			"4. KEY VISUAL CUES FOR SALTOS:\n"+
			"   ✅ SALTO INDICATORS:\n"+
			"     • Athlete bending knees deeply (preparing to jump)\n"+
			"     • Arms swinging backward\n"+
			"     • Feet leaving beam (takeoff)\n"+
			"     • Body fully airborne with NO beam contact\n"+
			"     • Body inverted (upside down) in air\n"+
			"     • Rotating backward/forward\n"+
			"     • Feet returning to beam (landing)\n"+
			"     • Balancing after landing\n"+
			"   \n"+
			"   ❌ NOT A SALTO:\n"+
			"     • Hands touching beam while inverted → handspring\n"+
			"     • No rotation visible → just standing\n"+
			"     • Walking on beam → transition\n\n"+

			"5. OTHER KEY CUES:\n"+
			"   • Hands on beam while inverted? → bb_back_handspring (NOT salto!)\n"+
			"   • Inverted with NO hands? → salto or aerial\n"+
			"   • Still airborne? → Continue same classification\n"+
			"   • Legs split while airborne? → split_leap/split_jump\n"+
			"   • Back leg bent in air? → ring_leap/ring_jump\n\n"+

			"EXAMPLE CLASSIFICATIONS:\n"+

			"EXAMPLE 1 - Split Leap:\n"+
			"Frames 1-3: Athlete running on beam → 'transition'\n"+
			"Frames 4-15: Takeoff + legs splitting + airborne + landing → 'bb_split_leap' (ALL frames)\n"+
			"Frames 16-20: Standing, preparing → 'transition'\n\n"+

			"EXAMPLE 2 - Back Handspring (WITH hands):\n"+
			"Frames 21-35: Backward jump + HANDS on beam + inverted + landing → 'bb_back_handspring' (ALL frames)\n\n"+

			"EXAMPLE 3 - Back Salto (NO hands - IMPORTANT!):\n"+
			"Frames 1-10: Standing, walking → 'transition'\n"+
			"Frames 11-15: Deep knee bend + arms swinging back (prep) → 'bb_salto_backward' ✅\n"+
			"Frames 16-20: Takeoff, leaving beam → 'bb_salto_backward' ✅\n"+
			"Frames 21-30: FULLY AIRBORNE, rotating backward (NO hands!) → 'bb_salto_backward' ✅\n"+
			"Frames 31-35: Landing on beam, absorbing → 'bb_salto_backward' ✅\n"+
			"Frames 36-40: Stabilizing balance after landing → 'bb_salto_backward' ✅\n"+
			"Frames 41-45: Standing still, skill complete → 'transition'\n"+
			"⚠️  Total: 30 frames for the salto (NOT just 5!)\n\n"+

			"EXAMPLE 4 - Layout Salto (Stretched body):\n"+
			"If the salto shows STRAIGHT LEGS + ARCHED BODY:\n"+
			"Frames 11-40: Same as Example 3, but body is stretched → 'bb_salto_backward_layout' (15) ✅\n\n"+

			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n"+
			"OUTPUT FORMAT\n"+
			"━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"+

			"Return a JSON array where each object has:\n"+
			"{\n"+
			"  \"frame_name\": \"frame_000001.png\",\n"+
			"  \"action\": \"bb_split_leap\",\n"+
			"  \"class_id\": 7\n"+
			"}\n\n"+

			"AVAILABLE CLASSES:\n%s\n\n"+

			"Frames to classify: %v\n\n"+

			"Remember: Use the hierarchical decision tree (Level 1 → 2 → 3 → 4) to arrive at the correct classification. "+
			"All consecutive frames of the SAME skill must have IDENTICAL classification!",
		string(classesJSON),
		frameNames,
	)

	// Build message content
	content := []interface{}{
		OpenAITextContent{
			Type: "text",
			Text: instruction,
		},
	}

	for _, base64Frame := range base64Frames {
		content = append(content, OpenAIImageContent{
			Type: "image_url",
			ImageURL: OpenAIImageURLDetail{
				URL: fmt.Sprintf("data:image/png;base64,%s", base64Frame),
			},
		})
	}

	request := OpenAIRequest{
		Model: "gpt-4o-mini", // Optimized: 2x faster, 90% cheaper
		Messages: []OpenAIMessage{
			{
				Role:    "user",
				Content: content,
			},
		},
		MaxTokens:   2000,
		Temperature: 0.3, // Low temperature for consistent, deterministic classifications
	}

	// Call OpenAI API with retry logic and rate limiting
	response, err := cs.callOpenAIWithRetry(request, 3) // 3 retries
	if err != nil {
		return nil, fmt.Errorf("openai api error: %w", err)
	}

	// Parse response
	classifications, err := cs.parseClassifications(response, frameNames)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	return &BatchResult{
		BatchNum:        batchNum,
		FrameNames:      frameNames,
		Classifications: classifications,
	}, nil
}

// encodeFrame encodes a frame to base64
func (cs *ClassificationService) encodeFrame(framePath string) (string, error) {
	data, err := os.ReadFile(framePath)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// callOpenAIWithRetry makes the API call with retry logic and rate limiting
func (cs *ClassificationService) callOpenAIWithRetry(request OpenAIRequest, maxRetries int) (string, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff: 1s, 2s, 4s
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			log.Printf("🔄 Retrying OpenAI API call (attempt %d/%d) after %v", attempt, maxRetries, backoff)
			time.Sleep(backoff)
		}

		// Wait for rate limiter token (blocks until available)
		cs.rateLimiter.Wait()

		response, err := cs.callOpenAI(request)
		if err == nil {
			return response, nil
		}

		lastErr = err

		// Check if error is retryable
		if !cs.isRetryableError(err) {
			log.Printf("⚠️ Non-retryable error: %v", err)
			return "", err
		}

		log.Printf("⚠️ OpenAI API call failed (attempt %d/%d): %v", attempt+1, maxRetries+1, err)
	}

	return "", fmt.Errorf("max retries exceeded: %w", lastErr)
}

// isRetryableError checks if an error is retryable
func (cs *ClassificationService) isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()

	// Retry on timeouts, rate limits, and temporary network errors
	retryable := strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded") ||
		strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "429") ||
		strings.Contains(errStr, "503") ||
		strings.Contains(errStr, "502") ||
		strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "connection refused")

	return retryable
}

// callOpenAI makes the API call to OpenAI
func (cs *ClassificationService) callOpenAI(request OpenAIRequest) (string, error) {
	reqBody, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cs.apiKey))

	resp, err := cs.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		// Check for rate limit errors
		if resp.StatusCode == 429 {
			return "", fmt.Errorf("rate limit exceeded (429): %s", string(body))
		}
		return "", fmt.Errorf("openai api returned status %d: %s", resp.StatusCode, string(body))
	}

	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return "", err
	}

	if len(openAIResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return openAIResp.Choices[0].Message.Content, nil
}

// parseClassifications parses the OpenAI response into classifications
func (cs *ClassificationService) parseClassifications(response string, frameNames []string) ([]FrameClassification, error) {
	// Remove markdown code blocks if present
	responseBytes := []byte(response)

	// Try to find JSON array in the response
	// Look for opening [ bracket
	startIdx := bytes.Index(responseBytes, []byte("["))
	if startIdx == -1 {
		// No array found, try to clean and parse as-is
		responseBytes = bytes.TrimPrefix(responseBytes, []byte("```json"))
		responseBytes = bytes.TrimSuffix(responseBytes, []byte("```"))
		responseBytes = bytes.TrimSpace(responseBytes)
	} else {
		// Find closing ] bracket
		endIdx := bytes.LastIndex(responseBytes, []byte("]"))
		if endIdx > startIdx {
			// Extract just the JSON array
			responseBytes = responseBytes[startIdx : endIdx+1]
		}
	}

	var classifications []FrameClassification
	if err := json.Unmarshal(responseBytes, &classifications); err != nil {
		// Log the actual response for debugging
		log.Printf("⚠️ Failed to parse OpenAI response. Error: %v", err)
		previewLen := 500
		if len(responseBytes) < previewLen {
			previewLen = len(responseBytes)
		}
		log.Printf("📝 Response preview: %s", string(responseBytes[:previewLen]))
		return nil, fmt.Errorf("JSON parse error: %w", err)
	}

	return classifications, nil
}

// GetJob retrieves a job by ID
func (cs *ClassificationService) GetJob(jobID string) (*ClassificationJob, error) {
	cs.jobsMutex.RLock()
	defer cs.jobsMutex.RUnlock()

	job, exists := cs.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}

	return job, nil
}

// GetAllJobs retrieves all jobs
func (cs *ClassificationService) GetAllJobs() []*ClassificationJob {
	cs.jobsMutex.RLock()
	defer cs.jobsMutex.RUnlock()

	jobs := make([]*ClassificationJob, 0, len(cs.jobs))
	for _, job := range cs.jobs {
		jobs = append(jobs, job)
	}

	return jobs
}

// updateJobStatus updates the status of a job
func (cs *ClassificationService) updateJobStatus(jobID string, status string) {
	cs.jobsMutex.Lock()
	defer cs.jobsMutex.Unlock()

	if job, exists := cs.jobs[jobID]; exists {
		job.Status = status
	}
}

// GetMetrics returns service metrics
func (cs *ClassificationService) GetMetrics() map[string]interface{} {
	cs.jobsMutex.RLock()
	defer cs.jobsMutex.RUnlock()

	pending := 0
	processing := 0
	completed := 0
	failed := 0

	for _, job := range cs.jobs {
		switch job.Status {
		case "pending":
			pending++
		case "processing":
			processing++
		case "completed":
			completed++
		case "failed":
			failed++
		}
	}

	return map[string]interface{}{
		"total_jobs":       len(cs.jobs),
		"pending":          pending,
		"processing":       processing,
		"completed":        completed,
		"failed":           failed,
		"queue_size":       len(cs.jobQueue),
		"queue_capacity":   cap(cs.jobQueue),
		"worker_pool_size": cs.workerPool,
		"cache_size":       len(cs.cache),
	}
}

// saveClassificationToMongoDB saves classification results to MongoDB
func (cs *ClassificationService) saveClassificationToMongoDB(jobID string, result *ClassificationResult) error {
	if cs.dbService == nil {
		return fmt.Errorf("database service not set")
	}

	// Convert result to map for MongoDB storage
	classificationsMap := make(map[string]interface{})
	for frameName, classification := range result.FrameMappings {
		classificationsMap[frameName] = map[string]interface{}{
			"action":   classification.Action,
			"class_id": classification.ClassID,
		}
	}

	// Create session document from job metadata (if available)
	// For now, use jobID as session identifier or lookup by frame paths
	// This would need to be enhanced based on your session creation flow
	session := &models.Session{
		OriginalFilename: fmt.Sprintf("classification_%s", jobID),
		Status:           "completed",
		Meta: map[string]interface{}{
			"classification_job_id": jobID,
			"total_frames":          result.TotalFrames,
			"batch_count":           result.BatchCount,
			"average_batch_ms":      result.AverageBatchMs,
		},
	}

	// Upsert session by filename (similar to Python server pattern)
	sessionID, err := cs.dbService.UpsertSessionByFilename(session)
	if err != nil {
		return fmt.Errorf("failed to upsert session: %w", err)
	}

	// Save classification results to session
	err = cs.dbService.SaveClassificationResults(sessionID, map[string]interface{}{
		"frame_mappings": classificationsMap,
		"batch_results":  result.BatchResults,
		"total_frames":   result.TotalFrames,
		"batch_count":    result.BatchCount,
	})
	if err != nil {
		return fmt.Errorf("failed to save classification results: %w", err)
	}

	log.Printf("💾 Classification results saved to MongoDB: session=%s, job=%s", sessionID, jobID)
	return nil
}
