#!/usr/bin/env bash

# Git Tool Installation Script
# Supports Linux, macOS, and MSYS2

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

echo -e "${GREEN}Git Tool (gt) Installation Script${NC}"
echo ""

# Map architecture names
case "$ARCH" in
    x86_64)
        ARCH="amd64"
        ;;
    aarch64|arm64)
        ARCH="arm64"
        ;;
    i386|i686)
        ARCH="386"
        ;;
    *)
        echo -e "${RED}Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

# Map OS names
case "$OS" in
    linux)
        BINARY="gt-linux-${ARCH}"
        ;;
    darwin)
        BINARY="gt-darwin-${ARCH}"
        ;;
    msys*|mingw*|cygwin*)
        BINARY="gt-windows-${ARCH}.exe"
        ;;
    *)
        echo -e "${RED}Unsupported operating system: $OS${NC}"
        exit 1
        ;;
esac

echo "Detected platform: $OS/$ARCH"
echo "Binary to install: $BINARY"
echo ""

# Check if binary exists in build directory
if [ ! -f "build/$BINARY" ]; then
    echo -e "${YELLOW}Binary not found in build directory. Building...${NC}"
    if ! command -v make &> /dev/null; then
        echo -e "${RED}make command not found. Please install make or build manually.${NC}"
        exit 1
    fi
    make build-all
fi

if [ ! -f "build/$BINARY" ]; then
    echo -e "${RED}Failed to build binary${NC}"
    exit 1
fi

# Determine install location
if [ -w "/usr/local/bin" ]; then
    INSTALL_DIR="/usr/local/bin"
elif [ -w "$HOME/.local/bin" ]; then
    INSTALL_DIR="$HOME/.local/bin"
    mkdir -p "$INSTALL_DIR"
else
    INSTALL_DIR="$HOME/bin"
    mkdir -p "$INSTALL_DIR"
fi

# Install binary
echo "Installing to $INSTALL_DIR/gt"

if [[ "$BINARY" == *.exe ]]; then
    cp "build/$BINARY" "$INSTALL_DIR/gt.exe"
    chmod +x "$INSTALL_DIR/gt.exe"
    INSTALLED_BINARY="gt.exe"
else
    cp "build/$BINARY" "$INSTALL_DIR/gt"
    chmod +x "$INSTALL_DIR/gt"
    INSTALLED_BINARY="gt"
fi

echo -e "${GREEN}Installation successful!${NC}"
echo ""
echo "Run 'gt --help' to get started"

# Check if install directory is in PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo -e "${YELLOW}Warning: $INSTALL_DIR is not in your PATH${NC}"
    echo "Add this to your shell profile (.bashrc, .zshrc, etc.):"
    echo "  export PATH=\"\$PATH:$INSTALL_DIR\""
fi
