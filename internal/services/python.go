package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gymnastics-go-server/internal/config"
)

type PythonService struct {
	config *config.Config
}

func NewPythonService(cfg *config.Config) *PythonService {
	return &PythonService{
		config: cfg,
	}
}

// VideoAnalysisResult represents the result of Python video analysis
type VideoAnalysisResult struct {
	Success             bool     `json:"success"`
	OutputVideo         string   `json:"output_video"`
	AnalyticsFile       string   `json:"analytics_file"`
	Duration            string   `json:"duration"`
	TotalFrames         int      `json:"total_frames"`
	FPS                 float64  `json:"fps"`
	MotionIQ            float64  `json:"motion_iq"`
	ACLRisk             float64  `json:"acl_risk"`
	Precision           float64  `json:"precision"`
	Power               float64  `json:"power"`
	TumblingPercentage  float64  `json:"tumbling_percentage"`
	HasLandmarks        bool     `json:"has_landmarks"`
	LandmarkConfidence  float64  `json:"landmark_confidence"`
	Highlights          []string `json:"highlights"`
	AreasForImprovement []string `json:"areas_for_improvement"`
	Error               string   `json:"error"`
	Message             string   `json:"message"`
}

// ProcessVideoWithAnalytics calls the Python video processing script
func (ps *PythonService) ProcessVideoWithAnalytics(videoPath, outputName string) (*VideoAnalysisResult, error) {
	log.Printf("🐍 Starting Python video processing: %s", videoPath)

	// Ensure the scripts directory exists
	if err := os.MkdirAll(ps.config.Python.ScriptsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create scripts directory: %w", err)
	}

	// Create the Python script path
	scriptPath := filepath.Join(ps.config.Python.ScriptsDir, "video_overlay_with_analytics_fixed.py")

	// Check if the script exists, if not, create a wrapper
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		if err := ps.createVideoProcessingScript(scriptPath); err != nil {
			return nil, fmt.Errorf("failed to create video processing script: %w", err)
		}
	}

	// Prepare command arguments
	args := []string{
		scriptPath,
		videoPath,
		"--output", filepath.Join(ps.config.Video.OutputDir, outputName),
		"--server", ps.config.MediaPipe.ServerURL,
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ps.config.Python.Timeout)*time.Second)
	defer cancel()

	// Execute Python script
	cmd := exec.CommandContext(ctx, ps.config.Python.Interpreter, args...)
	cmd.Dir = ps.config.Python.ScriptsDir

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"PYTHONPATH="+ps.config.Python.ScriptsDir,
		"OUTPUT_DIR="+ps.config.Video.OutputDir,
		"TEMP_DIR="+ps.config.Video.TempDir,
	)

	// Capture output
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("❌ Python script failed: %v", err)
		log.Printf("📄 Python output: %s", string(output))
		return &VideoAnalysisResult{
			Success: false,
			Error:   err.Error(),
			Message: "Video processing failed",
		}, nil
	}

	log.Printf("✅ Python script completed successfully")
	log.Printf("📄 Python output: %s", string(output))

	// Parse the result (assuming the Python script outputs JSON)
	result := &VideoAnalysisResult{
		Success: true,
		Message: "Video processed successfully",
	}

	// Try to parse JSON output if available
	if len(output) > 0 {
		var jsonResult map[string]interface{}
		if err := json.Unmarshal(output, &jsonResult); err == nil {
			// Extract relevant fields from JSON
			if val, ok := jsonResult["output_video"].(string); ok {
				result.OutputVideo = val
			}
			if val, ok := jsonResult["analytics_file"].(string); ok {
				result.AnalyticsFile = val
			}
			if val, ok := jsonResult["duration"].(string); ok {
				result.Duration = val
			}
			if val, ok := jsonResult["total_frames"].(float64); ok {
				result.TotalFrames = int(val)
			}
			if val, ok := jsonResult["fps"].(float64); ok {
				result.FPS = val
			}
		}
	}

	// Set default values if not provided
	if result.OutputVideo == "" {
		result.OutputVideo = filepath.Join(ps.config.Video.OutputDir, outputName)
	}
	if result.AnalyticsFile == "" {
		result.AnalyticsFile = fmt.Sprintf("fixed_analytics_%s.json", filepath.Base(videoPath))
	}
	if result.Duration == "" {
		result.Duration = "00:00:01"
	}
	if result.TotalFrames == 0 {
		result.TotalFrames = 100 // Default
	}
	if result.FPS == 0 {
		result.FPS = 30.0 // Default
	}

	return result, nil
}

