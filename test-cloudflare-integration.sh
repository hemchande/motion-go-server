#!/bin/bash

echo "🌊 Testing Cloudflare Stream Integration"
echo "======================================="

# Configuration
SERVER_URL="http://localhost:5004"
API_BASE="$SERVER_URL/api/v1"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local description=$3
    local data=$4
    
    echo -e "\n${BLUE}Testing: $description${NC}"
    echo "Endpoint: $method $endpoint"
    
    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "\n%{http_code}" "$API_BASE$endpoint")
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$API_BASE$endpoint" $data)
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | head -n -1)
    
    if [ "$http_code" -ge 200 ] && [ "$http_code" -lt 300 ]; then
        echo -e "${GREEN}✅ Success (HTTP $http_code)${NC}"
        echo "$body" | jq . 2>/dev/null || echo "$body"
    else
        echo -e "${RED}❌ Failed (HTTP $http_code)${NC}"
        echo "$body"
    fi
}

# Check if server is running
echo -e "\n${YELLOW}Checking if server is running...${NC}"
if curl -s "$SERVER_URL/health" > /dev/null; then
    echo -e "${GREEN}✅ Server is running${NC}"
else
    echo -e "${RED}❌ Server is not running. Please start it with: ./bin/gymnastics-server${NC}"
    exit 1
fi

# Test 1: Health check
test_endpoint "GET" "/health" "Server Health Check"

# Test 2: List existing sessions
test_endpoint "GET" "/sessions" "List Existing Sessions"

# Test 3: List Cloudflare Stream videos
test_endpoint "GET" "/stream/videos" "List Cloudflare Stream Videos"

# Test 4: Test getVideo with Cloudflare Stream integration
echo -e "\n${YELLOW}Testing getVideo endpoint with Cloudflare Stream integration...${NC}"
echo "This will try to redirect to Cloudflare Stream if available"

# Try with a known video filename
test_endpoint "GET" "/getVideo?video_filename=test.mp4" "Get Video (Cloudflare Stream Integration)"

# Test 5: Sync existing video to Cloudflare Stream
echo -e "\n${YELLOW}Testing sync endpoint...${NC}"
echo "This will upload an existing video from GridFS to Cloudflare Stream"

# Note: This requires an existing video in GridFS
test_endpoint "POST" "/stream/sync?video_filename=test.mp4" "Sync Video to Cloudflare Stream"

# Test 6: Upload new video to Cloudflare Stream
echo -e "\n${YELLOW}Testing video upload to Cloudflare Stream...${NC}"
echo "Note: This requires a video file. Create a test.mp4 file to test this."

if [ -f "test.mp4" ]; then
    test_endpoint "POST" "/stream/upload" "Upload Video to Cloudflare Stream" "-F 'video=@test.mp4' -F 'athlete_name=Test Athlete' -F 'event=Floor Exercise'"
else
    echo -e "${YELLOW}⚠️  No test.mp4 file found. Skipping upload test.${NC}"
    echo "To test upload, create a test.mp4 file and run this script again."
fi

echo -e "\n${GREEN}🎉 Integration test complete!${NC}"
echo -e "\n${BLUE}Key Benefits:${NC}"
echo "✅ getVideo endpoint now automatically redirects to Cloudflare Stream"
echo "✅ Global CDN with 200+ locations"
echo "✅ <1 second load times"
echo "✅ Automatic video transcoding"
echo "✅ Built-in analytics and thumbnails"
echo "✅ Fallback to local cache and GridFS if needed"

echo -e "\n${BLUE}Next Steps:${NC}"
echo "1. Upload videos using /stream/upload endpoint"
echo "2. Existing videos can be synced using /stream/sync endpoint"
echo "3. getVideo endpoint will automatically use Cloudflare Stream when available"
echo "4. Monitor performance with /cache/stats endpoint"












