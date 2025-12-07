# Docker Deployment Guide for Gymnastics Go Server

## 📦 Docker Files Created

### 1. Dockerfile
Multi-stage build optimized for production:
- **Stage 1**: Build Go binary using `golang:1.23-alpine`
- **Stage 2**: Minimal runtime image with Alpine Linux
- Includes Python3, FFmpeg, and necessary Python packages
- Final image size: ~200-300MB

### 2. .dockerignore
Excludes unnecessary files from the Docker build context:
- Build artifacts, test files, logs
- IDE and OS files
- Video files and large datasets
- Documentation files

### 3. docker-compose.yml
Orchestration configuration for easy deployment:
- Port mapping: 5004:5004
- Environment variable management
- Volume mounts for temporary files and uploads
- Health checks and automatic restart
- Custom network for service communication

## 🚀 Quick Start

### Build the Docker Image

```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server

# Build the image
docker build -t gymnastics-go-server:latest .

# Or build with specific tag
docker build -t gymnastics-go-server:v1.0.0 .
```

### Run with Docker

```bash
# Run with environment variables
docker run -d \
  --name gymnastics-server \
  -p 5004:5004 \
  -e OPENAI_API_KEY="your-api-key" \
  -e MONGODB_URI="your-mongodb-uri" \
  -e CLOUDFLARE_ACCOUNT_ID="your-account-id" \
  -e CLOUDFLARE_API_TOKEN="your-api-token" \
  gymnastics-go-server:latest

# Check logs
docker logs -f gymnastics-server

# Stop the container
docker stop gymnastics-server

# Remove the container
docker rm gymnastics-server
```

### Run with Docker Compose

```bash
# Create .env file with your credentials
cat > .env << EOF
OPENAI_API_KEY=sk-proj-your-api-key-here
MONGODB_URI=mongodb+srv://...
CLOUDFLARE_ACCOUNT_ID=your-account-id
CLOUDFLARE_API_TOKEN=your-api-token
MEDIAPIPE_SERVER_URL=http://localhost:8000
ANALYTICS_SERVICE_URL=http://localhost:8080
EOF

# Start the service
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the service
docker-compose down
```

## 🌐 Cloud Deployment Options

### Option 1: Google Cloud Run (Recommended for Go Server)

**Advantages:**
- Serverless, pay-per-use
- Auto-scaling from 0 to N instances
- No infrastructure management
- Free tier: 2 million requests/month

**Deployment:**
```bash
# Install Google Cloud SDK first
gcloud auth login
gcloud config set project YOUR_PROJECT_ID

# Build and push to Container Registry
gcloud builds submit --tag gcr.io/YOUR_PROJECT_ID/gymnastics-server

# Deploy to Cloud Run
gcloud run deploy gymnastics-server \
  --image gcr.io/YOUR_PROJECT_ID/gymnastics-server \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars OPENAI_API_KEY="your-key" \
  --memory 2Gi \
  --cpu 2 \
  --timeout 300 \
  --max-instances 10
```

**Cost Estimate:**
- CPU: $0.00002400/vCPU-second
- Memory: $0.00000250/GiB-second
- Requests: First 2M free, then $0.40/M
- **Estimated: $10-30/month for moderate usage**

### Option 2: AWS App Runner

**Advantages:**
- Similar to Cloud Run
- Integrated with AWS ecosystem
- Auto-scaling and load balancing

**Deployment:**
```bash
# Build and push to ECR
aws ecr create-repository --repository-name gymnastics-server
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com

docker tag gymnastics-go-server:latest YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/gymnastics-server:latest
docker push YOUR_ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/gymnastics-server:latest

# Create App Runner service via AWS Console or CLI
aws apprunner create-service \
  --service-name gymnastics-server \
  --source-configuration file://apprunner-config.json
```

**Cost Estimate:**
- Provisioned: $0.007/GB-hour + $0.064/vCPU-hour
- Active requests: $0.064/vCPU-hour
- **Estimated: $15-40/month**

### Option 3: Railway.app (Easiest)

**Advantages:**
- Simplest deployment process
- GitHub integration
- Automatic SSL
- Built-in monitoring

**Deployment:**
1. Connect Railway to your GitHub repo
2. Railway auto-detects Dockerfile
3. Set environment variables in Railway dashboard
4. Deploy with one click

**Cost Estimate:**
- $5/month for hobby plan
- $0.000231/GB-second + $0.000463/vCPU-second
- **Estimated: $5-20/month**

### Option 4: Azure Container Instances

**Deployment:**
```bash
# Create resource group
az group create --name gymnastics-rg --location eastus

# Create container registry
az acr create --resource-group gymnastics-rg --name gymnasticsacr --sku Basic

# Build and push
az acr build --registry gymnasticsacr --image gymnastics-server:latest .

# Deploy container
az container create \
  --resource-group gymnastics-rg \
  --name gymnastics-server \
  --image gymnasticsacr.azurecr.io/gymnastics-server:latest \
  --cpu 2 \
  --memory 4 \
  --ports 5004 \
  --environment-variables OPENAI_API_KEY="your-key"
```

**Cost Estimate:**
- 2 vCPU, 4GB RAM: ~$60/month
- **Estimated: $30-60/month**

## 🔧 Server Architecture

### Current Server Components

```
gymnastics-go-server/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── handlers/               # HTTP request handlers
│   │   ├── classification.go   # Classification endpoints
│   │   ├── youtube.go          # YouTube video processing
│   │   └── video_analysis.go   # Distributed analysis
│   ├── services/               # Business logic
│   │   ├── classification.go   # OpenAI classification service
│   │   ├── video_processing.go # Video extraction & processing
│   │   └── video_analysis.go   # Distributed analysis orchestration
│   └── models/                 # Data structures
├── Dockerfile                  # ✅ NEW
├── docker-compose.yml          # ✅ NEW
└── .dockerignore               # ✅ NEW
```

