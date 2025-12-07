#!/bin/bash

# Cloudflare Stream Setup Script
# This script sets up Cloudflare Stream integration

set -e

echo "🌊 Cloudflare Stream Setup"
echo "=========================="

# Check if .env file exists
if [ ! -f .env ]; then
    echo "📝 Creating .env file from Cloudflare Stream template..."
    cp cloudflare-stream.env .env
    echo "✅ .env file created with Cloudflare Stream configuration"
else
    echo "📝 Updating existing .env file with Cloudflare Stream settings..."
    
    # Update CDN settings
    sed -i.bak 's/CDN_PROVIDER=.*/CDN_PROVIDER=cloudflare/' .env
    sed -i.bak 's/CDN_ENABLED=.*/CDN_ENABLED=true/' .env
    sed -i.bak 's/CDN_CLOUDFLARE_ACCOUNT_ID=.*/CDN_CLOUDFLARE_ACCOUNT_ID=f2b0714a082195118f53d0b8327f6635/' .env
    sed -i.bak 's/CDN_CLOUDFLARE_API_TOKEN=.*/CDN_CLOUDFLARE_API_TOKEN=DEmkpIDn5SLgpjTOoDqYrPivnOpD9gnqbVICwzTQ/' .env
    sed -i.bak 's/CDN_CLOUDFLARE_STREAM_ENABLED=.*/CDN_CLOUDFLARE_STREAM_ENABLED=true/' .env
    
    # Clean up backup files
    rm -f .env.bak
    
    echo "✅ .env file updated with Cloudflare Stream configuration"
fi

# Create cache directory
echo "📁 Creating cache directory..."
mkdir -p ../output_videos/cache
echo "✅ Cache directory created: ../output_videos/cache"

# Build the server
echo "🔨 Building server with Cloudflare Stream support..."
go build -o bin/gymnastics-server cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "✅ Server built successfully with Cloudflare Stream integration"
else
    echo "❌ Build failed"
    exit 1
fi

echo ""
echo "🎯 Cloudflare Stream Configuration:"
echo "==================================="
echo "Account ID: f2b0714a082195118f53d0b8327f6635"
echo "API Token: DEmkpIDn5SLgpjTOoDqYrPivnOpD9gnqbVICwzTQ"
echo "Stream Enabled: true"
echo ""

echo "🚀 Next Steps:"
echo "=============="
echo "1. Start the server:"
echo "   ./bin/gymnastics-server"
echo ""
echo "2. Test video upload to Cloudflare Stream:"
echo "   curl -X POST http://localhost:5004/api/v1/stream/upload \\"
echo "     -F \"video=@test.mp4\" \\"
echo "     -F \"athlete_name=Test Athlete\" \\"
echo "     -F \"event=Floor Exercise\""
echo ""
echo "3. List videos in Cloudflare Stream:"
echo "   curl http://localhost:5004/api/v1/stream/videos"
echo ""
echo "4. Get video information:"
echo "   curl http://localhost:5004/api/v1/stream/video/{video_id}"
echo ""

echo "📊 Expected Benefits:"
echo "===================="
echo "✅ Global video streaming (200+ locations)"
echo "✅ <1 second load times"
echo "✅ 90% reduction in server bandwidth"
echo "✅ Automatic video transcoding"
echo "✅ Built-in analytics"
echo "✅ Free tier: 100,000 minutes/month"
echo ""

echo "✅ Cloudflare Stream setup complete!"
echo "📖 See CLOUDFLARE_STREAM_SETUP.md for detailed instructions."












