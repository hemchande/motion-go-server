# 🚀 Quick Deployment Guide

## **One-Command Setup**

```bash
./setup-deployment.sh
```

This script will:
- ✅ Create `.env` file from production template
- ✅ Create cache directory
- ✅ Build the server
- ✅ Show deployment options

## **Deployment Methods**

### **1. 🏠 Local Development**
```bash
./bin/gymnastics-server
```

### **2. 🐳 Docker**
```bash
docker build -t gymnastics-server .
docker run -p 5004:5004 --env-file .env gymnastics-server
```

### **3. 🚂 Railway**
```bash
railway login
railway up
```

### **4. 🎨 Render**
1. Push code to GitHub
2. Connect to Render
3. Set environment variables from `.env` file

### **5. 🔧 Custom**
```bash
./deploy.sh
```

## **Cache Configuration**

### **Environment Variables**
```bash
# Cache Settings
VIDEO_OUTPUT_DIR=/app/video_cache
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
VIDEO_STREAM_TIMEOUT=120
VIDEO_LARGE_FILE_THRESHOLD=10485760  # 10MB

# CDN Settings (Optional)
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
CDN_CLOUDFLARE_ACCOUNT_ID=your-account-id
CDN_CLOUDFLARE_API_TOKEN=your-api-token
CDN_CLOUDFLARE_ZONE_ID=your-zone-id
CDN_CLOUDFLARE_DOMAIN=your-domain.com
```

### **Cache Sizes by Deployment**

| Deployment | Cache Size | Users | Cost |
|------------|------------|-------|------|
| **Small** | 1GB | 1-10 | Free |
| **Medium** | 10GB | 10-100 | $5-20/month |
| **Large** | 100GB | 100+ | $20-100/month |

## **Production Checklist**

- [ ] Update `.env` with your MongoDB URI
- [ ] Set `SERVER_MODE=release`
- [ ] Configure CDN (optional)
- [ ] Set appropriate cache size
- [ ] Test health endpoint: `/health`
- [ ] Monitor cache stats: `/api/v1/cache/stats`

## **Monitoring**

### **Health Check**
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

## **Troubleshooting**

### **Cache Not Working**
1. Check `VIDEO_OUTPUT_DIR` is set correctly
2. Verify cache directory permissions
3. Check server logs

### **Large Videos Timing Out**
1. Enable CDN: `CDN_ENABLED=true`
2. Increase timeout: `VIDEO_STREAM_TIMEOUT=120`
3. Check MongoDB connection limits

### **CDN Not Working**
1. Verify CDN credentials
2. Check `CDN_ENABLED=true`
3. Test CDN upload manually

## **Performance Targets**

| Video Size | Target Load Time | Solution |
|------------|------------------|----------|
| <10MB | <2 seconds | Local cache |
| 10-50MB | <5 seconds | CDN + cache |
| 50MB+ | <10 seconds | CDN + compression |

## **Cost Optimization**

### **Free Tier**
```bash
CDN_ENABLED=false
VIDEO_MAX_VIDEO_SIZE=1073741824  # 1GB
```

### **Budget Tier**
```bash
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
```

### **Enterprise Tier**
```bash
CDN_ENABLED=true
CDN_PROVIDER=aws
VIDEO_MAX_VIDEO_SIZE=107374182400  # 100GB
```

## **Quick Start Commands**

```bash
# Setup
./setup-deployment.sh

# Deploy locally
./bin/gymnastics-server

# Deploy with Docker
docker build -t gymnastics-server . && docker run -p 5004:5004 --env-file .env gymnastics-server

# Deploy to Railway
railway login && railway up

# Deploy to Render
git push origin main  # Then connect to Render dashboard
```

Your server is now ready for production with optimized caching! 🚀












