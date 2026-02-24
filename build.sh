#!/bin/bash

# ClipBridge 编译脚本

echo "🔨 Building ClipBridge..."

# 创建输出目录
mkdir -p build

# macOS - Intel
echo "📦 Building for macOS (Intel)..."
GOOS=darwin GOARCH=amd64 go build -o build/clipbridge-darwin-amd64 client/main.go

# macOS - Apple Silicon
echo "📦 Building for macOS (Apple Silicon)..."
GOOS=darwin GOARCH=arm64 go build -o build/clipbridge-darwin-arm64 client/main.go

# Windows - 64bit
echo "📦 Building for Windows (64-bit)..."
GOOS=windows GOARCH=amd64 go build -ldflags "-H=windowsgui" -o build/clipbridge-windows-amd64.exe client/main.go

# Linux - 64bit
echo "📦 Building for Linux (64-bit)..."
GOOS=linux GOARCH=amd64 go build -o build/clipbridge-linux-amd64 client/main.go

echo "✅ Build complete! Binaries are in ./build/"
ls -lh build/
