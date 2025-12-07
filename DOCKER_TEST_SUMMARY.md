# Docker Build & Test Summary

## ✅ Files Created

### 1. Dockerfile
- **Location**: `/Users/eishahemchand/meshTest/gymnastics-go-server/Dockerfile`
- **Type**: Multi-stage build
- **Base Images**: 
  - Builder: `golang:1.23-alpine`
  - Runtime: `alpine:latest`
- **Includes**: Python3, FFmpeg, MediaPipe, OpenCV, yt-dlp
- **Size**: ~200-300MB (estimated)

### 2. .dockerignore
- **Location**: `/Users/eishahemchand/meshTest/gymnastics-go-server/.dockerignore`
- **Purpose**: Excludes unnecessary files from build context
- **Excludes**: logs, videos, test files, IDE files, docs

### 3. docker-compose.yml
- **Location**: `/Users/eishahemchand/meshTest/gymnastics-go-server/docker-compose.yml`
- **Port**: 5004:5004
- **Volumes**: tmp, uploads
- **Health Checks**: Enabled
- **Auto-restart**: Yes

### 4. .env.docker
- **Location**: `/Users/eishahemchand/meshTest/gymnastics-go-server/.env.docker`
- **Contains**: 
  - ✅ OpenAI API Key (configured)
  - ⚠️  MongoDB URI (optional - server works without it)
  - ⚠️  Cloudflare credentials (optional)
- **Status**: Ready for use

### 5. build-and-test-docker.sh
- **Location**: `/Users/eishahemchand/meshTest/gymnastics-go-server/build-and-test-docker.sh`
- **Purpose**: Automated build and test script
- **Features**:
  - Checks Docker installation
  - Builds image
  - Runs container
  - Tests health endpoint
  - Shows logs
  - Provides helpful commands

## 🚀 Quick Start (Once Docker Desktop is Ready)

### Method 1: Using the Build Script (Recommended)
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server
./build-and-test-docker.sh
```

### Method 2: Manual Docker Commands
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server

# Build
docker build -t gymnastics-go-server:latest .

# Run
docker run -d \
  --name gymnastics-server \
  -p 5004:5004 \
  --env-file .env.docker \
  gymnastics-go-server:latest

# Test
curl http://localhost:5004/health

# Logs
docker logs -f gymnastics-server
```

### Method 3: Using Docker Compose
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server

# Start
docker-compose up -d

# Logs
docker-compose logs -f

# Stop
docker-compose down
```

## 🧪 Test Inference After Container is Running

### 1. Health Check
```bash
curl http://localhost:5004/health | python3 -m json.tool
```

Expected response:
```json
{
  "status": "healthy",
  "mediapipe_server": "running",
  "mongodb": "disconnected",
  "system_metrics": {
    "active_goroutines": 47,
    "memory_usage_mb": 6.02
  }
}
```

### 2. Test Classification (YouTube)
```bash
curl -X POST http://localhost:5004/api/v1/classify/youtube \
  -H 'Content-Type: application/json' \
  -d '{
    "youtube_url": "https://www.youtube.com/watch?v=es5AEDV5i0E",
    "start_time": 7,
    "end_time": 9,
    "fps": 10
  }'
```

Expected response:
```json
{
  "job_id": "job_xxxxx",
  "status": "processing",
  "message": "Classification job submitted"
}
```

### 3. Check Job Status
```bash
JOB_ID="job_xxxxx"  # From previous response
curl http://localhost:5004/api/v1/classify/job/$JOB_ID | python3 -m json.tool
```

### 4. Test Local Video Upload
```bash
curl -X POST http://localhost:5004/api/v1/classify/video \
  -F "video=@/path/to/video.mp4"
```

## 🐳 Docker Status Check

### Is Docker Running?
```bash
docker info
```

### View Running Containers
```bash
docker ps
```

### View All Containers (including stopped)
```bash
docker ps -a
```

### View Images
```bash
docker images | grep gymnastics
```

## 🔧 Troubleshooting

### Issue: Docker daemon not running
**Solution**: Start Docker Desktop from Applications

### Issue: Port 5004 already in use
**Solution**: 
```bash
# Stop existing server
lsof -ti:5004 | xargs kill -9

