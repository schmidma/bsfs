#!/bin/bash
set -e

BINARY_NAME="bsfs"
BUILD_DIR="build"

echo "Using binary name: $BINARY_NAME"
echo "Starting cross-compilation for $BINARY_NAME"
mkdir -p $BUILD_DIR

echo "Compiling for Linux AMD64..."
GOOS=linux GOARCH=amd64 go build -o $BUILD_DIR/${BINARY_NAME}_linux_amd64

echo "Compiling for Linux ARM64..."
GOOS=linux GOARCH=arm64 go build -o $BUILD_DIR/${BINARY_NAME}_linux_arm64

echo "Done."