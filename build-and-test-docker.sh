#!/bin/bash

set -e

echo "================================================================================"
echo "🐳 GYMNASTICS GO SERVER - DOCKER BUILD & TEST SCRIPT"
echo "================================================================================"
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Configuration
IMAGE_NAME="gymnastics-go-server"
IMAGE_TAG="latest"
CONTAINER_NAME="gymnastics-server-test"
PORT=5004

# Step 1: Check Docker
echo "📋 Step 1: Checking Docker installation..."
if ! command -v docker &> /dev/null; then
    # Try to find Docker in common locations
    if [ -f "/Applications/Docker.app/Contents/Resources/bin/docker" ]; then
        export PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"
        echo "✅ Found Docker in /Applications/Docker.app"
    else
        echo -e "${RED}❌ Docker not found. Please install Docker Desktop${NC}"
        echo "   Download from: https://www.docker.com/products/docker-desktop"
        exit 1
    fi
fi

docker --version
echo ""

# Step 2: Check Docker daemon
echo "📋 Step 2: Checking Docker daemon..."
if ! docker info > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Docker daemon not running${NC}"
    echo "   Please start Docker Desktop and run this script again"
    exit 1
fi
echo "✅ Docker daemon is running"
echo ""

# Step 3: Load environment variables
echo "📋 Step 3: Loading environment variables..."
if [ -f ".env.docker" ]; then
    export $(cat .env.docker | grep -v '^#' | xargs)
    echo "✅ Loaded .env.docker"
else
    echo -e "${YELLOW}⚠️  No .env.docker found, using defaults${NC}"
fi
echo ""

# Step 4: Stop and remove existing container
echo "📋 Step 4: Cleaning up existing containers..."
docker stop $CONTAINER_NAME 2>/dev/null || true
docker rm $CONTAINER_NAME 2>/dev/null || true
echo "✅ Cleanup complete"
echo ""

# Step 5: Build Docker image
echo "📋 Step 5: Building Docker image..."
echo "   This may take 5-10 minutes on first build..."
docker build -t $IMAGE_NAME:$IMAGE_TAG . 
echo -e "${GREEN}✅ Build complete!${NC}"
echo ""

# Step 6: Show image size
echo "📋 Step 6: Image information..."
docker images | grep $IMAGE_NAME
echo ""

# Step 7: Run container
echo "📋 Step 7: Starting container..."
docker run -d \
  --name $CONTAINER_NAME \
  -p $PORT:$PORT \
  -e OPENAI_API_KEY="$OPENAI_API_KEY" \
  -e MONGODB_URI="$MONGODB_URI" \
  -e GIN_MODE="release" \
  $IMAGE_NAME:$IMAGE_TAG

echo "✅ Container started: $CONTAINER_NAME"
echo ""

# Step 8: Wait for server to be ready
echo "📋 Step 8: Waiting for server to be ready..."
for i in {1..30}; do
    if curl -s http://localhost:$PORT/health > /dev/null; then
        echo -e "${GREEN}✅ Server is ready!${NC}"
        break
    fi
    echo "   Waiting... ($i/30)"
    sleep 2
done
echo ""

# Step 9: Test health endpoint
echo "📋 Step 9: Testing health endpoint..."
echo "   GET http://localhost:$PORT/health"
HEALTH_RESPONSE=$(curl -s http://localhost:$PORT/health)
echo "$HEALTH_RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$HEALTH_RESPONSE"
echo ""

# Step 10: Test classification endpoint (if API key is set)
if [ -n "$OPENAI_API_KEY" ] && [ "$OPENAI_API_KEY" != "your-api-key" ]; then
    echo "📋 Step 10: Testing classification endpoint..."
    echo "   This will make a test classification request"
    echo "   Note: This will use OpenAI API credits"
    echo ""
    
    # Create a simple test (skip if no credits)
    echo "   Skipping actual classification test to preserve API credits"
    echo "   To test classification, run:"
    echo "   curl -X POST http://localhost:$PORT/api/v1/classify/youtube \\"
    echo "     -H 'Content-Type: application/json' \\"
    echo "     -d '{\"youtube_url\":\"https://www.youtube.com/watch?v=es5AEDV5i0E\",\"start_time\":7,\"end_time\":9}'"
else
    echo "📋 Step 10: Skipping classification test (no API key)"
fi
echo ""

# Step 11: Show container logs
echo "📋 Step 11: Container logs (last 20 lines)..."
docker logs --tail 20 $CONTAINER_NAME
echo ""

# Summary
echo "================================================================================"
echo -e "${GREEN}✅ DOCKER BUILD & TEST COMPLETE!${NC}"
echo "================================================================================"
echo ""
echo "📊 Container Status:"
docker ps | grep $CONTAINER_NAME
echo ""
echo "🌐 Server is running at: http://localhost:$PORT"
echo ""
echo "📝 Useful Commands:"
echo "   View logs:      docker logs -f $CONTAINER_NAME"
echo "   Stop container: docker stop $CONTAINER_NAME"
echo "   Start again:    docker start $CONTAINER_NAME"
echo "   Remove:         docker rm -f $CONTAINER_NAME"
echo "   Shell access:   docker exec -it $CONTAINER_NAME sh"
echo ""
echo "🧪 Test Endpoints:"
echo "   Health:         curl http://localhost:$PORT/health"
echo "   Classify:       curl -X POST http://localhost:$PORT/api/v1/classify/youtube ..."
echo ""
echo "🚀 For cloud deployment:"
echo "   1. Google Cloud Run:  gcloud run deploy --image $IMAGE_NAME:$IMAGE_TAG"
echo "   2. Railway:           Connect GitHub repo and deploy"
echo "   3. AWS App Runner:    Push to ECR and deploy"
echo ""























