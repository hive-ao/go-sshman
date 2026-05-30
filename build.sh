#!/bin/bash
set -e

APP_NAME="sshman"
BUILD_DIR="./dist"

mkdir -p "$BUILD_DIR"

echo "🔨 Building $APP_NAME for macOS (arm64 / Apple Silicon)..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-arm64" ./cmd/

echo "🔨 Building $APP_NAME for macOS (amd64 / Intel)..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o "$BUILD_DIR/${APP_NAME}-darwin-amd64" ./cmd/

echo ""
echo "✅ Build complete:"
ls -lh "$BUILD_DIR"/

echo ""
echo "👉 Usage (Apple Silicon):"
echo "   cp $BUILD_DIR/${APP_NAME}-darwin-arm64 /usr/local/bin/sshman"
echo "   chmod +x /usr/local/bin/sshman"
echo "   sshman"
