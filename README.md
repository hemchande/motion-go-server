# Gymnastics Go Server

High-performance Go API server for gymnastics video analysis, classification, and metrics processing. Provides a complete pipeline for analyzing gymnastics videos with pose estimation, technique classification, metrics calculation, and comprehensive overlay generation.

## 🚀 Features

- **Complete Analysis Pipeline**: End-to-end video analysis from upload to insights
- **Frame Classification**: OpenAI-powered technique classification for gymnastics elements
- **Metrics Integration**: HRNet pose estimation and biomechanical metrics calculation
- **Overlay Generation**: Comprehensive video overlays with pose skeletons and metrics
- **MongoDB Integration**: Session and analytics data persistence
- **Asynchronous Processing**: Background job processing for video analysis
- **Cloudflare Stream**: Optional video streaming integration
- **High Performance**: Go implementation with concurrent processing
- **RESTful API**: Full REST API for all operations

## 📦 Components

### Core Services
- **Classification Service**: Technique detection using OpenAI GPT-4
- **Metrics Service**: HRNet pose estimation and biomechanical metrics
- **Video Processor**: Frame extraction and video processing
- **Overlay Service**: Comprehensive overlay video generation
- **Agent Service**: Integration with analytics agent for insights

### API Endpoints
- `POST /api/v1/analyze/complete` - Complete video analysis pipeline
- `POST /api/v1/classify/video` - Video classification only
- `POST /api/v1/overlay/generate` - Generate overlay video
- `GET /api/v1/analyze/status/:job_id` - Check job status
- `POST /api/v1/agent/session/:session_id` - Trigger agent insights

## 📋 Prerequisites

