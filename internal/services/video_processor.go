package services

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// VideoProcessorService handles video frame extraction
type VideoProcessorService struct {
	tempDir string
}

// NewVideoProcessorService creates a new video processor service
func NewVideoProcessorService(tempDir string) *VideoProcessorService {
	if tempDir == "" {
		tempDir = os.TempDir()
	}
	return &VideoProcessorService{
		tempDir: tempDir,
	}
}

// VideoExtractionResult contains the results of frame extraction
type VideoExtractionResult struct {
	FramePaths   []string  `json:"frame_paths"`
	TotalFrames  int       `json:"total_frames"`
	OutputDir    string    `json:"output_dir"`
	VideoInfo    VideoInfo `json:"video_info"`
	ExtractionMs float64   `json:"extraction_ms"`
}

// VideoInfo contains metadata about the video
type VideoInfo struct {
	Duration    float64 `json:"duration_seconds"`
	FPS         float64 `json:"fps"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	TotalFrames int     `json:"total_frames_estimate"`
}

// ExtractFrames extracts frames from a video file
func (vps *VideoProcessorService) ExtractFrames(videoPath string, fps int, startTime, endTime float64) (*VideoExtractionResult, error) {
	startExtraction := time.Now()

	// Opportunistically cleanup lingering frame directories to avoid running out of disk space
	vps.cleanupOldFrameDirs(2*time.Hour, 15)

	// Get video information first
	videoInfo, err := vps.getVideoInfo(videoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get video info: %w", err)
	}

	// Create temporary directory for frames
	timestamp := time.Now().Format("20060102_150405")
	videoBaseName := filepath.Base(videoPath)
	videoBaseName = strings.TrimSuffix(videoBaseName, filepath.Ext(videoBaseName))
	outputDir := filepath.Join(vps.tempDir, fmt.Sprintf("frames_%s_%s", videoBaseName, timestamp))

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	log.Printf("📹 Extracting frames from video: %s", videoPath)
	log.Printf("📁 Output directory: %s", outputDir)

	// Build ffmpeg command
	outputPattern := filepath.Join(outputDir, "frame_%06d.png")
	args := []string{"-i", videoPath}

	// Add start time if specified
	if startTime > 0 {
		args = append([]string{"-ss", fmt.Sprintf("%.2f", startTime)}, args...)
	}

	// Add end time if specified
	if endTime > 0 {
		args = append(args, "-to", fmt.Sprintf("%.2f", endTime))
	}

	// Get total frame count for uniform sampling
	totalFrames, err := vps.getTotalFrameCount(videoPath)
	if err != nil {
		log.Printf("⚠️ Failed to get frame count, falling back to fps method: %v", err)
		// Fallback to original fps method
		if fps > 0 {
			args = append(args, "-vf", fmt.Sprintf("fps=%d", fps))
		} else {
			args = append(args, "-vf", "fps=10")
		}
	} else {
		// Calculate uniform sampling interval
		var targetFrames int

		if startTime == 0.0 && endTime == 0.0 {
			// Full video - use all frames (no arbitrary cap)
			// This ensures we capture full skill sequences
			targetFrames = totalFrames

			log.Printf("📹 Processing full video: %d total frames (no cap applied)", totalFrames)
		} else {
			// Specific time range
			targetFrames = int((endTime - startTime) * float64(fps))
			if targetFrames <= 0 {
				targetFrames = 60 // Default for time range
			}
		}

		interval := totalFrames / targetFrames
		if interval < 1 {
			interval = 1
		}

		log.Printf("📊 Uniform sampling: %d total frames, target %d frames, interval %d",
			totalFrames, targetFrames, interval)

		// Use select filter for uniform sampling
		args = append(args, "-vf", fmt.Sprintf("select='not(mod(n\\,%d))'", interval))
		args = append(args, "-vsync", "0") // Disable frame rate conversion
	}

	// Output settings
	args = append(args, "-q:v", "2") // High quality
	args = append(args, outputPattern)

	log.Printf("🎬 Running ffmpeg: %s", strings.Join(args, " "))

	// Execute ffmpeg
	cmd := exec.Command("ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg failed: %w\nOutput: %s", err, string(output))
	}

	// Find all extracted frames
	pattern := filepath.Join(outputDir, "frame_*.png")
	framePaths, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to find extracted frames: %w", err)
	}

	if len(framePaths) == 0 {
		return nil, fmt.Errorf("no frames were extracted from the video")
	}

	extractionTime := time.Since(startExtraction).Milliseconds()

	log.Printf("✅ Extracted %d frames in %dms", len(framePaths), extractionTime)

	return &VideoExtractionResult{
		FramePaths:   framePaths,
		TotalFrames:  len(framePaths),
		OutputDir:    outputDir,
		VideoInfo:    *videoInfo,
		ExtractionMs: float64(extractionTime),
	}, nil
}

// getVideoInfo extracts metadata from video using ffprobe
func (vps *VideoProcessorService) getVideoInfo(videoPath string) (*VideoInfo, error) {
	// Get duration
	durationCmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	durationOutput, err := durationCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get video duration: %w", err)
	}
	duration, _ := strconv.ParseFloat(strings.TrimSpace(string(durationOutput)), 64)

	// Get FPS
	fpsCmd := exec.Command("ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=r_frame_rate",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	fpsOutput, err := fpsCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get video fps: %w", err)
	}

	// Parse FPS (format: "30/1" or "30000/1001")
	fpsStr := strings.TrimSpace(string(fpsOutput))
	fpsParts := strings.Split(fpsStr, "/")
	var fps float64
	if len(fpsParts) == 2 {
		num, _ := strconv.ParseFloat(fpsParts[0], 64)
		den, _ := strconv.ParseFloat(fpsParts[1], 64)
		if den != 0 {
			fps = num / den
		}
	}

	// Get resolution
	widthCmd := exec.Command("ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	widthOutput, _ := widthCmd.Output()
	width, _ := strconv.Atoi(strings.TrimSpace(string(widthOutput)))

	heightCmd := exec.Command("ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=height",
		"-of", "default=noprint_wrappers=1:nokey=1",
		videoPath,
	)
	heightOutput, _ := heightCmd.Output()
	height, _ := strconv.Atoi(strings.TrimSpace(string(heightOutput)))

	totalFrames := int(duration * fps)

	return &VideoInfo{
		Duration:    duration,
		FPS:         fps,
		Width:       width,
		Height:      height,
		TotalFrames: totalFrames,
	}, nil
}

// CleanupFrames removes temporary frame files
func (vps *VideoProcessorService) CleanupFrames(outputDir string) error {
	if outputDir == "" {
		return nil
	}

	// Safety check: only delete directories in temp dir
	if !strings.HasPrefix(outputDir, vps.tempDir) {
		return fmt.Errorf("refusing to delete directory outside temp dir: %s", outputDir)
	}

	log.Printf("🗑️  Cleaning up frames directory: %s", outputDir)

	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("failed to cleanup frames: %w", err)
	}

	return nil
}

// getTotalFrameCount returns the total number of frames in the video
func (vps *VideoProcessorService) getTotalFrameCount(videoPath string) (int, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-count_packets",
		"-show_entries", "stream=nb_read_packets",
		"-of", "csv=p=0",
		videoPath)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe failed: %w", err)
	}

	frameCount, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0, fmt.Errorf("failed to parse frame count: %w", err)
	}

	return frameCount, nil
}

// CheckFFmpegAvailable checks if ffmpeg and ffprobe are available
func (vps *VideoProcessorService) CheckFFmpegAvailable() error {
	// Check ffmpeg
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found: %w. Install with: brew install ffmpeg", err)
	}

	// Check ffprobe
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fmt.Errorf("ffprobe not found: %w. Install with: brew install ffmpeg", err)
	}

	return nil
}

// cleanupOldFrameDirs removes stale frame extraction directories to free disk space.
// Any directory older than maxAge or exceeding maxDirs (oldest first) will be deleted.
func (vps *VideoProcessorService) cleanupOldFrameDirs(maxAge time.Duration, maxDirs int) {
	if maxDirs <= 0 {
		return
	}

	entries, err := os.ReadDir(vps.tempDir)
	if err != nil {
		log.Printf("⚠️  Failed to read temp dir for cleanup: %v", err)
		return
	}

	type dirMeta struct {
		path    string
		modTime time.Time
	}

	var frameDirs []dirMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "frames_") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		frameDirs = append(frameDirs, dirMeta{
			path:    filepath.Join(vps.tempDir, name),
			modTime: info.ModTime(),
		})
	}

	if len(frameDirs) == 0 {
		return
	}

	now := time.Now()
	cutoff := now.Add(-maxAge)

	remaining := make([]dirMeta, 0, len(frameDirs))
	for _, dir := range frameDirs {
		if dir.modTime.Before(cutoff) {
			log.Printf("🧹 Removing stale frames dir (age %.1fh): %s", now.Sub(dir.modTime).Hours(), dir.path)
			_ = os.RemoveAll(dir.path)
			continue
		}
		remaining = append(remaining, dir)
	}

	if len(remaining) <= maxDirs {
		return
	}

	sort.Slice(remaining, func(i, j int) bool {
		return remaining[i].modTime.Before(remaining[j].modTime)
	})

	excess := len(remaining) - maxDirs
	for i := 0; i < excess; i++ {
		log.Printf("🧹 Removing excess frames dir: %s", remaining[i].path)
		_ = os.RemoveAll(remaining[i].path)
	}
}
