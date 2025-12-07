#!/bin/bash

# Quick Deployment Setup Script
# This script helps you set up cache configuration for deployment

echo "🚀 Gymnastics Server Deployment Setup"
echo "====================================="

# Check if we're in the right directory
if [ ! -f "cmd/server/main.go" ]; then
    echo "❌ Please run this script from the gymnastics-go-server directory"
    exit 1
fi

echo "📋 Setting up deployment configuration..."

# Create .env file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from production template..."
    cp production.env .env
    echo "✅ .env file created"
    echo "⚠️  Please edit .env file with your actual values:"
    echo "   - MONGODB_URI"
    echo "   - CDN credentials (if using CDN)"
else
    echo "✅ .env file already exists"
fi

# Create cache directory
echo "📁 Creating cache directory..."
mkdir -p ../output_videos/cache
echo "✅ Cache directory created: ../output_videos/cache"

# Build the server
echo "🔨 Building server..."
go build -o bin/gymnastics-server cmd/server/main.go

if [ $? -eq 0 ]; then
    echo "✅ Server built successfully"
else
    echo "❌ Build failed"
    exit 1
fi

echo ""
echo "🎯 Deployment Options:"
echo "====================="
echo ""
echo "1. 🏠 Local Development:"
echo "   ./bin/gymnastics-server"
echo ""
echo "2. 🐳 Docker:"
echo "   docker build -t gymnastics-server ."
echo "   docker run -p 5004:5004 --env-file .env gymnastics-server"
echo ""
echo "3. 🚂 Railway:"
echo "   railway login"
echo "   railway up"
echo ""
echo "4. 🎨 Render:"
echo "   Push to GitHub and connect to Render"
echo "   Use environment variables from .env file"
echo ""
echo "5. 🔧 Custom:"
echo "   Use the deploy.sh script: ./deploy.sh"
echo ""

# Show current configuration
echo "📊 Current Configuration:"
echo "========================="
if [ -f .env ]; then
    echo "Server Port: $(grep SERVER_PORT .env | cut -d'=' -f2)"
    echo "Server Mode: $(grep SERVER_MODE .env | cut -d'=' -f2)"
    echo "Video Output Dir: $(grep VIDEO_OUTPUT_DIR .env | cut -d'=' -f2)"
    echo "CDN Enabled: $(grep CDN_ENABLED .env | cut -d'=' -f2)"
    echo "CDN Provider: $(grep CDN_PROVIDER .env | cut -d'=' -f2)"
else
    echo "No .env file found"
fi

echo ""
echo "✅ Setup complete! Your server is ready for deployment."
echo "📖 See DEPLOYMENT_CACHE_CONFIGURATION.md for detailed instructions."












