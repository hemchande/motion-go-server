# Video Upload & Classification Feature 🎬

## Overview

The gymnastics classification server now supports **direct video upload** and automatic frame extraction! Upload a video, and the server will:
1. Accept the video file via multipart upload
2. Extract frames using ffmpeg
3. Submit frames for classification  
4. Automatically clean up temporary files
5. Return classifications for all detected techniques

---

## ✨ New Endpoint

### `POST /api/v1/classify/video`

Upload a gymnastics video for automatic frame extraction and technique classification.

#### Request Format

**Content-Type:** `multipart/form-data`

**Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `video` | File | ✅ Yes | - | Video file (MP4, MOV, AVI, etc.) |
| `fps` | Integer | No | 10 | Frames per second to extract |
| `start_time` | Float | No | 0 | Start time in seconds |
| `end_time` | Float | No | - | End time in seconds (end of video if not specified) |
| `auto_cleanup` | Boolean | No | true | Automatically cleanup frames after processing |

---

## 📝 Example Usage

### Basic Upload (curl)

```bash
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@/path/to/gymnastics_routine.mp4" \
  -F "fps=10"
```

### With Time Range

Extract and classify only frames between 5-15 seconds:

```bash
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@/path/to/routine.mp4" \
  -F "fps=10" \
  -F "start_time=5" \
  -F "end_time=15"
```

### Keep Frames (No Cleanup)

```bash
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@/path/to/routine.mp4" \
  -F "fps=10" \
  -F "auto_cleanup=false"
```

---

## 🔄 Response Format

### Success Response (202 Accepted)

```json
{
  "job_id": "job_1760203491950752000",
  "status": "pending",
  "frame_count": 20,
  "frames_directory": "/tmp/frames_upload_...",
  "auto_cleanup": true,
  "video_info": {
    "duration_seconds": 4.041,
    "fps": 29.92,
    "width": 480,
    "height": 480,
    "total_frames_estimate": 120
  },
  "extraction_time_ms": 531,
  "message": "Video processed successfully. Frames extracted and classification job submitted."
}
```

### Error Responses

**400 Bad Request** - Invalid parameters or missing video file
```json
{
  "error": "No video file provided. Use 'video' field in multipart form."
}
```

**500 Internal Server Error** - ffmpeg not available or processing failed
```json
{
  "error": "Video processing not available: ffmpeg not found..."
}
```

---

## 🎯 Complete Workflow

### Step 1: Upload Video

```bash
RESPONSE=$(curl -s -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@gymnastics_routine.mp4" \
  -F "fps=10")

JOB_ID=$(echo "$RESPONSE" | python3 -c "import sys,json; print(json.load(sys.stdin)['job_id'])")
```

### Step 2: Monitor Progress

```bash
curl http://localhost:5004/api/v1/classify/job/$JOB_ID
```

### Step 3: Get Results

Once status is `completed`, retrieve the full classification results:

```bash
curl http://localhost:5004/api/v1/classify/job/$JOB_ID > results.json
```

Example result structure:
```json
{
  "job_id": "job_1760203491950752000",
  "status": "completed",
  "processing_time_ms": 15234.5,
  "result": {
    "frame_mappings": {
      "frame_000001.png": {
        "frame_name": "frame_000001.png",
        "action": "bb_salto_backward_tucked",
        "class_id": 70
      },
      "frame_000002.png": {
        "frame_name": "frame_000002.png",
        "action": "bb_salto_backward_tucked",
        "class_id": 70
      }
    },
    "total_frames": 20,
    "batch_count": 2,
    "avg_batch_ms": 7617.25
  }
}
```

---

## 🐍 Python Integration

```python
import requests
import time

# Upload video
with open('gymnastics_routine.mp4', 'rb') as video_file:
    response = requests.post(
        'http://localhost:5004/api/v1/classify/video',
        files={'video': video_file},
        data={'fps': '10', 'auto_cleanup': 'true'}
    )

job_data = response.json()
job_id = job_data['job_id']
print(f"Video uploaded! Job ID: {job_id}")
print(f"Extracted {job_data['frame_count']} frames in {job_data['extraction_time_ms']}ms")

# Monitor status
while True:
    status_response = requests.get(f'http://localhost:5004/api/v1/classify/job/{job_id}')
    status_data = status_response.json()
    
    print(f"Status: {status_data['status']}")
    
    if status_data['status'] == 'completed':
        # Get results
        classifications = status_data['result']['frame_mappings']
        print(f"\nFound {len(classifications)} techniques:")
        for frame, classification in list(classifications.items())[:5]:
            print(f"  {frame}: {classification['action']}")
        break
    elif status_data['status'] == 'failed':
        print(f"Error: {status_data.get('error')}")
        break
    
    time.sleep(2)
```

