# Deployment Cache Configuration Guide

## 🚀 **Quick Deployment Setup**

### **1. Environment Variables for Production**

Create a `.env` file in your deployment directory:

```bash
# Server Configuration
SERVER_PORT=5004
SERVER_HOST=0.0.0.0
SERVER_MODE=release

# Database Configuration
MONGODB_URI=mongodb+srv://hemchande:<db_password>@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0
MONGODB_DATABASE=gymnastics_analytics

# Video Cache Configuration
VIDEO_OUTPUT_DIR=/app/video_cache
VIDEO_MAX_VIDEO_SIZE=10737418240
VIDEO_STREAM_TIMEOUT=120
VIDEO_LARGE_FILE_THRESHOLD=10485760
VIDEO_CHUNK_SIZE_MB=1048576

# CDN Configuration (Optional)
CDN_PROVIDER=cloudflare
CDN_ENABLED=true
CDN_CACHE_DURATION=3600

# Cloudflare CDN (if using)
CDN_CLOUDFLARE_ACCOUNT_ID=your-account-id
CDN_CLOUDFLARE_API_TOKEN=your-api-token
CDN_CLOUDFLARE_ZONE_ID=your-zone-id
CDN_CLOUDFLARE_DOMAIN=your-domain.com

# Performance Configuration
MAX_WORKERS=8
REQUEST_TIMEOUT=30
```

### **2. Docker Deployment**

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o gymnastics-server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy the binary
COPY --from=builder /app/gymnastics-server .

# Create cache directory
RUN mkdir -p /app/video_cache

# Copy environment file
COPY .env .

# Expose port
EXPOSE 5004

# Run the server
CMD ["./gymnastics-server"]
```

Create a `docker-compose.yml`:

```yaml
version: '3.8'
services:
  gymnastics-server:
    build: .
    ports:
      - "5004:5004"
    environment:
      - SERVER_PORT=5004
      - SERVER_HOST=0.0.0.0
      - SERVER_MODE=release
      - MONGODB_URI=mongodb+srv://hemchande:<db_password>@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0
      - MONGODB_DATABASE=gymnastics_analytics
      - VIDEO_OUTPUT_DIR=/app/video_cache
      - VIDEO_MAX_VIDEO_SIZE=10737418240
      - CDN_ENABLED=true
      - CDN_PROVIDER=cloudflare
    volumes:
      - video_cache:/app/video_cache
    restart: unless-stopped

volumes:
  video_cache:
    driver: local
```

### **3. Railway Deployment**

Create a `railway.json`:

```json
{
  "build": {
    "builder": "NIXPACKS"
  },
  "deploy": {
    "startCommand": "./gymnastics-server",
    "healthcheckPath": "/health",
    "healthcheckTimeout": 100,
    "restartPolicyType": "ON_FAILURE",
    "restartPolicyMaxRetries": 10
  }
}
```

Set environment variables in Railway dashboard:

```bash
SERVER_PORT=5004
SERVER_HOST=0.0.0.0
SERVER_MODE=release
MONGODB_URI=mongodb+srv://hemchande:<db_password>@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0
MONGODB_DATABASE=gymnastics_analytics
VIDEO_OUTPUT_DIR=/app/video_cache
VIDEO_MAX_VIDEO_SIZE=10737418240
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
```

### **4. Render Deployment**

Create a `render.yaml`:

```yaml
services:
  - type: web
    name: gymnastics-server
    env: go
    buildCommand: go build -o gymnastics-server cmd/server/main.go
    startCommand: ./gymnastics-server
    envVars:
      - key: SERVER_PORT
        value: 5004
      - key: SERVER_HOST
        value: 0.0.0.0
      - key: SERVER_MODE
        value: release
      - key: MONGODB_URI
        value: mongodb+srv://hemchande:<db_password>@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0
      - key: MONGODB_DATABASE
        value: gymnastics_analytics
      - key: VIDEO_OUTPUT_DIR
        value: /opt/render/project/src/video_cache
      - key: VIDEO_MAX_VIDEO_SIZE
        value: 10737418240
      - key: CDN_ENABLED
        value: true
      - key: CDN_PROVIDER
        value: cloudflare