# Or change port in docker-compose.yml
```

### Issue: Build fails with "credential helper" error
**Solution**:
```bash
# Update Docker config
mkdir -p ~/.docker
cat > ~/.docker/config.json << 'EOF'
{
  "credsStore": ""
}
EOF
```

### Issue: OpenAI API quota exceeded
**Solution**: 
1. Check your OpenAI account balance
2. Add credits to your account
3. Restart container with new API key

### Issue: Container exits immediately
**Solution**:
```bash
# Check logs
docker logs gymnastics-server

# Common causes:
# - Missing OPENAI_API_KEY
# - Port already in use
# - Build failed
```

## 📊 Environment Variables Reference

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `OPENAI_API_KEY` | ✅ Yes | - | OpenAI API key for classification |
| `PORT` | No | 5004 | Server port |
| `GIN_MODE` | No | release | Gin framework mode |
| `MONGODB_URI` | No | - | MongoDB connection (optional) |
| `CLOUDFLARE_ACCOUNT_ID` | No | - | Cloudflare Stream (optional) |
| `CLOUDFLARE_API_TOKEN` | No | - | Cloudflare Stream (optional) |
| `MEDIAPIPE_SERVER_URL` | No | localhost:8000 | External MediaPipe server |
| `ANALYTICS_SERVICE_URL` | No | localhost:8080 | Analytics service |

## ☁️  Cloud Deployment

### Google Cloud Run
```bash
# Build and push
gcloud builds submit --tag gcr.io/PROJECT_ID/gymnastics-server

# Deploy
gcloud run deploy gymnastics-server \
  --image gcr.io/PROJECT_ID/gymnastics-server \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars OPENAI_API_KEY="your-key" \
  --memory 2Gi \
  --cpu 2 \
  --max-instances 10
```

**Cost**: $10-30/month

### Railway.app
1. Connect GitHub repository
2. Railway auto-detects Dockerfile
3. Add environment variables in dashboard
4. Click Deploy

**Cost**: $5-20/month

### AWS App Runner
```bash
# Push to ECR
aws ecr create-repository --repository-name gymnastics-server
aws ecr get-login-password | docker login --username AWS --password-stdin ECR_URL

docker tag gymnastics-go-server:latest ECR_URL/gymnastics-server:latest
docker push ECR_URL/gymnastics-server:latest

# Deploy via AWS Console or CLI
```

**Cost**: $15-40/month

## 📈 Performance Expectations

### Docker Container
- **Startup Time**: 2-5 seconds
- **Memory Usage**: ~50-100MB idle
- **Memory per Request**: ~10-20MB
- **Concurrent Requests**: 4 workers (configurable)

### Classification Performance
- **Frame Extraction**: ~1-2s for 10 frames
- **OpenAI API Call**: ~2-5s per batch of 10 frames
- **Total Time**: ~10-30s for typical video segment

### Resource Limits
- **CPU**: 2 vCPU recommended
- **Memory**: 2-4GB recommended
- **Disk**: 1GB for image + temp files

## ✅ Verification Checklist

Before deploying to production:

- [ ] Docker image builds successfully
- [ ] Container starts without errors
- [ ] Health endpoint responds
- [ ] Classification works with test video
- [ ] Environment variables are set
- [ ] Logs show no errors
- [ ] Port 5004 is accessible
- [ ] OpenAI API key has credits
- [ ] Cloud deployment tested (if applicable)

## 📝 Next Steps

1. **Local Testing** (Now)
   - [ ] Start Docker Desktop
   - [ ] Run `./build-and-test-docker.sh`
   - [ ] Test with sample video
   - [ ] Verify logs

2. **Cloud Deployment** (After local testing)
   - [ ] Choose cloud provider
   - [ ] Set up account/project
   - [ ] Configure secrets/env vars
   - [ ] Deploy container
   - [ ] Test production endpoint

3. **Integration** (After deployment)
   - [ ] Update Python scripts to use new URL
   - [ ] Test end-to-end workflow
   - [ ] Monitor performance
   - [ ] Set up alerts/logging

## 🔗 Resources

- **Docker Documentation**: https://docs.docker.com/
- **Go Server Code**: `/Users/eishahemchand/meshTest/gymnastics-go-server/`
- **Deployment Guide**: `DOCKER_DEPLOYMENT_GUIDE.md`
- **Build Script**: `build-and-test-docker.sh`
- **Environment Config**: `.env.docker`

## 📞 Support

If you encounter issues:
1. Check `docker logs gymnastics-server`
2. Verify environment variables
3. Check OpenAI API quota
4. Ensure Docker Desktop is running
5. Review Dockerfile for any syntax errors























