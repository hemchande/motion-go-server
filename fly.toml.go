# Fly.io Configuration for Go Gymnastics Server
# Dedicated configuration for the Go classification pipeline

app = "gymnastics-go-server"
primary_region = "sjc"

[build]

[env]
  # Server Configuration
  PORT = "8080"
  GIN_MODE = "release"
  
  # Database Configuration
  MONGODB_URI = "mongodb+srv://username:password@cluster.mongodb.net/"
  DATABASE_NAME = "gymnastics_analytics"
  
  # Python Service Integration
  PYTHON_SERVICE_URL = "http://localhost:5001"
  PYTHON_SERVICE_ENABLED = "true"
  
  # Classification Service Configuration
  CLASSIFICATION_WORKERS = "4"
  CLASSIFICATION_TIMEOUT = "300"
  CLASSIFICATION_BATCH_SIZE = "32"
  
  # Video Processing Configuration
  VIDEO_PROCESSING_TIMEOUT = "600"
  MAX_VIDEO_SIZE_MB = "500"
  VIDEO_TEMP_DIR = "/tmp/videos"
  
  # Cache Configuration
  CACHE_ENABLED = "true"
  CACHE_TTL = "3600"
  CACHE_SIZE_MB = "512"
  
  # Analytics Service Configuration
  ANALYTICS_SERVICE_URL = "https://extraordinary-gentleness-production.up.railway.app"
  ANALYTICS_TIMEOUT = "120"
  
  # Performance Configuration
  MAX_CONCURRENT_JOBS = "10"
  JOB_QUEUE_SIZE = "100"
  
  # Logging Configuration
  LOG_LEVEL = "info"
  LOG_FORMAT = "json"

[http_service]
  internal_port = 8080
  force_https = true
  auto_stop_machines = true
  auto_start_machines = true
  min_machines_running = 1
  processes = ["app"]

  [[http_service.checks]]
    grace_period = "10s"
    interval = "30s"
    method = "GET"
    timeout = "5s"
    path = "/health"

  [[http_service.checks]]
    grace_period = "10s"
    interval = "60s"
    method = "GET"
    timeout = "10s"
    path = "/api/classify/health"

[machines]
  cpu_kind = "shared"
  cpus = 2
  memory_mb = 2048

[[services]]
  protocol = "tcp"
  internal_port = 8080

  [[services.ports]]
    port = 80
    handlers = ["http"]
    force_https = true

  [[services.ports]]
    port = 443
    handlers = ["tls", "http"]

  [[services.tcp_checks]]
    grace_period = "10s"
    interval = "30s"
    timeout = "5s"