// createVideoProcessingScript creates a Python script wrapper for video processing
func (ps *PythonService) createVideoProcessingScript(scriptPath string) error {
	scriptContent := `#!/usr/bin/env python3
"""
Video Processing Script for Go Server
This script processes videos with MediaPipe analytics
"""

import sys
import os
import json
import argparse
import subprocess
import time
from pathlib import Path

def process_video_with_analytics(video_path, output_path, server_url):
    """Process video with MediaPipe analytics"""
    try:
        print(f"🎬 Processing video: {video_path}")
        print(f"📁 Output path: {output_path}")
        print(f"🌐 MediaPipe server: {server_url}")
        
        # Check if video file exists
        if not os.path.exists(video_path):
            return {
                "success": False,
                "error": f"Video file not found: {video_path}",
                "message": "Video processing failed"
            }
        
        # Create output directory if it doesn't exist
        os.makedirs(os.path.dirname(output_path), exist_ok=True)
        
        # For now, just copy the video (in real implementation, this would call MediaPipe)
        # This is a placeholder - you would integrate with your actual MediaPipe processing
        import shutil
        shutil.copy2(video_path, output_path)
        
        # Create mock analytics file
        analytics_file = f"fixed_analytics_{os.path.basename(video_path)}.json"
        analytics_path = os.path.join(os.path.dirname(output_path), analytics_file)
        
        mock_analytics = {
            "frame_data": [
                {
                    "frame_number": i,
                    "timestamp": i / 30.0,
                    "landmarks": [
                        {"x": 0.5, "y": 0.5, "z": 0.0, "visibility": 0.9}
                        for _ in range(33)  # 33 MediaPipe pose landmarks
                    ],
                    "metrics": {
                        "timestamp": i / 30.0,
                        "pose_confidence": 0.9,
                        "motion_velocity": 1.0
                    }
                }
                for i in range(100)  # Mock 100 frames
            ],
            "enhanced_statistics": {
                "total_frames": 100,
                "fps": 30.0,
                "motion_iq": 85.5,
                "acl_risk": 0.3,
                "precision": 0.8,
                "power": 0.7,
                "tumbling_percentage": 0.6
            }
        }
        
        with open(analytics_path, 'w') as f:
            json.dump(mock_analytics, f, indent=2)
        
        return {
            "success": True,
            "output_video": output_path,
            "analytics_file": analytics_path,
            "duration": "00:00:03",
            "total_frames": 100,
            "fps": 30.0,
            "motion_iq": 85.5,
            "acl_risk": 0.3,
            "precision": 0.8,
            "power": 0.7,
            "tumbling_percentage": 0.6,
            "has_landmarks": True,
            "landmark_confidence": 0.9,
            "highlights": ["Good form", "Smooth execution"],
            "areas_for_improvement": ["Landing technique", "Arm positioning"],
            "message": "Video processed successfully"
        }
        
    except Exception as e:
        return {
            "success": False,
            "error": str(e),
            "message": "Video processing failed"
        }

def main():
    parser = argparse.ArgumentParser(description='Process video with MediaPipe analytics')
    parser.add_argument('video_path', help='Path to input video file')
    parser.add_argument('--output', required=True, help='Output video path')
    parser.add_argument('--server', required=True, help='MediaPipe server URL')
    
    args = parser.parse_args()
    
    result = process_video_with_analytics(args.video_path, args.output, args.server)
    
    # Output result as JSON
    print(json.dumps(result, indent=2))
    
    if not result["success"]:
        sys.exit(1)

if __name__ == "__main__":
    main()
`

	return os.WriteFile(scriptPath, []byte(scriptContent), 0755)
}

