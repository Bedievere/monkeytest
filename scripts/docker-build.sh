#!/bin/bash
# Docker deployment script for Video Transcoding System

set -e

echo "Building Docker images..."

# Build manager image
docker build -t video-transcoding-manager:latest -f docker/Dockerfile.manager .

# Build worker image
docker build -t video-transcoding-worker:latest -f docker/Dockerfile.worker .

# Build frontend image
docker build -t video-transcoding-web:latest -f docker/Dockerfile.web .

echo "Docker images built successfully!"
echo ""
echo "To run the system:"
echo "docker-compose up -d"
