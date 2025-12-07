# Fly.io Deployment Guide

## ✅ Issue Fixed

**Original Error:**
```
Error: failed to solve: process "/bin/sh -c pip3 install --no-cache-dir opencv-python-headless mediapipe numpy Pillow requests yt-dlp" did not complete successfully: exit code: 1
```

**Cause:** Alpine Linux now enforces PEP 668, requiring `--break-system-packages` flag for system-wide pip installs.

**Solution:** Updated Dockerfile line 31 to include the flag:
```dockerfile
RUN pip3 install --break-system-packages --no-cache-dir opencv-python-headless mediapipe numpy Pillow requests yt-dlp
```

## 🚀 Deploy to Fly.io

### Step 1: Install Fly CLI (if not installed)
```bash
# macOS
brew install flyctl

# Or use install script
curl -L https://fly.io/install.sh | sh
```

### Step 2: Login to Fly.io
```bash
flyctl auth login
```

### Step 3: Initialize Fly App
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server

# Launch app (fly.toml already created)
flyctl launch --no-deploy
```

This will:
- Create app on Fly.io
- Use existing `fly.toml` configuration
- NOT deploy yet (so we can set secrets first)

### Step 4: Set Environment Variables
```bash
# Set OpenAI API Key
flyctl secrets set OPENAI_API_KEY="your-openai-api-key-here"

# Optional: Set MongoDB URI (if you want to use it)
flyctl secrets set MONGODB_URI="your-mongodb-uri"

# Optional: Set other env vars
flyctl secrets set GIN_MODE="release"
```

### Step 5: Deploy
```bash
flyctl deploy
```

This will:
1. Build the Docker image (with fixed pip install)
2. Push to Fly.io registry
3. Deploy to your app
4. Start the server

### Step 6: Check Deployment
```bash
# Check status
flyctl status

# View logs
flyctl logs

# Open in browser
flyctl open

# Test health endpoint
curl https://your-app-name.fly.dev/health
```

## 🧪 Test the Deployed Server

### Health Check
```bash
curl https://your-app-name.fly.dev/health
```

### Classification Test
```bash
curl -X POST https://your-app-name.fly.dev/api/v1/classify/youtube \
  -H 'Content-Type: application/json' \
  -d '{
    "youtube_url": "https://www.youtube.com/watch?v=es5AEDV5i0E",
    "start_time": 7,
    "end_time": 9,
    "fps": 10
  }'
```

## 📊 Configuration Details

### fly.toml Configuration
```toml
app = "gymnastics-server"
primary_region = "iad"  # Washington DC

[http_service]
  internal_port = 8080
  force_https = true
  auto_stop_machines = true
  auto_start_machines = true
  min_machines_running = 0

[[vm]]
  cpu_kind = "shared"
  cpus = 2
  memory_mb = 2048
```

### Resource Specs
- **CPU**: 2 shared vCPUs
- **Memory**: 2GB RAM
- **Region**: iad (Washington DC) - change in fly.toml if needed
- **Auto-scaling**: Enabled (scales to 0 when idle)

## 💰 Pricing

**Fly.io Free Tier:**
- 3 shared-cpu-1x VMs (256MB RAM each)
- 160GB bandwidth/month

**For this app (2 vCPU, 2GB RAM):**
- ~$12-15/month
- Auto-scales to 0 when idle (saves costs)
- Only pay when running

## 🔧 Common Commands

### View Logs
```bash
# Real-time logs
flyctl logs -a gymnastics-server

# Recent logs
flyctl logs -a gymnastics-server --recent 100
```

### Restart App
```bash
flyctl apps restart gymnastics-server
```

### Scale Resources
```bash
# Scale memory
flyctl scale memory 4096 -a gymnastics-server

# Scale CPU
flyctl scale vm shared-cpu-4x -a gymnastics-server
```

### SSH into Machine
```bash
flyctl ssh console -a gymnastics-server
```

### Update Environment Variables
```bash
# Add/update secret
flyctl secrets set KEY=VALUE -a gymnastics-server

