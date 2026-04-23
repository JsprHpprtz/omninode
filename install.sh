#!/bin/sh
# Omninode Universal Installer
# Works on: Linux, macOS, Windows (Git Bash / MSYS2 / Cygwin / WSL)
# Usage: curl -fsSL https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.sh | sh

set -e

REPO="JsprHpprtz/omninode"

# Detect OS
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    amd64)   ARCH="amd64" ;;
    arm64)   ARCH="arm64" ;;
    aarch64) ARCH="arm64" ;;
    *)       echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

# Detect Windows variants (Git Bash, MSYS2, Cygwin)
IS_WINDOWS=false
INSTALL_DIR=""
BIN_EXT=""

case "$OS" in
    linux)
        OS="linux"
        INSTALL_DIR="/usr/local/bin"
        ;;
    darwin)
        OS="darwin"
        INSTALL_DIR="/usr/local/bin"
        ;;
    mingw*|cygwin*|msys*)
        IS_WINDOWS=true
        OS="windows"
        BIN_EXT=".exe"
        # On Windows shell environments, install to user's bin dir
        if [ -n "$USERPROFILE" ]; then
            INSTALL_DIR="$USERPROFILE/bin"
        elif [ -n "$HOME" ]; then
            INSTALL_DIR="$HOME/bin"
        else
            INSTALL_DIR="/c/omninode"
        fi
        ;;
    *)
        echo "Unsupported OS: $OS"
        exit 1
        ;;
esac

SUFFIX="${OS}-${ARCH}"

echo "Installing Omninode for ${OS}/${ARCH}..."

# Create install directory
mkdir -p "$INSTALL_DIR"

# Get latest release
LATEST_URL="https://api.github.com/repos/${REPO}/releases/latest"
DOWNLOAD_URL=$(curl -sL "$LATEST_URL" | grep "browser_download_url.*omninode-${SUFFIX}${BIN_EXT}" | head -1 | cut -d '"' -f 4)

if [ -z "$DOWNLOAD_URL" ]; then
    echo "No prebuilt binary found for ${SUFFIX}."
    echo "Building from source instead..."

    if ! command -v go >/dev/null 2>&1; then
        echo "Go not found. Please install Go first: https://go.dev/dl/"
        exit 1
    fi

    git clone --depth 1 "https://github.com/${REPO}.git" /tmp/omninode-build
    cd /tmp/omninode-build
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/omninode${BIN_EXT} ./cmd/omninode
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/omni${BIN_EXT} ./cmd/omni
    GOTOOLCHAIN=local go build -ldflags="-s -w" -o /tmp/relay${BIN_EXT} ./cmd/relay

    cp /tmp/omninode${BIN_EXT} "$INSTALL_DIR/"
    cp /tmp/omni${BIN_EXT} "$INSTALL_DIR/"
    cp /tmp/relay${BIN_EXT} "$INSTALL_DIR/"
    rm -rf /tmp/omninode-build
else
    echo "Downloading from: $DOWNLOAD_URL"
    curl -sL "$DOWNLOAD_URL" -o "$INSTALL_DIR/omninode${BIN_EXT}"

    OMNI_URL=$(echo "$DOWNLOAD_URL" | sed "s/omninode-${SUFFIX}${BIN_EXT}/omni-${SUFFIX}${BIN_EXT}/")
    RELAY_URL=$(echo "$DOWNLOAD_URL" | sed "s/omninode-${SUFFIX}${BIN_EXT}/relay-${SUFFIX}${BIN_EXT}/")

    curl -sL "$OMNI_URL" -o "$INSTALL_DIR/omni${BIN_EXT}"
    curl -sL "$RELAY_URL" -o "$INSTALL_DIR/relay${BIN_EXT}"

    chmod +x "$INSTALL_DIR/omninode${BIN_EXT}" "$INSTALL_DIR/omni${BIN_EXT}" "$INSTALL_DIR/relay${BIN_EXT}"
fi

echo ""
echo "✓ Omninode installed to $INSTALL_DIR/"

# Add to PATH if not already there
if [ "$IS_WINDOWS" = true ]; then
    # Windows Git Bash / MSYS2 — try to update PATH permanently
    if command -v powershell.exe >/dev/null 2>&1; then
        WIN_PATH=$(powershell.exe -Command "[Environment]::GetEnvironmentVariable('Path', 'User')" 2>/dev/null | tr -d '\r')
        if [ -n "$WIN_PATH" ] && ! echo "$WIN_PATH" | grep -qi "$(echo "$INSTALL_DIR" | sed 's/\//\\\\/g')"; then
            UNIX_TO_WIN=$(echo "$INSTALL_DIR" | sed 's/^\([a-zA-Z]\):\/\1\\/' | sed 's/\//\\/g')
            powershell.exe -Command "[Environment]::SetEnvironmentVariable('Path', \"$WIN_PATH;$UNIX_TO_WIN\", 'User')" 2>/dev/null || true
            echo "✓ Added to Windows PATH. Restart your terminal to use omninode."
        fi
    fi
    echo ""
    echo "Quick start:"
    echo "  1. Start relay:              relay.exe -addr :8443"
    echo "  2. Start node:               OMNI_RELAY=wss://your-server:8443/ws omninode.exe start"
    echo "  3. Show pairing code:        omninode.exe pair"
else
    echo ""
    echo "Quick start:"
    echo "  1. Start relay on a server:  relay -addr :8443"
    echo "  2. Start node:               OMNI_RELAY=wss://your-server:8443/ws omninode start"
    echo "  3. Show pairing code:        omninode pair"
fi

echo ""
echo "Permission modes:"
echo "  OMNI_MODE=readonly   # Read-only access"
echo "  OMNI_MODE=readwrite  # Read/write access (default)"
echo "  OMNI_MODE=root       # Full system access"
