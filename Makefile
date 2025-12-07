# Gymnastics Go Server Makefile

.PHONY: help build run test clean deps install-python-deps

# Default target
help:
	@echo "Available targets:"
	@echo "  build          - Build the Go server"
	@echo "  run            - Run the server"
	@echo "  test           - Run tests"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download Go dependencies"
	@echo "  install-python-deps - Install Python dependencies"
	@echo "  setup          - Complete setup (deps + build)"

# Download dependencies
deps:
	@echo "📦 Downloading Go dependencies..."
	go mod download
	go mod tidy

# Install Python dependencies
install-python-deps:
	@echo "🐍 Installing Python dependencies..."
	python3 -m pip install --upgrade pip
	python3 -m pip install opencv-python mediapipe numpy requests Pillow

# Build the server
build: deps
	@echo "🔨 Building Go server..."
	go build -o bin/gymnastics-server cmd/server/main.go
	@echo "✅ Build complete: bin/gymnastics-server"

# Run the server
run: build
	@echo "🚀 Starting Go server..."
	./bin/gymnastics-server

# Run tests
test:
	@echo "🧪 Running tests..."
	go test ./...

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Complete setup
setup: deps install-python-deps build
	@echo "✅ Setup complete!"

# Development mode (with hot reload)
dev:
	@echo "🔥 Starting development server with hot reload..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "⚠️  Air not installed. Install with: go install github.com/cosmtrek/air@latest"; \
		echo "🔄 Falling back to regular run..."; \
		make run; \
	fi

# Docker build
docker-build:
	@echo "🐳 Building Docker image..."
	docker build -t gymnastics-go-server .

# Docker run
docker-run:
	@echo "🐳 Running Docker container..."
	docker run -p 5004:5004 gymnastics-go-server

# Install development tools
install-tools:
	@echo "🛠️  Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Lint code
lint:
	@echo "🔍 Linting code..."
	golangci-lint run

# Format code
fmt:
	@echo "🎨 Formatting code..."
	go fmt ./...
	go mod tidy












