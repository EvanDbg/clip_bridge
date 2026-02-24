#!/bin/bash

# ClipBridge Android Docker Build Script
# This script builds the Android APK using Docker

set -e

echo "🐳 Building ClipBridge Android APK with Docker..."
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}Step 1: Building Docker image...${NC}"
docker build -t clipbridge-android-builder .

echo ""
echo -e "${BLUE}Step 2: Running build in container...${NC}"
docker run --rm \
  -v "$(pwd)":/app \
  -v gradle-cache:/root/.gradle \
  clipbridge-android-builder

echo ""
echo -e "${GREEN}✅ Build complete!${NC}"
echo ""
echo -e "${YELLOW}APK location:${NC}"
echo "  Debug APK: app/build/outputs/apk/debug/app-debug.apk"
echo ""
echo -e "${YELLOW}To install on device:${NC}"
echo "  adb install app/build/outputs/apk/debug/app-debug.apk"
