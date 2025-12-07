package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Session struct {
	ID                     primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	UserID                 string                 `bson:"user_id" json:"user_id"`
	AthleteID              string                 `bson:"athlete_id" json:"athlete_id"` // For agent worker
	AthleteName            string                 `bson:"athlete_name" json:"athlete_name"`
	SessionName            string                 `bson:"session_name" json:"session_name"`
	SessionType            string                 `bson:"session_type" json:"session_type"` // Training/Competition/etc.
	Event                  string                 `bson:"event" json:"event"`
	Date                   string                 `bson:"date" json:"date"`
	SessionDate            string                 `bson:"session_date" json:"session_date"` // Alias for Date
	Duration               string                 `bson:"duration" json:"duration"`
	OriginalFilename       string                 `bson:"original_filename" json:"original_filename"`
	Filename               string                 `bson:"filename" json:"filename"` // Alias for OriginalFilename
	VideoFilename          string                 `bson:"video_filename" json:"video_filename"` // Another alias
	ProcessedVideoFilename string                 `bson:"processed_video_filename" json:"processed_video_filename"`
	ProcessedVideoURL      string                 `bson:"processed_video_url" json:"processed_video_url"`
	AnalyticsFilename      string                 `bson:"analytics_filename" json:"analytics_filename"`
	AnalyticsURL           string                 `bson:"analytics_url" json:"analytics_url"`
	MotionIQ               float64                `bson:"motion_iq" json:"motion_iq"`
	ACLRisk                float64                `bson:"acl_risk" json:"acl_risk"`
	Precision              float64                `bson:"precision" json:"precision"`
	Power                  float64                `bson:"power" json:"power"`
	TumblingPercentage     float64                `bson:"tumbling_percentage" json:"tumbling_percentage"`
	Status                 string                 `bson:"status" json:"status"`
	ProcessingProgress     float64                `bson:"processing_progress" json:"processing_progress"`
	TotalFrames            int                    `bson:"total_frames" json:"total_frames"`
	FPS                    float64                `bson:"fps" json:"fps"`
	HasLandmarks           bool                   `bson:"has_landmarks" json:"has_landmarks"`
	LandmarkConfidence     float64                `bson:"landmark_confidence" json:"landmark_confidence"`
	Notes                  string                 `bson:"notes" json:"notes"`
	CoachNotes             string                 `bson:"coach_notes" json:"coach_notes"`
	Highlights             []string               `bson:"highlights" json:"highlights"`
	AreasForImprovement    []string               `bson:"areas_for_improvement" json:"areas_for_improvement"`
	GridFSVideoID          string                 `bson:"gridfs_video_id" json:"gridfs_video_id"`
	GridFSAnalyticsID      string                 `bson:"gridfs_analytics_id" json:"gridfs_analytics_id"`
	IsBinaryStored         bool                   `bson:"is_binary_stored" json:"is_binary_stored"`
	ProcessingStatus       string                 `bson:"processing_status" json:"processing_status"`
	EnhancedAnalytics      bool                   `bson:"enhanced_analytics" json:"enhanced_analytics"`
	
	// Classification and Metrics fields (added for agent worker integration)
	ClassificationResults      map[string]interface{} `bson:"classification_results,omitempty" json:"classification_results,omitempty"`
	ClassificationCompletedAt  *time.Time             `bson:"classification_completed_at,omitempty" json:"classification_completed_at,omitempty"`
	MetricsResults             []interface{}          `bson:"metrics_results,omitempty" json:"metrics_results,omitempty"`
	MetricsCompletedAt         *time.Time             `bson:"metrics_completed_at,omitempty" json:"metrics_completed_at,omitempty"`
	
	// Agent worker fields
	AgentProcessingStatus string                 `bson:"agent_processing_status,omitempty" json:"agent_processing_status,omitempty"`
	AgentProcessedAt      *time.Time             `bson:"agent_processed_at,omitempty" json:"agent_processed_at,omitempty"`
	ReadyForAgentAt       *time.Time             `bson:"ready_for_agent_at,omitempty" json:"ready_for_agent_at,omitempty"`
	Insights              []interface{}          `bson:"insights,omitempty" json:"insights,omitempty"`
	AgentReport           string                 `bson:"agent_report,omitempty" json:"agent_report,omitempty"`
	AgentError            string                 `bson:"agent_error,omitempty" json:"agent_error,omitempty"`
	
	Meta                   map[string]interface{} `bson:"meta" json:"meta"`
	CreatedAt              time.Time              `bson:"created_at" json:"created_at"`
	UpdatedAt              time.Time              `bson:"updated_at" json:"updated_at"`
}