### Key Features

1. **Classification Service** (Port 5004)
   - Tree of Thought classification using OpenAI Vision API
   - 4 worker goroutines for concurrent processing
   - Job queue with async processing

2. **Video Processing**
   - YouTube video download (yt-dlp)
   - Frame extraction (FFmpeg)
   - Video upload endpoint

3. **Distributed Analysis** (NEW)
   - Parallel classification + analytics
   - Technique-to-metrics mapping
   - Result consolidation

## 🔍 Health Check & Monitoring

### Health Check Endpoint
```bash
curl http://localhost:5004/health
```

**Response:**
```json
{
  "status": "healthy",
  "mediapipe_server": "running",
  "mongodb": "connected",
  "system_metrics": {
    "active_goroutines": 47,
    "memory_usage_mb": 6.02,
    "memory_sys_mb": 226.03,
    "gc_runs": 24149
  },
  "performance_config": {
    "max_workers": 4,
    "chunk_size_kb": 16,
    "request_timeout": 30
  }
}
```

### Monitoring in Production

**Prometheus Metrics:**
Add to `main.go`:
```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

// In main()
router.GET("/metrics", gin.WrapH(promhttp.Handler()))
```

**Grafana Dashboard:**
- Request rate, latency, error rate
- Classification job queue length
- Memory and CPU usage
- OpenAI API calls and quota

## 🔒 Security Best Practices

### 1. Environment Variables
**Never hardcode secrets in Dockerfile or code!**

Use Docker secrets or cloud provider secret management:
```bash
# Google Cloud Secret Manager
gcloud run deploy gymnastics-server \
  --set-secrets OPENAI_API_KEY=openai-key:latest

# AWS Secrets Manager
aws secretsmanager create-secret \
  --name openai-api-key \
  --secret-string "your-key"
```

### 2. Network Security
- Use HTTPS in production (Cloud Run/App Runner handle this)
- Implement rate limiting
- Add CORS restrictions
- Use API keys for authentication

### 3. Resource Limits
```yaml
# docker-compose.yml
services:
  gymnastics-server:
    deploy:
      resources:
        limits:
          cpus: '2'
          memory: 4G
        reservations:
          cpus: '1'
          memory: 2G
```

## 📊 Performance Optimization

### Multi-Stage Build Benefits
1. **Smaller image size**: ~200MB vs 1GB+
2. **Faster deployments**: Less data to transfer
3. **Better security**: No build tools in production image

### Go Server Advantages
- **Concurrency**: 4 worker goroutines handle multiple classifications
- **Low memory**: ~6MB per request vs Python's ~50MB
- **Fast startup**: <1 second vs Python's 5-10 seconds
- **No GIL**: True parallel processing

## 🚦 CI/CD Pipeline Example

### GitHub Actions
Create `.github/workflows/deploy.yml`:
```yaml
name: Deploy to Cloud Run

on:
  push:
    branches: [ main ]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      
      - name: Setup Cloud SDK
        uses: google-github-actions/setup-gcloud@v0
        with:
          project_id: ${{ secrets.GCP_PROJECT_ID }}
          service_account_key: ${{ secrets.GCP_SA_KEY }}
      
      - name: Build and Push
        run: |
          gcloud builds submit --tag gcr.io/${{ secrets.GCP_PROJECT_ID }}/gymnastics-server
      
      - name: Deploy
        run: |
          gcloud run deploy gymnastics-server \
            --image gcr.io/${{ secrets.GCP_PROJECT_ID }}/gymnastics-server \
            --platform managed \
            --region us-central1
```

## 📝 Next Steps

1. **Test Docker Build Locally:**
   ```bash
   docker build -t gymnastics-go-server:test .
   docker run -p 5004:5004 -e OPENAI_API_KEY="your-key" gymnastics-go-server:test
   ```

2. **Choose Cloud Provider:**
   - **Google Cloud Run**: Best for serverless, pay-per-use
   - **Railway**: Easiest for quick deployment
   - **AWS App Runner**: Best if already using AWS
   - **Azure**: Best if already using Azure

3. **Set Up CI/CD:**
   - Connect GitHub to cloud provider
   - Configure automatic deployments on push
   - Set up staging and production environments

4. **Monitor and Scale:**
   - Set up logging (Cloud Logging, CloudWatch, etc.)
   - Configure alerts for errors and high latency
   - Enable auto-scaling based on CPU/memory usage

## ⚡ Cost Comparison

| Provider | Setup Difficulty | Monthly Cost | Auto-Scaling | Free Tier |
|----------|------------------|--------------|--------------|-----------|
| **Railway** | ⭐ Easy | $5-20 | ✅ Yes | $5/month |
| **Google Cloud Run** | ⭐⭐ Medium | $10-30 | ✅ Yes | 2M requests |
| **AWS App Runner** | ⭐⭐ Medium | $15-40 | ✅ Yes | None |
| **Azure Container** | ⭐⭐⭐ Hard | $30-60 | ⚠️ Manual | None |

**Recommendation: Start with Railway or Google Cloud Run**

## 🎯 Current Status

✅ **Completed:**
- Dockerfile created (multi-stage build)
- .dockerignore configured
- docker-compose.yml for local testing
- Deployment guide with cloud options

⚠️ **Pending:**
- Test Docker build
- Push to container registry
- Deploy to cloud provider
- Set up CI/CD pipeline

## 📞 Support

If you encounter issues:
1. Check Docker logs: `docker logs gymnastics-server`
2. Verify environment variables are set
3. Ensure OpenAI API key has credits
4. Check cloud provider quotas and limits























