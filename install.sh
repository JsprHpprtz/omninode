#!/bin/sh
# Omninode Installer
# Usage: curl -fsSL https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.sh | sh

set -e

REPO="JsprHpprtz/omninode"
INSTALL_DIR="/usr/local/bin"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    amd64)   ARCH="amd64" ;;
    arm64)   ARCH="arm64" ;;
    aarch64) ARCH="arm64" ;;
    *)       echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
    linux)   OS="linux" ;;
    darwin)  OS="darwin" ;;
    mingw*|cygwin*|msys*) OS="windows" ;;
    *)       echo "Unsupported OS: $OS"; exit 1 ;;
esac

SUFFIX="${OS}-${ARCH}"

echo "Installing Omninode for ${OS}/${ARCH}..."

# Get latest release
LATEST_URL="https://api.github.com/repos/${REPO}/releases/latest"
DOWNLOAD_URL=$(curl -sL "$LATEST_URL" | grep "browser_download_url.*omninode-${SUFFIX}" | cut -d '"' -f 4)

if [ -z "$DOWNLOAD_URL" ]; then
    echo "No prebuilt binary found for ${SUFFIX}."
    echo "Building from source instead..."
    
    if ! command -v go >/dev/null 2>&1; then
        echo "Go not found. Please install Go first: https://go.dev/dl/"
        exit 1
    fi
    
    git clone --depth 1 "https://github.com/${REPO}.git" /tmp/omninode-build
    cd /tmp/omninode-build
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/omninode ./cmd/omninode
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/omni ./cmd/omni
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/relay ./cmd/relay
    
    cp /tmp/omninode "$INSTALL_DIR/"
    cp /tmp/omni "$INSTALL_DIR/"
    cp /tmp/relay "$INSTALL_DIR/"
    rm -rf /tmp/omninode-build
else
    echo "Downloading from: $DOWNLOAD_URL"
    curl -sL "$DOWNLOAD_URL" -o /tmp/omninode
    
    OMNI_URL=$(echo "$DOWNLOAD_URL" | sed "s/omninode-${SUFFIX}/omni-${SUFFIX}/")
    RELAY_URL=$(echo "$DOWNLOAD_URL" | sed "s/omninode-${SUFFIX}/relay-${SUFFIX}/")
    
    curl -sL "$OMNI_URL" -o /tmp/omni
    curl -sL "$RELAY_URL" -o /tmp/relay
    
    chmod +x /tmp/omninode /tmp/omni /tmp/relay
    
    cp /tmp/omninode "$INSTALL_DIR/"
    cp /tmp/omni "$INSTALL_DIR/"
    cp /tmp/relay "$INSTALL_DIR/"
fi

echo ""
echo "✓ Omninode installed to $INSTALL_DIR/"
echo ""
echo "Quick start:"
echo "  1. Start relay on a server:  relay -addr :8443"
echo "  2. Start node:               OMNI_RELAY=wss://your-server:8443/ws omninode start"
echo "  3. Show pairing code:        omninode pair"
echo ""
echo "Permission modes:"
echo "  OMNI_MODE=readonly   # Read-only access"
echo "  OMNI_MODE=readwrite  # Read/write access (default)"
echo "  OMNI_MODE=root       # Full system access"