type VideoMetadata struct {
	ID              primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	Filename        string                 `bson:"filename" json:"filename"`
	ContentType     string                 `bson:"content_type" json:"content_type"`
	Length          int64                  `bson:"length" json:"length"`
	UploadDate      time.Time              `bson:"upload_date" json:"upload_date"`
	Metadata        map[string]interface{} `bson:"metadata" json:"metadata"`
	ProcessingType  string                 `bson:"processing_type" json:"processing_type"`
	UploadTimestamp string                 `bson:"upload_timestamp" json:"upload_timestamp"`
}

type AnalyticsData struct {
	ID                 primitive.ObjectID     `bson:"_id,omitempty" json:"id"`
	VideoFilename      string                 `bson:"video_filename" json:"video_filename"`
	AnalysisType       string                 `bson:"analysis_type" json:"analysis_type"`
	UploadTimestamp    string                 `bson:"upload_timestamp" json:"upload_timestamp"`
	FrameData          []FrameData            `bson:"frame_data" json:"frame_data"`
	EnhancedStatistics map[string]interface{} `bson:"enhanced_statistics" json:"enhanced_statistics"`
}

type FrameData struct {
	FrameNumber int                    `bson:"frame_number" json:"frame_number"`
	Timestamp   float64                `bson:"timestamp" json:"timestamp"`
	Landmarks   []Landmark             `bson:"landmarks" json:"landmarks"`
	Metrics     map[string]interface{} `bson:"metrics" json:"metrics"`
}

type Landmark struct {
	X          float64 `bson:"x" json:"x"`
	Y          float64 `bson:"y" json:"y"`
	Z          float64 `bson:"z" json:"z"`
	Visibility float64 `bson:"visibility" json:"visibility"`
}

type ProcessedVideo struct {
	SessionID         string  `json:"session_id"`
	OriginalFilename  string  `json:"original_filename"`
	ProcessedFilename string  `json:"processed_filename"`
	FileSizeMB        float64 `json:"file_size_mb"`
	AnalysisType      string  `json:"analysis_type"`
	HasAnalytics      bool    `json:"has_analytics"`
	Status            string  `json:"status"`
	ProcessingStatus  string  `json:"processing_status"`
	IsCompleted       bool    `json:"is_completed"`
	IsUploaded        bool    `json:"is_uploaded"`
	AthleteName       string  `json:"athlete_name"`
	Event             string  `json:"event"`
	CreatedAt         string  `json:"created_at"`
	Notes             string  `json:"notes"`
}

type VideoUploadRequest struct {
	AthleteName string `form:"athlete_name" binding:"required"`
	Event       string `form:"event" binding:"required"`
	SessionName string `form:"session_name"`
	AutoAnalyze bool   `form:"auto_analyze"`
}

type VideoAnalysisRequest struct {
	VideoFilename string `json:"video_filename" binding:"required"`
	AthleteName   string `json:"athlete_name"`
	Event         string `json:"event"`
	SessionName   string `json:"session_name"`
	UserID        string `json:"user_id"`
	Date          string `json:"date"`
	SessionID     string `json:"session_id"`
}

type HealthResponse struct {
	Status            string            `json:"status"`
	MediaPipeServer   string            `json:"mediapipe_server"`
	MongoDB           string            `json:"mongodb"`
	SystemMetrics     SystemMetrics     `json:"system_metrics"`
	PerformanceConfig PerformanceConfig `json:"performance_config"`
	Timestamp         string            `json:"timestamp"`
}

type SystemMetrics struct {
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	MemoryAvailableMB  float64 `json:"memory_available_mb"`
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	ActiveGoroutines   int     `json:"active_goroutines"`
}

type PerformanceConfig struct {
	MaxWorkers      int `json:"max_workers"`
	ChunkSizeKB     int `json:"chunk_size_kb"`
	MemoryThreshold int `json:"memory_threshold"`
	CacheSize       int `json:"cache_size"`
}
