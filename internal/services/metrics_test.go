package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestMetricsService_AnalyzeFrames tests frame analysis
func TestMetricsService_AnalyzeFrames(t *testing.T) {
	// Create mock HTTP server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics/analyze" {
			t.Errorf("Expected path /metrics/analyze, got %s", r.URL.Path)
		}
		
		// Return mock response
		response := []MetricsResponse{
			{
				FrameNumber:     0,
				Technique:       "bb_switch_leap",
				Metrics:         map[string]float64{"split_angle": 175.0, "flight_time": 0.5},
				RelevantMetrics: []string{"split_angle", "flight_time"},
				Keypoints:       []map[string]interface{}{},
				Instances:       []map[string]interface{}{},
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()
	
	// Create metrics service
	service := NewMetricsService(&Config{
		MetricsServerURL: mockServer.URL,
	})
	
	framePaths := []string{"/tmp/frame1.jpg"}
	classifications := []string{"bb_switch_leap"}
	
	results, err := service.AnalyzeFrames(framePaths, classifications)
	if err != nil {
		t.Fatalf("Failed to analyze frames: %v", err)
	}
	
	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}
	
	if results[0].FrameNumber != 0 {
		t.Errorf("Expected frame number 0, got %d", results[0].FrameNumber)
	}
	
	if results[0].Technique != "bb_switch_leap" {
		t.Errorf("Expected technique 'bb_switch_leap', got '%s'", results[0].Technique)
	}
	
	// Check metrics
	if splitAngle, ok := results[0].Metrics["split_angle"]; !ok {
		t.Error("Expected 'split_angle' metric")
	} else if splitAngle != 175.0 {
		t.Errorf("Expected split_angle 175.0, got %f", splitAngle)
	}
}

// TestMetricsService_GetMetricsURL tests URL retrieval
func TestMetricsService_GetMetricsURL(t *testing.T) {
	expectedURL := "http://localhost:8100"
	service := NewMetricsService(&Config{
		MetricsServerURL: expectedURL,
	})
	
	url := service.GetMetricsURL()
	if url != expectedURL {
		t.Errorf("Expected URL %s, got %s", expectedURL, url)
	}
}

// TestMetricsService_ErrorHandling tests error handling
func TestMetricsService_ErrorHandling(t *testing.T) {
	// Create mock server that returns error
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer mockServer.Close()
	
	service := NewMetricsService(&Config{
		MetricsServerURL: mockServer.URL,
	})
	
	framePaths := []string{"/tmp/frame1.jpg"}
	classifications := []string{"bb_switch_leap"}
	
	_, err := service.AnalyzeFrames(framePaths, classifications)
	if err == nil {
		t.Error("Expected error from server, got nil")
	}
}

// TestMetricsService_EmptyFrames tests empty frame handling
func TestMetricsService_EmptyFrames(t *testing.T) {
	service := NewMetricsService(&Config{
		MetricsServerURL: "http://localhost:8100",
	})
	
	_, err := service.AnalyzeFrames([]string{}, []string{})
	if err == nil {
		t.Error("Expected error for empty frames")
	}
}

// TestMetricsService_MismatchedLengths tests mismatched array lengths
func TestMetricsService_MismatchedLengths(t *testing.T) {
	service := NewMetricsService(&Config{
		MetricsServerURL: "http://localhost:8100",
	})
	
	framePaths := []string{"/tmp/frame1.jpg", "/tmp/frame2.jpg"}
	classifications := []string{"bb_switch_leap"} // Mismatched length
	
	_, err := service.AnalyzeFrames(framePaths, classifications)
	if err == nil {
		t.Error("Expected error for mismatched lengths")
	}
}

