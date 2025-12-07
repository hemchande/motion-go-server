package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server              ServerConfig
	Database            DatabaseConfig
	MediaPipe           MediaPipeConfig
	Video               VideoConfig
	Python              PythonConfig
	CDN                 CDNConfig
	AnalyticsServiceURL string // External analytics service URL
}

type ServerConfig struct {
	Port           string
	Host           string
	Mode           string
	MaxWorkers     int
	RequestTimeout int
}

type DatabaseConfig struct {
	URI      string
	Database string
	Username string
	Password string
}

type MediaPipeConfig struct {
	ServerURL string
	Timeout   int
}

type VideoConfig struct {
	ProcessingDir      string
	OutputDir          string
	AnalyticsDir       string
	TempDir            string
	ChunkSize          int
	MaxVideoSize       int64
	StreamTimeout      int
	LargeFileThreshold int64 // Threshold for chunked streaming (10MB)
	ChunkSizeMB        int64 // Chunk size for large files (1MB)
}

type PythonConfig struct {
	Interpreter string
	ScriptsDir  string
	Timeout     int
}

type CDNConfig struct {
	Provider      string // "cloudflare", "aws", "none"
	Cloudflare    CloudflareConfig
	AWS           AWSConfig
	Enabled       bool
	CacheDuration int // Cache duration in seconds
}

type CloudflareConfig struct {
	AccountID     string
	APIToken      string
	ZoneID        string
	Domain        string
	StreamEnabled bool
}

type AWSConfig struct {
	DistributionID string
	AccessKey      string
	SecretKey      string
	Region         string
	BucketName     string
}