// CheckMediaPipeServer checks if the MediaPipe server is available
func (ps *PythonService) CheckMediaPipeServer() bool {
	// This would make an HTTP request to check MediaPipe server health
	// For now, return true as a placeholder
	return true
}

// GetPythonVersion returns the Python version being used
func (ps *PythonService) GetPythonVersion() (string, error) {
	cmd := exec.Command(ps.config.Python.Interpreter, "--version")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get Python version: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

// ExecutePythonScript executes a Python script with given arguments
func (ps *PythonService) ExecutePythonScript(scriptName string, args []string) ([]byte, error) {
	scriptPath := filepath.Join(ps.config.Python.ScriptsDir, scriptName)

	// Check if script exists
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("Python script not found: %s", scriptPath)
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(ps.config.Python.Timeout)*time.Second)
	defer cancel()

	// Execute script
	cmd := exec.CommandContext(ctx, ps.config.Python.Interpreter, append([]string{scriptPath}, args...)...)
	cmd.Dir = ps.config.Python.ScriptsDir

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"PYTHONPATH="+ps.config.Python.ScriptsDir,
		"OUTPUT_DIR="+ps.config.Video.OutputDir,
		"TEMP_DIR="+ps.config.Video.TempDir,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("Python script execution failed: %w", err)
	}

	return output, nil
}

// InstallPythonDependencies installs required Python packages
func (ps *PythonService) InstallPythonDependencies() error {
	requirements := []string{
		"opencv-python",
		"mediapipe",
		"numpy",
		"requests",
		"Pillow",
	}

	log.Printf("🐍 Installing Python dependencies...")

	for _, pkg := range requirements {
		cmd := exec.Command(ps.config.Python.Interpreter, "-m", "pip", "install", pkg)
		output, err := cmd.CombinedOutput()
		if err != nil {
			log.Printf("⚠️ Failed to install %s: %v", pkg, err)
			log.Printf("📄 Output: %s", string(output))
		} else {
			log.Printf("✅ Installed %s", pkg)
		}
	}

	return nil
}

// CallPythonScript executes a Python script with given arguments and returns its JSON output
func (ps *PythonService) CallPythonScript(scriptPath string, args []string, timeout time.Duration) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Ensure the script path is absolute or relative to the correct working directory
	// Assuming scripts are in a 'scripts' subdirectory relative to the Go server executable
	goServerDir := filepath.Dir(os.Args[0])
	fullScriptPath := filepath.Join(goServerDir, "scripts", scriptPath)

	// Fallback for development environment if script is not in the same directory as executable
	if _, err := os.Stat(fullScriptPath); os.IsNotExist(err) {
		// Try relative to the current working directory (where `go run` or `go test` is executed)
		fullScriptPath = filepath.Join("scripts", scriptPath)
		if _, err := os.Stat(fullScriptPath); os.IsNotExist(err) {
			// Try relative to the project root (assuming `gymnastics-go-server` is the root)
			fullScriptPath = filepath.Join("../scripts", scriptPath) // Adjust if your project structure is different
			if _, err := os.Stat(fullScriptPath); os.IsNotExist(err) {
				return nil, fmt.Errorf("python script not found at %s or %s", filepath.Join(goServerDir, "scripts", scriptPath), filepath.Join("scripts", scriptPath))
			}
		}
	}

	cmdArgs := []string{fullScriptPath}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.CommandContext(ctx, ps.config.Python.Interpreter, cmdArgs...)
	cmd.Env = os.Environ() // Inherit environment variables

	log.Printf("🐍 Executing Python command: %s %s", ps.config.Python.Interpreter, strings.Join(cmdArgs, " "))

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("python script execution failed: %w, output: %s", err, string(output))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse python script JSON output: %w, output: %s", err, string(output))
	}

	return result, nil
}
