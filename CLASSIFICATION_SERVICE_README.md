# Gymnastics Frame Classification Service

## Overview

An asynchronous Go service for classifying gymnastics video frames using OpenAI's Vision API. The service uses goroutines for concurrent processing and provides RESTful APIs for job submission and monitoring.

## Features

- ✨ **Asynchronous Processing**: Goroutine-based worker pool for concurrent frame analysis
- 🔄 **Job Queue System**: Channel-based job queue with configurable worker count
- 💾 **Built-in Caching**: Results are cached for fast retrieval
- 📊 **Real-time Metrics**: Monitor job status, queue depth, and processing times
- 🎯 **FineGym Classes**: Supports 99 gymnastics techniques from the FineGym dataset
- 🔍 **Batch Processing**: Processes frames in batches of 10 for optimal API usage

## Architecture

```
Client → REST API → Job Queue → Worker Pool (4 goroutines) → OpenAI Vision API
                         ↓
                   Job Storage + Cache
```

### Key Components

1. **ClassificationService**: Core service managing workers and job queue
2. **Worker Pool**: 4 concurrent goroutines processing classification jobs
3. **Job Queue**: Buffered channel (capacity: 100) for pending jobs
4. **Cache**: In-memory cache for completed results

## API Endpoints

### 1. Submit Classification Job
```bash
POST /api/v1/classify/submit
```

**Request:**
```json
{
  "frame_paths": [
    "/absolute/path/to/frame1.png",
    "/absolute/path/to/frame2.png"
  ]
}
```

**Response:**
```json
{
  "job_id": "job_1234567890",
  "status": "pending",
  "frame_count": 2,
  "message": "Job submitted successfully"
}
```

### 2. Classify Frames from Directory
```bash
POST /api/v1/classify/directory
```

**Request:**
```json
{
  "directory": "/path/to/frames",
  "pattern": "*.png",
  "start_frame": 120112,
  "end_frame": 120134
}
```

### 3. Get Job Status
```bash
GET /api/v1/classify/job/{job_id}
```

**Response (Completed):**
```json
{
  "job_id": "job_1234567890",
  "status": "completed",
  "created_at": "2025-10-11T10:30:00Z",
  "completed_at": "2025-10-11T10:31:00Z",
  "processing_time_ms": 45230.5,
  "result": {
    "frame_mappings": {
      "frame_120112.png": {
        "frame_name": "frame_120112.png",
        "action": "bb_salto_backward_tucked",
        "class_id": 70
      }
    },
    "batch_results": [...],
    "total_frames": 23,
    "batch_count": 3,
    "avg_batch_ms": 15076.8
  }
}
```

### 4. List All Jobs
```bash
GET /api/v1/classify/jobs
```

### 5. Get Service Metrics
```bash
GET /api/v1/classify/metrics
```

**Response:**
```json
{
  "total_jobs": 15,
  "pending": 2,
  "processing": 1,
  "completed": 10,
  "failed": 2,
  "queue_size": 2,
  "queue_capacity": 100,
  "worker_pool_size": 4,
  "cache_size": 10
}
```

### 6. Get FineGym Classes
```bash
GET /api/v1/classify/classes
```

## FineGym Classes

The service supports 99 gymnastics techniques across 4 apparatus:

- **VT (Vault)**: 6 classes - roundoffs, flicflacs, saltos
- **FX (Floor Exercise)**: 35 classes - leaps, jumps, turns, saltos
- **BB (Balance Beam)**: 33 classes - leaps, jumps, turns, saltos, acrobatic elements
- **UB (Uneven Bars)**: 25 classes - circles, giants, transitions, releases

Example classes:
- `bb_salto_backward_tucked` (Class 70)
- `fx_double_salto_backward_stretched` (Class 31)
- `ub_giant_circle_backward` (Class 79)

## Setup & Configuration

### 1. Environment Variables

Create a `.env` file or set environment variables:

```bash
OPENAI_API_KEY=sk-your-api-key-here
```

### 2. Build the Server

```bash
cd gymnastics-go-server
go build -o bin/classification-server cmd/server/main.go
```

### 3. Run the Server

```bash
# Development mode
go run cmd/server/main.go

# Production mode (using binary)
./bin/classification-server
```

The server will start on `http://localhost:8080` by default.

### 4. Worker Configuration

Modify worker pool size in `cmd/server/main.go`:

```go
// Initialize Classification service with goroutine workers
classificationService := services.NewClassificationService("", 4) // 4 concurrent workers
```

## Testing

### Run Test Suite

```bash
# Make sure server is running first
go run test_classification.go
```

### Test Output

