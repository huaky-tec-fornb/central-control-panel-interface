#!/bin/bash
set -e

cd "$(dirname "$0")"
rm -rf build
mkdir -p build

echo "=== Building macOS (Apple Silicon) ==="
GOOS=darwin GOARCH=arm64 go build -o build/mac/ccp-interface .
cp -r web build/mac/

echo "=== Building macOS (Intel) ==="
GOOS=darwin GOARCH=amd64 go build -o build/mac-intel/ccp-interface .
cp -r web build/mac-intel/

echo "=== Building Windows (64-bit) ==="
GOOS=windows GOARCH=amd64 go build -o build/windows/ccp-interface.exe .
cp -r web build/windows/

echo ""
echo "Done. Output:"
echo "  build/mac/         → macOS (Apple Silicon)"
echo "  build/mac-intel/   → macOS (Intel)"
echo "  build/windows/     → Windows (64-bit)"
echo ""
echo "Distribute the folder: ccp-interface + web/"
