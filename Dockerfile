# Multi-stage build for Gymnastics Go Server
# Stage 1: Build the Go application
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server ./cmd/server

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Install runtime dependencies and Python packages
# OpenCV is needed for overlay generation script (cv2)
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    python3 \
    py3-pip \
    ffmpeg \
    wget \
    build-base \
    python3-dev \
    && pip3 install --break-system-packages --no-cache-dir \
    numpy \
    Pillow \
    requests \
    yt-dlp \
    opencv-python-headless

# Note: opencv-python-headless and mediapipe may be installed at runtime by PythonService if needed

# Create app directories
RUN mkdir -p /app/video_cache /app/analytics /tmp

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server .

# Copy Python scripts needed by the server
COPY generate_comprehensive_overlay_api.py .
COPY run_agent_standalone.py .

# Ensure scripts are executable
RUN chmod +x generate_comprehensive_overlay_api.py run_agent_standalone.py

# Expose port (Fly.io uses 8080 by default, but can be changed)
EXPOSE 8080

# Set environment variables
ENV PORT=8080
ENV GIN_MODE=release
ENV SERVER_HOST=0.0.0.0
ENV VIDEO_PROCESSING_DIR=/app/video_cache
ENV VIDEO_OUTPUT_DIR=/app/video_cache
ENV VIDEO_ANALYTICS_DIR=/app/analytics
ENV VIDEO_TEMP_DIR=/tmp

# Health check (uses PORT env var, defaults to 8080)
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT:-8080}/health || exit 1

# Run the application
CMD ["./server"]

