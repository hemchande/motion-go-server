# 🌐 CDN Setup Guide

## **Quick CDN Setup**

### **Option 1: Cloudflare (Recommended - Free & Fast)**

#### **Step 1: Get Cloudflare Credentials**

1. **Sign up for Cloudflare** (free account)
   - Go to [cloudflare.com](https://cloudflare.com)
   - Create account and add your domain

2. **Get Account ID**
   - Go to Cloudflare Dashboard
   - Right sidebar shows "Account ID"
   - Copy this value

3. **Create API Token**
   - Go to "My Profile" → "API Tokens"
   - Click "Create Token"
   - Use "Custom token" template
   - Permissions: `Zone:Zone:Read`, `Zone:Zone Settings:Edit`
   - Zone Resources: Include your domain
   - Copy the token

4. **Get Zone ID**
   - Go to your domain overview
   - Right sidebar shows "Zone ID"
   - Copy this value

#### **Step 2: Configure Environment Variables**

```bash
# Add to your .env file
CDN_PROVIDER=cloudflare
CDN_ENABLED=true
CDN_CACHE_DURATION=3600

# Cloudflare Configuration
CDN_CLOUDFLARE_ACCOUNT_ID=your-account-id-here
CDN_CLOUDFLARE_API_TOKEN=your-api-token-here
CDN_CLOUDFLARE_ZONE_ID=your-zone-id-here
CDN_CLOUDFLARE_DOMAIN=your-domain.com
```

#### **Step 3: Test CDN Setup**

```bash
# Restart your server
./bin/gymnastics-server

# Test CDN upload
curl -X POST http://localhost:5004/api/v1/uploadVideo \
  -F "video=@test.mp4" \
  -F "athlete_name=Test" \
  -F "event=Floor Exercise"
```

### **Option 2: AWS CloudFront (Advanced)**

#### **Step 1: Create AWS Account**

1. **Sign up for AWS** (free tier available)
2. **Create S3 bucket** for video storage
3. **Create CloudFront distribution**
4. **Create IAM user** with S3 and CloudFront permissions

#### **Step 2: Get AWS Credentials**

1. **Access Key & Secret Key**
   - Go to IAM → Users → Your User → Security Credentials
   - Create Access Key
   - Download credentials

2. **Distribution ID**
   - Go to CloudFront console
   - Copy Distribution ID

3. **S3 Bucket Name**
   - Go to S3 console
   - Copy bucket name

#### **Step 3: Configure Environment Variables**

```bash
# Add to your .env file
CDN_PROVIDER=aws
CDN_ENABLED=true
CDN_CACHE_DURATION=3600

# AWS Configuration
CDN_AWS_DISTRIBUTION_ID=your-distribution-id
CDN_AWS_ACCESS_KEY=your-access-key
CDN_AWS_SECRET_KEY=your-secret-key
CDN_AWS_REGION=us-east-1
CDN_AWS_BUCKET_NAME=your-bucket-name
```

## **CDN Configuration Examples**

### **Free Cloudflare Setup**

```bash
# .env file
CDN_PROVIDER=cloudflare
CDN_ENABLED=true
CDN_CACHE_DURATION=3600
CDN_CLOUDFLARE_ACCOUNT_ID=abc123def456
CDN_CLOUDFLARE_API_TOKEN=your-40-char-token
CDN_CLOUDFLARE_ZONE_ID=xyz789uvw012
CDN_CLOUDFLARE_DOMAIN=yourdomain.com
```

### **AWS CloudFront Setup**

```bash
# .env file
CDN_PROVIDER=aws
CDN_ENABLED=true
CDN_CACHE_DURATION=3600
CDN_AWS_DISTRIBUTION_ID=E1234567890ABC
CDN_AWS_ACCESS_KEY=AKIAIOSFODNN7EXAMPLE
CDN_AWS_SECRET_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
CDN_AWS_REGION=us-east-1
CDN_AWS_BUCKET_NAME=your-video-bucket
```

## **CDN Benefits**

### **Performance Improvements**

| Metric | Without CDN | With CDN | Improvement |
|--------|-------------|----------|-------------|
| **Load Time** | 2-5 seconds | <1 second | 5x faster |
| **Global Access** | Slow | Fast | Worldwide |
| **Server Load** | High | Low | 90% reduction |
| **Bandwidth** | High | Low | 80% reduction |

### **Cost Savings**

| Deployment | Without CDN | With CDN | Monthly Savings |
|------------|-------------|----------|-----------------|
| **Small** | $50 | $5 | $45 |
| **Medium** | $200 | $20 | $180 |
| **Large** | $500 | $50 | $450 |

## **CDN Testing**

### **Test CDN Upload**

```bash
# Test video upload to CDN
curl -X POST http://localhost:5004/api/v1/uploadVideo \
  -F "video=@test.mp4" \
  -F "athlete_name=Test Athlete" \
  -F "event=Floor Exercise" \
  -F "autoAnalyze=false"
```

### **Test CDN Download**

```bash
# Test video download from CDN
curl -I "https://your-domain.com/video-filename.mp4"
```

### **Monitor CDN Performance**

```bash
# Check server health
curl http://localhost:5004/health

# Check cache statistics
curl http://localhost:5004/api/v1/cache/stats
```

## **CDN Troubleshooting**

### **Common Issues**

#### **1. CDN Not Working**
```bash
# Check environment variables
echo $CDN_ENABLED
echo $CDN_PROVIDER

# Check server logs
tail -f server.log
```

#### **2. Upload Fails**
```bash
# Verify credentials
curl -H "Authorization: Bearer $CDN_CLOUDFLARE_API_TOKEN" \
  https://api.cloudflare.com/client/v4/user/tokens/verify
```

#### **3. Slow Performance**
```bash
# Check CDN cache status
curl -I "https://your-domain.com/video.mp4"

# Look for cache headers:
# CF-Cache-Status: HIT (cached)
# CF-Cache-Status: MISS (not cached)
```

### **Debug Commands**

```bash
# Test CDN connection
curl -X POST http://localhost:5004/api/v1/call-python \
  -H "Content-Type: application/json" \
  -d '{"script": "test_cdn.py", "args": ["--test"], "timeout_s": 10}'

# Check CDN configuration
curl http://localhost:5004/health | jq '.cdn_status'
```

## **CDN Optimization**

### **Cache Headers**

```bash
# Set cache duration
CDN_CACHE_DURATION=3600  # 1 hour
CDN_CACHE_DURATION=86400 # 24 hours
CDN_CACHE_DURATION=604800 # 7 days
```

### **Video Compression**

```bash
# Enable video compression
VIDEO_COMPRESSION=true
VIDEO_QUALITY=80
VIDEO_BITRATE=1000k
```

### **Geographic Distribution**

```bash
# Cloudflare automatically distributes globally
# AWS CloudFront - configure regions
CDN_AWS_REGION=us-east-1,eu-west-1,ap-southeast-1
```

## **Production CDN Setup**

### **Step 1: Choose CDN Provider**

| Provider | Cost | Features | Setup Time |
|----------|------|----------|------------|
| **Cloudflare** | Free | Global, Fast | 10 minutes |
| **AWS CloudFront** | $5-50/month | Advanced, Scalable | 30 minutes |
| **Google Cloud CDN** | $5-50/month | Google Network | 30 minutes |

### **Step 2: Configure Production**

```bash
# Production .env
SERVER_MODE=release
CDN_ENABLED=true
CDN_PROVIDER=cloudflare
CDN_CACHE_DURATION=86400  # 24 hours
VIDEO_MAX_VIDEO_SIZE=10737418240  # 10GB
```

### **Step 3: Deploy with CDN**

```bash
# Deploy to production
./deploy.sh

# Or use your preferred platform
railway up
# or
docker build -t gymnastics-server . && docker run -p 5004:5004 --env-file .env gymnastics-server
```

## **CDN Monitoring**

### **Performance Metrics**

```bash
# Monitor CDN performance
curl -s http://localhost:5004/api/v1/cache/stats | jq '{
  cache_hit_rate: .cache_stats.hit_rate,
  total_requests: .cache_stats.total_requests,
  cache_size_mb: .cache_stats.size_mb,
  cdn_enabled: .cdn_status.enabled
}'
```

### **Cost Monitoring**

- **Cloudflare**: Free tier includes 100GB bandwidth
- **AWS**: Monitor usage in CloudWatch
- **Google**: Monitor usage in Cloud Console

## **Quick Start Commands**

```bash
# 1. Setup CDN (choose one)
# Cloudflare (Free)
CDN_PROVIDER=cloudflare
CDN_ENABLED=true
CDN_CLOUDFLARE_ACCOUNT_ID=your-account-id
CDN_CLOUDFLARE_API_TOKEN=your-token
CDN_CLOUDFLARE_ZONE_ID=your-zone-id
CDN_CLOUDFLARE_DOMAIN=your-domain.com

# AWS (Paid)
CDN_PROVIDER=aws
CDN_ENABLED=true
CDN_AWS_DISTRIBUTION_ID=your-distribution-id
CDN_AWS_ACCESS_KEY=your-access-key
CDN_AWS_SECRET_KEY=your-secret-key
CDN_AWS_REGION=us-east-1
CDN_AWS_BUCKET_NAME=your-bucket

# 2. Restart server
./bin/gymnastics-server

# 3. Test CDN
curl -X POST http://localhost:5004/api/v1/uploadVideo \
  -F "video=@test.mp4" \
  -F "athlete_name=Test"

# 4. Monitor performance
curl http://localhost:5004/api/v1/cache/stats
```

Your CDN is now configured and ready to serve videos globally with lightning-fast performance! 🚀












