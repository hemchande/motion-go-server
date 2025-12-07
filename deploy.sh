#!/bin/bash

# Gymnastics Server Deployment Script
# This script helps deploy the server with proper cache configuration

set -e

echo "🚀 Gymnastics Server Deployment Script"
echo "======================================"

# Check if .env file exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found. Creating from env.example..."
    cp env.example .env
    echo "📝 Please edit .env file with your configuration before deploying"
    exit 1
fi

# Load environment variables
source .env

echo "📋 Current Configuration:"
echo "  Server Port: ${SERVER_PORT:-5004}"
echo "  Server Mode: ${SERVER_MODE:-debug}"
echo "  Video Output Dir: ${VIDEO_OUTPUT_DIR:-../output_videos}"
echo "  CDN Enabled: ${CDN_ENABLED:-false}"
echo "  CDN Provider: ${CDN_PROVIDER:-none}"

# Create cache directory
CACHE_DIR="${VIDEO_OUTPUT_DIR:-../output_videos}/cache"
echo "📁 Creating cache directory: $CACHE_DIR"
mkdir -p "$CACHE_DIR"

# Build the server
echo "🔨 Building server..."
go build -o bin/gymnastics-server cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "✅ Server built successfully"
else
    echo "❌ Build failed"
    exit 1
fi

# Check deployment method
echo ""
echo "🎯 Choose deployment method:"
echo "1) Local development"
echo "2) Docker"
echo "3) Railway"
echo "4) Render"
echo "5) Custom"
read -p "Enter choice (1-5): " choice

case $choice in
    1)
        echo "🏠 Starting local development server..."
        ./bin/gymnastics-server
        ;;
    2)
        echo "🐳 Building Docker image..."
        docker build -t gymnastics-server .
        echo "🚀 Starting Docker container..."
        docker run -p 5004:5004 --env-file .env -v "$(pwd)/$CACHE_DIR:/app/video_cache" gymnastics-server
        ;;
    3)
        echo "🚂 Deploying to Railway..."
        if command -v railway &> /dev/null; then
            railway login
            railway up
        else
            echo "❌ Railway CLI not found. Please install it first:"
            echo "   npm install -g @railway/cli"
        fi
        ;;
    4)
        echo "🎨 Deploying to Render..."
        echo "📝 Please push your code to GitHub and connect to Render"
        echo "📋 Use these environment variables in Render dashboard:"
        echo "   SERVER_PORT=5004"
        echo "   SERVER_HOST=0.0.0.0"
        echo "   SERVER_MODE=release"
        echo "   MONGODB_URI=your-mongodb-uri"
        echo "   VIDEO_OUTPUT_DIR=/opt/render/project/src/video_cache"
        echo "   CDN_ENABLED=true"
        echo "   CDN_PROVIDER=cloudflare"
        ;;
    5)
        echo "🔧 Custom deployment"
        echo "📁 Server binary: bin/gymnastics-server"
        echo "📁 Cache directory: $CACHE_DIR"
        echo "📁 Environment file: .env"
        echo "🚀 Run: ./bin/gymnastics-server"
        ;;
    *)
        echo "❌ Invalid choice"
        exit 1
        ;;
esac