```

## 📁 **Cache Directory Configuration**

### **Local Development**
```bash
VIDEO_OUTPUT_DIR=../output_videos
# Cache will be at: ../output_videos/cache/
```

### **Production Deployment**
```bash
VIDEO_OUTPUT_DIR=/app/video_cache
# Cache will be at: /app/video_cache/cache/
```

### **Cloud Deployment (Railway/Render)**
```bash
VIDEO_OUTPUT_DIR=/opt/render/project/src/video_cache
# Cache will be at: /opt/render/project/src/video_cache/cache/
```

## 🌐 **CDN Configuration**

### **Cloudflare Setup**

1. **Get Cloudflare Credentials**
   - Go to Cloudflare Dashboard
   - Get Account ID from right sidebar
   - Create API Token with Stream permissions
   - Get Zone ID from domain overview
   - Use your domain name

2. **Set Environment Variables**
   ```bash
   CDN_PROVIDER=cloudflare
   CDN_ENABLED=true
   CDN_CLOUDFLARE_ACCOUNT_ID=your-account-id
   CDN_CLOUDFLARE_API_TOKEN=your-api-token
   CDN_CLOUDFLARE_ZONE_ID=your-zone-id
   CDN_CLOUDFLARE_DOMAIN=your-domain.com
   ```

### **AWS CloudFront Setup**

1. **Get AWS Credentials**
   - Create IAM user with S3 and CloudFront permissions
   - Get Access Key and Secret Key
   - Create S3 bucket for videos
   - Create CloudFront distribution

2. **Set Environment Variables**
   ```bash
   CDN_PROVIDER=aws
   CDN_ENABLED=true
   CDN_AWS_DISTRIBUTION_ID=your-distribution-id
   CDN_AWS_ACCESS_KEY=your-access-key
   CDN_AWS_SECRET_KEY=your-secret-key
   CDN_AWS_REGION=us-east-1
   CDN_AWS_BUCKET_NAME=your-bucket-name
   ```

## 🔧 **Cache Size Configuration**

### **Small Deployment (1-10 users)**
```bash
VIDEO_MAX_VIDEO_SIZE=1073741824  # 1GB
VIDEO_LARGE_FILE_THRESHOLD=5242880  # 5MB
```

### **Medium Deployment (10-100 users)**
```bash
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
VIDEO_LARGE_FILE_THRESHOLD=10485760  # 10MB
```

### **Large Deployment (100+ users)**
```bash
VIDEO_MAX_VIDEO_SIZE=107374182400  # 100GB
VIDEO_LARGE_FILE_THRESHOLD=52428800  # 50MB
```

## 📊 **Performance Monitoring**

### **Health Check Endpoint**
```bash
curl https://your-domain.com/health
```

### **Cache Statistics**
```bash
curl https://your-domain.com/api/v1/cache/stats
```

### **Clear Cache (if needed)**
```bash
curl -X DELETE https://your-domain.com/api/v1/cache/clear
```

## 🚨 **Troubleshooting**

### **Cache Not Working**
1. Check cache directory permissions
2. Verify `VIDEO_OUTPUT_DIR` is set correctly
3. Check server logs for cache errors

### **CDN Not Working**
1. Verify CDN credentials
2. Check `CDN_ENABLED=true`
3. Test CDN upload manually

### **Large Videos Still Timing Out**
1. Increase `VIDEO_STREAM_TIMEOUT`
2. Enable CDN for large files
3. Check MongoDB connection limits

## 💰 **Cost Optimization**

### **Free Tier (Local Cache Only)**
```bash
CDN_ENABLED=false
VIDEO_MAX_VIDEO_SIZE=1073741824  # 1GB
```

### **Budget Tier (Cloudflare)**
```bash
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
```

### **Enterprise Tier (AWS)**
```bash
CDN_ENABLED=true
CDN_PROVIDER=aws
VIDEO_MAX_VIDEO_SIZE=107374182400  # 100GB
```

## 🎯 **Recommended Production Setup**

```bash
# Server
SERVER_PORT=5004
SERVER_HOST=0.0.0.0
SERVER_MODE=release

# Database
MONGODB_URI=mongodb+srv://hemchande:<db_password>@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0
MONGODB_DATABASE=gymnastics_analytics

# Cache
VIDEO_OUTPUT_DIR=/app/video_cache
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
VIDEO_STREAM_TIMEOUT=120
VIDEO_LARGE_FILE_THRESHOLD=10485760  # 10MB

# CDN
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
CDN_CACHE_DURATION=3600

# Performance
MAX_WORKERS=8
REQUEST_TIMEOUT=30
```

This configuration provides:
- ✅ 10GB local cache
- ✅ Cloudflare CDN for global distribution
- ✅ Optimized for 100+ concurrent users
- ✅ Automatic cache cleanup
- ✅ Health monitoring