func Load() *Config {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Set default values
	viper.SetDefault("server.port", "5004")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.mode", "release")
	viper.SetDefault("server.max_workers", 4)
	viper.SetDefault("server.request_timeout", 30)

	viper.SetDefault("database.uri", "mongodb://localhost:27017")
	viper.SetDefault("database.database", "gymnastics_analytics")
	viper.SetDefault("database.username", "")
	viper.SetDefault("database.password", "")

	viper.SetDefault("mediapipe.server_url", "https://extraordinary-gentleness-production.up.railway.app")
	viper.SetDefault("mediapipe.timeout", 30)

	viper.SetDefault("video.processing_dir", "../output_videos")
	viper.SetDefault("video.output_dir", "../output_videos")
	viper.SetDefault("video.analytics_dir", "../analytics")
	viper.SetDefault("video.temp_dir", "/tmp")
	viper.SetDefault("video.chunk_size", 16384)         // 16KB
	viper.SetDefault("video.max_video_size", 104857600) // 100MB
	viper.SetDefault("video.stream_timeout", 60)

	viper.SetDefault("python.interpreter", "python3")
	viper.SetDefault("python.scripts_dir", "./scripts")
	viper.SetDefault("python.timeout", 300) // 5 minutes

	// Bind environment variables
	viper.BindEnv("server.port", "PORT")
	viper.BindEnv("server.host", "HOST")
	viper.BindEnv("database.uri", "MONGODB_URI")
	viper.BindEnv("database.database", "MONGODB_DATABASE")
	viper.BindEnv("database.username", "MONGODB_USERNAME")
	viper.BindEnv("database.password", "MONGODB_PASSWORD")
	viper.BindEnv("mediapipe.server_url", "MEDIAPIPE_SERVER_URL")

	// CDN environment variables
	viper.BindEnv("cdn.provider", "CDN_PROVIDER")
	viper.BindEnv("cdn.enabled", "CDN_ENABLED")
	viper.BindEnv("cdn.cache_duration", "CDN_CACHE_DURATION")
	viper.BindEnv("cdn.cloudflare.account_id", "CDN_CLOUDFLARE_ACCOUNT_ID")
	viper.BindEnv("cdn.cloudflare.api_token", "CDN_CLOUDFLARE_API_TOKEN")
	viper.BindEnv("cdn.cloudflare.zone_id", "CDN_CLOUDFLARE_ZONE_ID")
	viper.BindEnv("cdn.cloudflare.domain", "CDN_CLOUDFLARE_DOMAIN")
	viper.BindEnv("cdn.cloudflare.stream_enabled", "CDN_CLOUDFLARE_STREAM_ENABLED")
	viper.BindEnv("cdn.aws.distribution_id", "CDN_AWS_DISTRIBUTION_ID")
	viper.BindEnv("cdn.aws.access_key", "CDN_AWS_ACCESS_KEY")
	viper.BindEnv("cdn.aws.secret_key", "CDN_AWS_SECRET_KEY")
	viper.BindEnv("cdn.aws.region", "CDN_AWS_REGION")
	viper.BindEnv("cdn.aws.bucket_name", "CDN_AWS_BUCKET_NAME")

	// Video environment variables
	viper.BindEnv("video.large_file_threshold", "VIDEO_LARGE_FILE_THRESHOLD")
	viper.BindEnv("video.chunk_size_mb", "VIDEO_CHUNK_SIZE_MB")

	// Analytics service URL - default to local HRNet server
	viper.SetDefault("analytics.service_url", "http://127.0.0.1:8100")
	viper.BindEnv("analytics.service_url", "ANALYTICS_SERVICE_URL")

	// Override with environment variables if they exist
	if port := os.Getenv("PORT"); port != "" {
		viper.Set("server.port", port)
	}
	if host := os.Getenv("HOST"); host != "" {
		viper.Set("server.host", host)
	}
	if mode := os.Getenv("GIN_MODE"); mode != "" {
		viper.Set("server.mode", mode)
	}

	config := &Config{
		Server: ServerConfig{
			Port:           viper.GetString("server.port"),
			Host:           viper.GetString("server.host"),
			Mode:           viper.GetString("server.mode"),
			MaxWorkers:     viper.GetInt("server.max_workers"),
			RequestTimeout: viper.GetInt("server.request_timeout"),
		},
		Database: DatabaseConfig{
			URI:      viper.GetString("database.uri"),
			Database: viper.GetString("database.database"),
			Username: viper.GetString("database.username"),
			Password: viper.GetString("database.password"),
		},
		MediaPipe: MediaPipeConfig{
			ServerURL: viper.GetString("mediapipe.server_url"),
			Timeout:   viper.GetInt("mediapipe.timeout"),
		},
		Video: VideoConfig{
			ProcessingDir:      viper.GetString("video.processing_dir"),
			OutputDir:          viper.GetString("video.output_dir"),
			AnalyticsDir:       viper.GetString("video.analytics_dir"),
			TempDir:            viper.GetString("video.temp_dir"),
			ChunkSize:          viper.GetInt("video.chunk_size"),
			MaxVideoSize:       viper.GetInt64("video.max_video_size"),
			StreamTimeout:      viper.GetInt("video.stream_timeout"),
			LargeFileThreshold: viper.GetInt64("video.large_file_threshold"),
			ChunkSizeMB:        viper.GetInt64("video.chunk_size_mb"),
		},
		Python: PythonConfig{
			Interpreter: viper.GetString("python.interpreter"),
			ScriptsDir:  viper.GetString("python.scripts_dir"),
			Timeout:     viper.GetInt("python.timeout"),
		},
		AnalyticsServiceURL: viper.GetString("analytics.service_url"),
		CDN: CDNConfig{
			Provider: viper.GetString("cdn.provider"),
			Cloudflare: CloudflareConfig{
				AccountID:     viper.GetString("cdn.cloudflare.account_id"),
				APIToken:      viper.GetString("cdn.cloudflare.api_token"),
				ZoneID:        viper.GetString("cdn.cloudflare.zone_id"),
				Domain:        viper.GetString("cdn.cloudflare.domain"),
				StreamEnabled: viper.GetBool("cdn.cloudflare.stream_enabled"),
			},
			AWS: AWSConfig{
				DistributionID: viper.GetString("cdn.aws.distribution_id"),
				AccessKey:      viper.GetString("cdn.aws.access_key"),
				SecretKey:      viper.GetString("cdn.aws.secret_key"),
				Region:         viper.GetString("cdn.aws.region"),
				BucketName:     viper.GetString("cdn.aws.bucket_name"),
			},
			Enabled:       viper.GetBool("cdn.enabled"),
			CacheDuration: viper.GetInt("cdn.cache_duration"),
		},
	}

	// Create directories if they don't exist
	createDirectories(config)

	return config
}

func createDirectories(config *Config) {
	dirs := []string{
		config.Video.ProcessingDir,
		config.Video.OutputDir,
		config.Video.AnalyticsDir,
		config.Video.TempDir,
		config.Python.ScriptsDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("Warning: Could not create directory %s: %v", dir, err)
		}
	}
}
