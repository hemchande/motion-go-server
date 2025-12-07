#!/bin/bash

# Fly.io Deployment Script for Go Gymnastics Server
# Deploys the Go classification pipeline to Fly.io

set -e

echo "🚀 Deploying Go Gymnastics Server to Fly.io..."

# Check if flyctl is installed
if ! command -v flyctl &> /dev/null; then
    echo "❌ flyctl not found. Please install it first:"
    echo "   curl -L https://fly.io/install.sh | sh"
    exit 1
fi

# Check if user is logged in
if ! flyctl auth whoami &> /dev/null; then
    echo "❌ Not logged in to Fly.io. Please run:"
    echo "   flyctl auth login"
    exit 1
fi

# Create app if it doesn't exist
echo "📱 Creating Go server app..."
flyctl apps create gymnastics-go-server --generate-name || {
    echo "⚠️  App might already exist, continuing..."
}

# Set secrets for Go server
echo "🔐 Setting Go server secrets..."
flyctl secrets set \
    MONGODB_URI="mongodb+srv://username:password@cluster.mongodb.net/" \
    DATABASE_NAME="gymnastics_analytics" \
    ANALYTICS_SERVICE_URL="https://extraordinary-gentleness-production.up.railway.app" \
    PYTHON_SERVICE_URL="http://localhost:5001" || {
    echo "⚠️  Some secrets might already be set, continuing..."
}

# Deploy the Go server
echo "🚀 Deploying Go server..."
flyctl deploy --config fly.toml.go --remote-only

# Check deployment status
echo "📊 Checking Go server deployment status..."
flyctl status

# Get app URL
echo "🌐 Your Go server is available at:"
flyctl info --json | jq -r '.Hostname' | sed 's/^/https:\/\//'

echo "✅ Go server deployment complete!"
echo ""
echo "📋 Go Server Endpoints:"
echo "• Health: https://your-app.fly.dev/health"
echo "• Classification: https://your-app.fly.dev/api/classify/submit"
echo "• Metrics: https://your-app.fly.dev/api/classify/metrics"
echo "• Jobs: https://your-app.fly.dev/api/classify/jobs"
echo ""
echo "📋 Next steps:"
echo "1. Update your MongoDB URI in the secrets"
echo "2. Configure analytics service URL"
echo "3. Test the health endpoint"
echo "4. Monitor logs: flyctl logs"





