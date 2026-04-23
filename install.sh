#!/bin/sh
# Omninode Installer
# Usage: Run on the target machine after cloning the repo

set -e

REPO="JsprHpprtz/omninode"
INSTALL_DIR="/usr/local/bin"

echo "Building Omninode from source..."

if ! command -v go >/dev/null 2>&1; then
    echo "Go not found. Please install Go first: https://go.dev/dl/"
    exit 1
fi

# Build binaries
GOTOOLCHAIN=local go build ./cmd/omninode
GOTOOLCHAIN=local go build ./cmd/omni
GOTOOLCHAIN=local go build ./cmd/relay

# Install
cp omninode "$INSTALL_DIR/"
cp omni "$INSTALL_DIR/"
cp relay "$INSTALL_DIR/"

echo "Omninode installed to $INSTALL_DIR/"
echo ""
echo "Quick start:"
echo "  1. Start relay on a server:  relay -addr :8443"
echo "  2. Start node:               OMNI_RELAY=wss://your-server:8443/ws omninode start"
echo "  3. Show pairing code:        omninode pair"
