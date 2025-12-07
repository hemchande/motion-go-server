#!/bin/bash

# Start the gymnastics server with classification enabled
# This script loads environment variables and starts the server

echo "🚀 Starting Gymnastics Server with Tree of Thought Classification..."

# Load production environment
if [ -f "production.env" ]; then
    echo "📋 Loading production.env..."
    export $(cat production.env | grep -v '^#' | xargs)
fi

# Check if OpenAI API key is set
if [ -z "$OPENAI_API_KEY" ]; then
    echo "⚠️  WARNING: OPENAI_API_KEY not set!"
    echo "   Classification will not work without an API key."
    echo ""
    echo "   To set it, either:"
    echo "   1. Add OPENAI_API_KEY=your-key to production.env"
    echo "   2. Export it: export OPENAI_API_KEY=your-key"
    echo ""
    read -p "Press Enter to continue anyway, or Ctrl+C to cancel..."
else
    echo "✅ OpenAI API key found (length: ${#OPENAI_API_KEY} chars)"
fi

# Start the server
echo "🌐 Starting server on port 5004..."
echo ""

go run cmd/server/main.go


