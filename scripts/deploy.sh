#!/bin/bash
# Deployment script for Video Transcoding System

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Configuration
PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MANAGER_BINARY="video-transcoding-manager"
WORKER_BINARY="video-transcoding-worker"
CONFIG_DIR="/etc/video-transcoding"
LOG_DIR="/var/log/video-transcoding"
OUTPUT_DIR="/output/hls"

echo -e "${GREEN}Video Transcoding System Deployment${NC}"
echo "================================"

# Create directories
echo -e "${YELLOW}Creating directories...${NC}"
sudo mkdir -p "$CONFIG_DIR"
sudo mkdir -p "$LOG_DIR"
sudo mkdir -p "$OUTPUT_DIR"
sudo chown -R $USER:$USER "$OUTPUT_DIR"

# Build manager
echo -e "${YELLOW}Building manager...${NC}"
cd "$PROJECT_DIR"
go build -o "$MANAGER_BINARY" ./cmd/manager

# Build worker
echo -e "${YELLOW}Building worker...${NC}"
go build -o "$WORKER_BINARY" ./cmd/worker

# Install binaries
echo -e "${YELLOW}Installing binaries...${NC}"
sudo cp "$MANAGER_BINARY" "/usr/local/bin/"
sudo cp "$WORKER_BINARY" "/usr/local/bin/"
sudo chmod +x "/usr/local/bin/$MANAGER_BINARY"
sudo chmod +x "/usr/local/bin/$WORKER_BINARY"

# Copy config files
echo -e "${YELLOW}Installing configuration files...${NC}"
sudo cp "$PROJECT_DIR/configs/manager.example.yaml" "$CONFIG_DIR/manager.yaml"
sudo cp "$PROJECT_DIR/configs/worker.example.yaml" "$CONFIG_DIR/worker.yaml"

# Create systemd service for manager
echo -e "${YELLOW}Creating systemd service for manager...${NC}"
sudo tee /etc/systemd/system/video-transcoding-manager.service > /dev/null <<EOF
[Unit]
Description=Video Transcoding System Manager
After=network.target rabbitmq-server.service postgresql.service

[Service]
Type=simple
User=$USER
ExecStart=/usr/local/bin/$MANAGER_BINARY
Restart=always
RestartSec=10
Environment="CONFIG_FILE=$CONFIG_DIR/manager.yaml"

[Install]
WantedBy=multi-user.target
EOF

# Create systemd service for worker
echo -e "${YELLOW}Creating systemd service for worker...${NC}"
sudo tee /etc/systemd/system/video-transcoding-worker.service > /dev/null <<EOF
[Unit]
Description=Video Transcoding System Worker
After=network.target rabbitmq-server.service

[Service]
Type=simple
User=$USER
ExecStart=/usr/local/bin/$WORKER_BINARY
Restart=always
RestartSec=10
Environment="CONFIG_FILE=$CONFIG_DIR/worker.yaml"

[Install]
WantedBy=multi-user.target
EOF

# Reload systemd
echo -e "${YELLOW}Reloading systemd...${NC}"
sudo systemctl daemon-reload

echo -e "${GREEN}Deployment completed successfully!${NC}"
echo ""
echo "Next steps:"
echo "1. Edit configuration files: sudo nano $CONFIG_DIR/manager.yaml"
echo "2. Initialize database: psql -U postgres -d video_transcoding -f $PROJECT_DIR/scripts/init.sql"
echo "3. Start manager: sudo systemctl start video-transcoding-manager"
echo "4. Start worker: sudo systemctl start video-transcoding-worker"
echo "5. Check logs: sudo journalctl -u video-transcoding-manager -f"