---

## ⚙️ Requirements

### System Dependencies

The video upload feature requires **ffmpeg** and **ffprobe** to be installed:

```bash
# macOS
brew install ffmpeg

# Ubuntu/Debian
sudo apt-get install ffmpeg

# Verify installation
ffmpeg -version
ffprobe -version
```

### Server automatically checks for ffmpeg

If ffmpeg is not available, the endpoint will return:
```json
{
  "error": "Video processing not available: ffmpeg not found. Install with: brew install ffmpeg"
}
```

---

## 📊 Performance Metrics

### Frame Extraction
- **Small video (4s, 480p):** ~500ms for 20 frames
- **Medium video (30s, 720p):** ~2-3s for 300 frames
- **Large video (60s, 1080p):** ~5-8s for 600 frames

### Total Processing Time
```
Total Time = Extraction Time + Classification Time + Network Latency

Example (20 frames):
  - Upload: ~200ms (for 200KB video)
  - Extraction: ~500ms
  - Classification: ~15s (2 batches × 7-8s each)
  - Total: ~16s
```

### Recommended FPS Settings

| Video Type | FPS | Frames per 10s | Use Case |
|------------|-----|----------------|----------|
| Quick Analysis | 5 | 50 | Fast preliminary scan |
| **Standard** | **10** | **100** | **Recommended default** |
| Detailed | 15 | 150 | Detailed technique analysis |
| Frame-by-frame | 30 | 300 | Research/debugging |

**💡 Tip:** Higher FPS = more detailed analysis but slower processing and higher OpenAI API costs.

---

## 💰 Cost Estimation

### OpenAI Vision API Costs

- **Per Batch (10 frames):** ~$0.03-0.05
- **Per Video:**
  - 5 fps (20 frames): ~$0.06-0.10
  - 10 fps (40 frames): ~$0.12-0.20
  - 30 fps (120 frames): ~$0.36-0.60

### Monthly Estimates

| Videos/Month | FPS | Est. Cost |
|--------------|-----|-----------|
| 100 | 10 | ~$15-20 |
| 500 | 10 | ~$75-100 |
| 1000 | 10 | ~$150-200 |

---

## 🗑️ Automatic Cleanup

### How It Works

When `auto_cleanup=true` (default):
1. Video is uploaded to `/tmp/upload_{timestamp}_{filename}.mp4`
2. Frames are extracted to `/tmp/frames_{video_name}_{timestamp}/`
3. Video file is deleted immediately after extraction
4. **Frames are cleaned up** after the classification job completes (or fails)
5. A goroutine monitors job status and triggers cleanup

### Manual Cleanup

If you set `auto_cleanup=false`:
```bash
# Frames remain in the directory specified in response
# frames_directory: "/tmp/frames_upload_..."

# Manually cleanup when done
rm -rf /tmp/frames_upload_*
```

---

## 🎯 Use Cases

### 1. Competition Analysis
```bash
# Analyze full beam routine
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@beam_finals.mp4" \
  -F "fps=10"
```

### 2. Training Session Snippet
```bash
# Analyze 10-second segment
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@training_session.mp4" \
  -F "fps=5" \
  -F "start_time=45" \
  -F "end_time=55"
```

### 3. Detailed Technique Study
```bash
# High frame rate for detailed analysis
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@double_salto.mp4" \
  -F "fps=30"
```

---

## 🔧 Technical Details

### Supported Video Formats

- **Container:** MP4, MOV, AVI, MKV, WEBM
- **Codecs:** H.264, H.265, VP8, VP9, MPEG-4
- **Resolution:** Any (480p-1080p recommended)
- **Max Size:** 500 MB (configurable in code)