```
🧪 Starting Classification Service Tests
============================================================

📍 Test 1: Checking server health...
✅ Server is healthy

📍 Test 2: Fetching FineGym classes...
✅ Retrieved 99 gymnastics classes

📍 Test 3: Looking for test frames...
✅ Found 23 frames in frames_segment

📍 Test 4: Submitting classification job...
✅ Job submitted: job_1697025000

📍 Test 5: Monitoring job status...
   [1] Status: processing
   [2] Status: processing
   [3] Status: completed
✅ Job completed in 45230.50 ms

📍 Test 6: Retrieving final results...
   Total classifications: 23
   Sample classifications:
   - frame_120112.png: [70] bb_salto_backward_tucked
   - frame_120113.png: [70] bb_salto_backward_tucked
   📄 Full results saved to: classification_results_job_1697025000.json
```

### Manual API Testing

```bash
# Get health status
curl http://localhost:8080/health

# Get metrics
curl http://localhost:8080/api/v1/classify/metrics

# Get all gymnastics classes
curl http://localhost:8080/api/v1/classify/classes

# Submit a job (replace with your frame paths)
curl -X POST http://localhost:8080/api/v1/classify/submit \
  -H "Content-Type: application/json" \
  -d '{
    "frame_paths": [
      "/absolute/path/frame1.png",
      "/absolute/path/frame2.png"
    ]
  }'

# Check job status (replace {job_id})
curl http://localhost:8080/api/v1/classify/job/{job_id}
```

## Performance Metrics

### Processing Times

- **Single Frame**: ~500-800ms (OpenAI API latency)
- **Batch of 10**: ~5-8 seconds
- **Full Routine (23 frames)**: ~45 seconds (3 batches)

### Cost Estimation

- **OpenAI Vision API**: ~$0.03-0.05 per batch (10 frames)
- **Full Routine (23 frames)**: ~$0.10-0.15

### Throughput

- **4 Workers**: Can process 4 batches concurrently
- **Theoretical Max**: ~40 frames/minute per worker
- **With 4 Workers**: ~160 frames/minute

## Monitoring & Observability

### Health Check

```bash
curl http://localhost:8080/health
```

Returns system metrics including:
- Active goroutines
- Memory usage
- Database status
- MediaPipe server status

### Service Metrics

```bash
curl http://localhost:8080/api/v1/classify/metrics
```

Monitor:
- Job queue depth
- Worker utilization
- Cache hit rate
- Success/failure rates

## Error Handling

The service handles various error scenarios:

1. **Queue Full**: Returns HTTP 500 if queue capacity exceeded
2. **OpenAI API Errors**: Retries not implemented (returns error)
3. **Frame Not Found**: Skips frame and continues processing
4. **Invalid JSON Response**: Logs error and fails batch

## Production Considerations

### Scaling

- **Horizontal**: Deploy multiple instances with load balancer
- **Vertical**: Increase worker pool size based on CPU cores
- **Queue Size**: Increase channel buffer for high-load scenarios

### Security

- ✅ Use environment variables for API keys (never hardcode)
- ✅ Add authentication middleware for API endpoints
- ✅ Rate limiting per client
- ✅ HTTPS in production

### Reliability

- Consider adding Redis for distributed job storage
- Implement job persistence (currently in-memory)
- Add retry logic for transient OpenAI API failures
- Implement dead-letter queue for failed jobs

## Integration with Existing Services

The classification service integrates seamlessly with:

- **Video Handler**: Process frames extracted from uploaded videos
- **Database Service**: Store classification results in MongoDB
- **Cache Service**: Share cache with other video processing services
- **Python Service**: Coordinate with MediaPipe analysis

## Example Use Cases

### 1. Real-time Coaching Feedback
```
Video Upload → Frame Extraction → Classification → Technique Analysis → Feedback
```

### 2. Routine Analysis
```
Competition Video → Frame Classification → Skill Detection → Difficulty Calculation
```

### 3. Training Progress Tracking
```
Training Videos → Technique Classification → Progress Dashboard → Insights
```

## Troubleshooting

### Server Won't Start
- Check if port 8080 is available
- Verify OPENAI_API_KEY is set
- Check MongoDB connection

### Jobs Stuck in Processing
- Check OpenAI API key validity
- Verify frame paths are absolute and exist
- Check OpenAI API rate limits

### Low Performance
- Increase worker pool size
- Check network latency to OpenAI API
- Monitor goroutine count and memory

## Future Enhancements

- [ ] Add Redis for distributed caching
- [ ] Implement job persistence to database
- [ ] Add webhook notifications for job completion
- [ ] Support video URL input (auto-extract frames)
- [ ] Add confidence scores from OpenAI
- [ ] Implement custom model fine-tuning
- [ ] Add batch export to CSV/JSON
- [ ] Create visualization dashboard

## License

Part of the Motion Labs AI Gymnastics Analytics Platform.