- **Go 1.21+**: [Install Go](https://golang.org/doc/install)
- **Python 3.8+**: Required for overlay generation scripts
- **MongoDB**: Optional, for session persistence
- **OpenAI API Key**: Required for classification (can be skipped with `technique_label`)
- **HRNet Metrics Server**: Required for pose estimation (default: `http://127.0.0.1:8100`)

## 🔧 Installation

### 1. Clone the Repository

```bash
git clone https://github.com/hemchande/motion-go-server.git
cd motion-go-server
```

### 2. Set Up Environment

```bash
cp env.example .env
# Edit .env with your configuration
```

### 3. Install Dependencies

```bash
# Install Go dependencies
go mod download

# Install Python dependencies (for overlay generation)
pip3 install numpy Pillow requests opencv-python-headless yt-dlp
```

### 4. Build the Server

```bash
# Using Make
make build

# Or directly with Go
go build -o bin/gymnastics-server ./cmd/server
```

## ⚙️ Configuration

### Environment Variables

```env
# Server Configuration
SERVER_PORT=5004
SERVER_HOST=0.0.0.0
GIN_MODE=release

# MongoDB (Optional)
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=gymnastics_analytics

# HRNet Metrics Server
ANALYTICS_SERVICE_URL=http://127.0.0.1:8100
METRICS_SERVER_URL=http://127.0.0.1:8100

# OpenAI (Required for classification)
OPENAI_API_KEY=your-openai-api-key-here

# Video Configuration
VIDEO_PROCESSING_DIR=./video_cache
VIDEO_OUTPUT_DIR=./output_videos
VIDEO_ANALYTICS_DIR=./analytics
```

## 🏃‍♂️ Running the Server

### Development Mode

```bash
# Build and run
make run

# Or directly
go run ./cmd/server/main.go
```

### Production Mode

```bash
# Set production mode
export GIN_MODE=release

# Build
make build

# Run
./bin/gymnastics-server
```

### Using Docker

```bash
# Build Docker image
docker build -t gymnastics-go-server .

# Run container
docker run -p 5004:5004 \
  -e OPENAI_API_KEY=your-key \
  -e METRICS_SERVER_URL=http://host.docker.internal:8100 \
  gymnastics-go-server
```

## 📖 Usage Examples

### Complete Video Analysis

```bash
curl -X POST http://localhost:5004/api/v1/analyze/complete \
  -F "video=@video.mp4" \
  -F "athlete_name=Test Athlete" \
  -F "session_type=Training" \
  -F "fps=30" \
  -F "generate_overlay=true" \
  -F "run_agent=false" \
  -F "technique_label=bb_front_aerial"
```

**Response:**
```json
{
  "job_id": "job_1234567890",
  "status": "processing",
  "check_status": "GET /api/v1/analyze/status/job_1234567890"
}
```

### Check Job Status

```bash
curl http://localhost:5004/api/v1/analyze/status/job_1234567890
```

### Generate Overlay Only

```bash
curl -X POST http://localhost:5004/api/v1/overlay/generate \
  -H "Content-Type: application/json" \
  -d '{
    "video_path": "/path/to/video.mp4",
    "session_id": "session_123",
    "insights_path": ""
  }'
```

### Classification Only

```bash
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@video.mp4" \
  -F "fps=10"
```

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────┐
│              Video Upload                            │
│         POST /api/v1/analyze/complete                │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│         Frame Extraction (Video Processor)           │
│         - Extract frames at specified FPS           │
│         - Save to temporary directory               │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│         Technique Classification                     │
│         - OpenAI GPT-4 classification               │
│         - Technique detection per frame             │
│         - Execution phase detection                 │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│         Metrics Calculation (HRNet Server)          │
│         - Pose estimation                           │
│         - Biomechanical metrics                     │
│         - Technique-specific metrics                │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│         Overlay Generation                           │
│         - Pose skeleton overlay                     │
│         - Metrics visualization                     │
│         - Technique labels                          │
└────────────────┬────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────┐
│         Results Storage                              │
│         - MongoDB (optional)                        │
│         - JSON files                                │
│         - Overlay videos                            │
└─────────────────────────────────────────────────────┘
```

## 📊 Pipeline Phases

The complete analysis pipeline consists of 6 phases:

1. **Phase 1: Frame Extraction** - Extract frames from video
2. **Phase 2: Classification** - Detect techniques (can be skipped with `technique_label`)
3. **Phase 3: Metrics** - Calculate pose and biomechanical metrics
4. **Phase 4: MongoDB Save** - Persist results (if MongoDB configured)
5. **Phase 5: Agent Insights** - Generate AI insights (optional)
6. **Phase 6: Overlay Generation** - Create comprehensive overlay video (optional)

## 🔍 Key Features Explained

### Technique Classification

The server can classify 99+ gymnastics techniques including:
- **Tumbling**: Back handspring, front tuck, back layout, etc.
- **Beam Elements**: Front aerial, back handspring, split jump, etc.
- **Jumps**: Split jump, ring jump, stag jump, etc.
- **Turns**: Pirouette, fouetté, chainé, etc.

### Metrics Calculation

Calculates 26+ biomechanical metrics per frame:
- **Pose Metrics**: Body alignment, torso angle, leg extension
- **Flight Metrics**: Flight time, elevation, height
- **Rotation Metrics**: Rotation angle, number of rotations
- **Technique-Specific**: Back arch angle, leg straightness, knee bend, etc.

### Overlay Generation

Generates comprehensive overlay videos with:
- **Pose Skeletons**: Real-time pose estimation overlay
- **Metrics Display**: Per-frame metrics visualization
- **Technique Labels**: Technique identification per frame
- **Fallback Logic**: Robust error handling with pose reuse

## 🌐 Deployment

### Fly.io Deployment

```bash
# Deploy to Fly.io
flyctl launch --no-deploy
flyctl secrets set OPENAI_API_KEY=your-key
flyctl deploy
```

### Docker Deployment

```bash
# Build
docker build -t gymnastics-go-server .

# Push to registry
docker tag gymnastics-go-server your-registry/gymnastics-go-server
docker push your-registry/gymnastics-go-server
```

### Google Cloud Run

See `DOCKER_DEPLOYMENT_GUIDE.md` for detailed instructions.

## 🧪 Testing

```bash
# Test health endpoint
curl http://localhost:5004/health

# Test classification
make test-classification

# Run all tests
go test ./...
```

## 📈 Performance

- **Frame Extraction**: ~1-2 seconds per video
- **Classification**: ~30-60 seconds (depends on frame count and OpenAI API)
- **Metrics Calculation**: ~2-3 minutes (depends on HRNet server)
- **Overlay Generation**: ~3-5 minutes per video
- **Concurrent Jobs**: Up to 10 concurrent video processing jobs

## 📚 Documentation

Additional documentation available:

- `CLASSIFICATION_SERVICE_README.md` - Classification service details
- `DOCKER_DEPLOYMENT_GUIDE.md` - Docker deployment instructions
- `FLY_DEPLOYMENT.md` - Fly.io deployment guide
- `QUICK_DEPLOYMENT_GUIDE.md` - Quick deployment reference
- `CLOUDFLARE_STREAM_INTEGRATION.md` - Cloudflare Stream setup
- `CDN_SETUP_GUIDE.md` - CDN configuration

## 🔗 Related Projects

- **HRNet Metrics Server**: [hrnet-metrics-server](https://github.com/hemchande/hrnet-metrics-server)
- **Analytics Agent**: [gymnastics-analytics-agent](https://github.com/hemchande/gymnastics-analytics-agent)

## 🤝 Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## 📄 License

MIT License - see LICENSE file for details

## 🆘 Support

For issues or questions:
- Check documentation files in the repository
- Review `QUICK_START_CLASSIFICATION.md` for setup help
- Open an issue on GitHub

## 🔗 API Documentation

### Complete Analysis Endpoint

**POST** `/api/v1/analyze/complete`

Upload a video for complete analysis including classification, metrics, and overlay generation.

**Form Data:**
- `video` (file, required): Video file to analyze
- `athlete_name` (string, optional): Athlete name
- `session_type` (string, optional): Session type (default: "Training")
- `fps` (int, optional): Frames per second for extraction (default: 10)
- `generate_overlay` (bool, optional): Generate overlay video (default: true)
- `run_agent` (bool, optional): Run agent insights (default: true)
- `technique_label` (string, optional): Skip classification, use this technique

**Response:**
```json
{
  "job_id": "job_1234567890",
  "status": "processing",
  "check_status": "GET /api/v1/analyze/status/job_1234567890",
  "eta": {
    "classification_metrics": "30-40 seconds",
    "overlay_video": "3-4 minutes",
    "agent_insights": "60-90 seconds"
  }
}
```

### Status Endpoint

**GET** `/api/v1/analyze/status/:job_id`

Check the status of an analysis job.

**Response:**
```json
{
  "job_id": "job_1234567890",
  "status": "completed",
  "current_phase": "completed",
  "total_frames": 146,
  "classifications": 146,
  "metrics_count": 146,
  "overlay_path": "comprehensive_overlays/COMPREHENSIVE_video_session123.mp4"
}
```

---

**Status**: Production Ready ✅

**Last Updated**: December 2025