# List secrets
flyctl secrets list -a gymnastics-server

# Remove secret
flyctl secrets unset KEY -a gymnastics-server
```

## 🐛 Troubleshooting

### Issue: Build fails with pip error
**Solution:** Already fixed! Make sure you have the latest Dockerfile with `--break-system-packages` flag.

### Issue: App crashes on startup
```bash
# Check logs
flyctl logs -a gymnastics-server

# Common causes:
# - Missing OPENAI_API_KEY
# - Port mismatch (ensure PORT=8080 in fly.toml)
# - Out of memory (increase memory_mb in fly.toml)
```

### Issue: Health check fails
```bash
# Check if server is listening on correct port
flyctl ssh console -a gymnastics-server
wget http://localhost:8080/health

# Verify PORT env var
flyctl config show -a gymnastics-server
```

### Issue: OpenAI API quota exceeded
```bash
# Update API key
flyctl secrets set OPENAI_API_KEY="your-new-api-key-here" -a gymnastics-server

# Restart
flyctl apps restart gymnastics-server
```

### Issue: Slow classification
```bash
# Increase resources
flyctl scale memory 4096 -a gymnastics-server
flyctl scale vm shared-cpu-4x -a gymnastics-server
```

## 🔄 Update/Redeploy

### After Code Changes
```bash
cd /Users/eishahemchand/meshTest/gymnastics-go-server

# Build and rebuild locally
go build -o bin/server ./cmd/server

# Deploy
flyctl deploy
```

### Force Rebuild
```bash
flyctl deploy --build-only
flyctl deploy --no-cache
```

## 📝 Integration with Your Scripts

Update your Python scripts to use the Fly.io URL:

```python
# In test_local_videos.py or other scripts
CLASSIFICATION_SERVER = "https://your-app-name.fly.dev"

# Instead of:
# CLASSIFICATION_SERVER = "http://127.0.0.1:5004"
```

## 🌍 Multiple Regions (Optional)

Deploy to multiple regions for lower latency:

```bash
# Add region
flyctl regions add lax sea syd -a gymnastics-server

# List regions
flyctl regions list -a gymnastics-server

# Remove region
flyctl regions remove syd -a gymnastics-server
```

## 📊 Monitoring

### View Metrics
```bash
flyctl dashboard -a gymnastics-server
```

Or visit: https://fly.io/apps/gymnastics-server

### Set up Alerts
In Fly.io dashboard:
1. Go to Monitoring
2. Set up alerts for:
   - High CPU usage
   - Memory exhaustion
   - Request errors
   - Health check failures

## ✅ Deployment Checklist

- [x] Fixed Dockerfile pip install issue
- [x] Created fly.toml configuration
- [x] Updated PORT to 8080 for Fly.io
- [ ] Install Fly CLI
- [ ] Login to Fly.io
- [ ] Run `flyctl launch --no-deploy`
- [ ] Set OPENAI_API_KEY secret
- [ ] Run `flyctl deploy`
- [ ] Test health endpoint
- [ ] Test classification endpoint
- [ ] Update Python scripts with new URL
- [ ] Monitor logs for errors

## 🎯 Next Steps

1. **Deploy now:**
   ```bash
   flyctl launch --no-deploy
   flyctl secrets set OPENAI_API_KEY="your-openai-api-key-here"
   flyctl deploy
   ```

2. **Test deployment:**
   ```bash
   curl https://your-app-name.fly.dev/health
   ```

3. **Update scripts:**
   Replace `http://127.0.0.1:5004` with `https://your-app-name.fly.dev`

4. **Monitor:**
   ```bash
   flyctl logs -a gymnastics-server
   ```

## 🔗 Resources

- **Fly.io Docs**: https://fly.io/docs/
- **Fly.io Pricing**: https://fly.io/docs/about/pricing/
- **Dockerfile Reference**: `/Users/eishahemchand/meshTest/gymnastics-go-server/Dockerfile`
- **fly.toml Reference**: `/Users/eishahemchand/meshTest/gymnastics-go-server/fly.toml`