### Frame Extraction Process

1. **Upload received** → Saved to temp directory
2. **ffprobe** → Extract video metadata (duration, fps, resolution)
3. **ffmpeg** → Extract frames as PNG files
   ```bash
   ffmpeg -i video.mp4 -vf fps=10 -q:v 2 frame_%06d.png
   ```
4. **Submit frames** → Send to classification queue
5. **Cleanup** → Delete video and (optionally) frames

### Concurrent Processing

- Video uploads are handled immediately
- Frame extraction runs synchronously (blocks request)
- Classification runs asynchronously in worker pool
- Multiple videos can be uploaded simultaneously

---

## 🚀 Advanced Features

### Custom Processing Pipeline

You can integrate video upload with your existing Python scripts:

```python
# After receiving job_id from upload
response = requests.post('http://localhost:5004/api/v1/call-python', json={
    'script': 'your_custom_analysis.py',
    'args': [job_id, 'additional_params'],
    'timeout_s': 120
})
```

### Batch Video Processing

```bash
#!/bin/bash
for video in videos/*.mp4; do
  echo "Processing $video..."
  curl -X POST http://localhost:5004/api/v1/classify/video \
    -F "video=@$video" \
    -F "fps=10" \
    -F "auto_cleanup=true"
  sleep 2
done
```

---

## 🐛 Troubleshooting

### Error: "ffmpeg not found"
```bash
# Install ffmpeg
brew install ffmpeg  # macOS
sudo apt install ffmpeg  # Linux

# Verify
which ffmpeg
```

### Error: "Failed to extract frames"
- Check video file is not corrupted
- Try with different fps setting
- Verify ffmpeg can read the video:
  ```bash
  ffmpeg -i your_video.mp4
  ```

### Slow Processing
- Reduce fps (try 5 instead of 10)
- Use shorter time ranges with `start_time`/`end_time`
- Check network speed to server

### Frames Not Cleaning Up
- Check server logs for cleanup goroutine messages
- Manually clean with: `rm -rf /tmp/frames_*`
- Set explicit cleanup with `auto_cleanup=true`

---

## 📈 Monitoring

### Check Active Jobs
```bash
curl http://localhost:5004/api/v1/classify/jobs
```

### Service Metrics
```bash
curl http://localhost:5004/api/v1/classify/metrics
```

### Server Logs
```bash
tail -f gymnastics-go-server/server_video.log
```

Look for:
- `📹 Received video upload` - Upload successful
- `🎬 Extracting frames` - Extraction started
- `✅ Extracted N frames` - Extraction complete
- `📋 Classification job submitted` - Job queued
- `🗑️ Cleaning up frames` - Cleanup triggered

---

## 🎓 Best Practices

### 1. FPS Selection
- **Training videos:** 5-10 fps
- **Competition analysis:** 10-15 fps
- **Slow-motion study:** 30 fps

### 2. Time Ranges
- Use `start_time`/`end_time` to focus on specific skills
- Reduces processing time and API costs
- Example: Analyze only the tumbling pass (seconds 12-18)

### 3. Cleanup Strategy
- Use `auto_cleanup=true` for one-time analysis
- Use `auto_cleanup=false` if you need to reprocess frames
- Monitor disk space with high-volume uploads

### 4. Error Handling
- Always check response status code
- Monitor job status until `completed` or `failed`
- Implement retries for transient failures

---

## 📚 Related Documentation

- **[Classification Service README](./CLASSIFICATION_SERVICE_README.md)** - Full API documentation
- **[Test Results](./CLASSIFICATION_TEST_RESULTS.md)** - Detailed test metrics
- **[Deployment Summary](./CLASSIFICATION_SERVER_DEPLOYMENT_SUMMARY.md)** - Setup guide

---

## 🎉 Summary

The video upload feature provides a **complete end-to-end solution**:

✅ Upload gymnastics videos directly  
✅ Automatic frame extraction with ffmpeg  
✅ Asynchronous classification with OpenAI Vision  
✅ 95 FineGym technique classes supported  
✅ Automatic cleanup of temporary files  
✅ Real-time job monitoring  
✅ Python and curl integration examples  

**No manual frame extraction needed - just upload and get results!** 🎯🤸‍♀️

