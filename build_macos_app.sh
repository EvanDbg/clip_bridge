#!/bin/bash

# ClipBridge macOS .app Bundle 构建脚本
# 用于构建标准的 macOS 应用程序包

set -e  # 遇到错误立即退出

echo "🍎 Building ClipBridge.app for macOS..."

# 配置变量
APP_NAME="ClipBridge"
BUNDLE_ID="com.clipbridge.app"
VERSION="1.0.0"
BUILD_DIR="build"
APP_BUNDLE="${BUILD_DIR}/${APP_NAME}.app"
CONTENTS_DIR="${APP_BUNDLE}/Contents"
MACOS_DIR="${CONTENTS_DIR}/MacOS"
RESOURCES_DIR="${CONTENTS_DIR}/Resources"

# 清理旧的 .app bundle
if [ -d "${APP_BUNDLE}" ]; then
    echo "🧹 Cleaning old bundle..."
    rm -rf "${APP_BUNDLE}"
fi

# 创建 .app bundle 目录结构
echo "📁 Creating bundle structure..."
mkdir -p "${MACOS_DIR}"
mkdir -p "${RESOURCES_DIR}"

# 编译 Go 程序
echo "🔨 Building Go binary..."

# systray 库需要 CGO 支持
export CGO_ENABLED=1

# 检测当前系统架构
ARCH=$(uname -m)
if [ "$ARCH" = "arm64" ]; then
    echo "  - Building for Apple Silicon (arm64)..."
    GOOS=darwin GOARCH=arm64 go build -o "${MACOS_DIR}/clipbridge" client/main.go
else
    echo "  - Building for Intel (amd64)..."
    GOOS=darwin GOARCH=amd64 go build -o "${MACOS_DIR}/clipbridge" client/main.go
fi

# 注意: Universal Binary 需要交叉编译工具链，暂时仅构建当前架构
# 如果需要 Universal Binary，请在对应架构的 Mac 上分别编译后使用 lipo 合并


# 设置可执行权限
chmod +x "${MACOS_DIR}/clipbridge"

# 生成 Info.plist
echo "📝 Generating Info.plist..."
cp Info.plist.template "${CONTENTS_DIR}/Info.plist"

# 复制配置文件示例到 Resources（可选）
if [ -f "config.json.example" ]; then
    echo "📋 Copying config example to Resources..."
    cp config.json.example "${RESOURCES_DIR}/"
fi

# 复制实际配置文件到 MacOS 目录（如果存在）
if [ -f "build/config.json" ]; then
    echo "📋 Copying config.json to MacOS directory..."
    cp build/config.json "${MACOS_DIR}/config.json"
elif [ -f "config.json" ]; then
    echo "📋 Copying config.json to MacOS directory..."
    cp config.json "${MACOS_DIR}/config.json"
else
    echo "⚠️  Warning: No config.json found. Create one before running the app."
fi


# 检查并复制图标（如果存在）
if [ -f "icon.icns" ]; then
    echo "🎨 Copying app icon..."
    cp icon.icns "${RESOURCES_DIR}/"
fi

# 显示构建信息
echo ""
echo "✅ Build complete!"
echo ""
echo "📦 Bundle: ${APP_BUNDLE}"
echo "📏 Size: $(du -sh "${APP_BUNDLE}" | cut -f1)"
echo ""
echo "🚀 Run with:"
echo "   open ${APP_BUNDLE}"
echo ""
echo "🔍 View logs with:"
echo "   ${APP_BUNDLE}/Contents/MacOS/clipbridge"
echo ""
echo "📋 Bundle contents:"
ls -lh "${MACOS_DIR}"
