#!/bin/bash

# GophKeeper Build Script
# This script builds the GophKeeper server and client for multiple platforms

set -e

# Configuration
VERSION=${VERSION:-"dev"}
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DIR="bin"

# LDFLAGS for version information
LDFLAGS="-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME} -X main.GitCommit=${GIT_COMMIT}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to build for a specific platform
build_platform() {
    local goos=$1
    local goarch=$2
    local suffix=$3
    
    print_status "Building for ${goos}/${goarch}..."
    
    # Build server
    GOOS=${goos} GOARCH=${goarch} go build \
        -ldflags "${LDFLAGS}" \
        -o "${BUILD_DIR}/gophkeeper-server-${goos}-${goarch}${suffix}" \
        cmd/server/main.go
    
    # Build client
    GOOS=${goos} GOARCH=${goarch} go build \
        -ldflags "${LDFLAGS}" \
        -o "${BUILD_DIR}/gophkeeper-${goos}-${goarch}${suffix}" \
        cmd/client/main.go
    
    print_status "Built binaries for ${goos}/${goarch}"
}

# Main build function
main() {
    print_status "Starting GophKeeper build process..."
    print_status "Version: ${VERSION}"
    print_status "Build Time: ${BUILD_TIME}"
    print_status "Git Commit: ${GIT_COMMIT}"
    
    # Clean and create build directory
    rm -rf ${BUILD_DIR}
    mkdir -p ${BUILD_DIR}
    
    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed or not in PATH"
        exit 1
    fi
    
    # Check Go version
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    print_status "Using Go version: ${GO_VERSION}"
    
    # Download dependencies
    print_status "Downloading dependencies..."
    go mod download
    
    # Run tests
    if [[ "${SKIP_TESTS}" != "true" ]]; then
        print_status "Running tests..."
        go test ./... -v
    else
        print_warning "Skipping tests (SKIP_TESTS=true)"
    fi
    
    # Build for different platforms
    print_status "Building for multiple platforms..."
    
    # Linux
    build_platform "linux" "amd64" ""
    build_platform "linux" "arm64" ""
    
    # Windows
    build_platform "windows" "amd64" ".exe"
    
    # macOS
    build_platform "darwin" "amd64" ""
    build_platform "darwin" "arm64" ""
    
    # Create checksums
    print_status "Creating checksums..."
    cd ${BUILD_DIR}
    if command -v sha256sum &> /dev/null; then
        sha256sum * > checksums.txt
    elif command -v shasum &> /dev/null; then
        shasum -a 256 * > checksums.txt
    else
        print_warning "No checksum utility found, skipping checksums"
    fi
    cd ..
    
    # List built files
    print_status "Build completed successfully!"
    print_status "Built files:"
    ls -la ${BUILD_DIR}/
    
    # Calculate total size
    if command -v du &> /dev/null; then
        TOTAL_SIZE=$(du -sh ${BUILD_DIR} | cut -f1)
        print_status "Total build size: ${TOTAL_SIZE}"
    fi
}

# Handle command line arguments
case "${1:-}" in
    "clean")
        print_status "Cleaning build directory..."
        rm -rf ${BUILD_DIR}
        print_status "Clean completed"
        ;;
    "test")
        print_status "Running tests only..."
        go test ./... -v -cover
        ;;
    "local")
        print_status "Building for local platform only..."
        rm -rf ${BUILD_DIR}
        mkdir -p ${BUILD_DIR}
        go build -ldflags "${LDFLAGS}" -o "${BUILD_DIR}/gophkeeper-server" cmd/server/main.go
        go build -ldflags "${LDFLAGS}" -o "${BUILD_DIR}/gophkeeper" cmd/client/main.go
        print_status "Local build completed"
        ;;
    "help"|"-h"|"--help")
        echo "GophKeeper Build Script"
        echo ""
        echo "Usage: $0 [command]"
        echo ""
        echo "Commands:"
        echo "  (no args)  Build for all platforms"
        echo "  clean      Clean build directory"
        echo "  test       Run tests only"
        echo "  local      Build for local platform only"
        echo "  help       Show this help message"
        echo ""
        echo "Environment variables:"
        echo "  VERSION      Set build version (default: dev)"
        echo "  SKIP_TESTS   Skip running tests (default: false)"
        ;;
    "")
        main
        ;;
    *)
        print_error "Unknown command: $1"
        print_status "Use '$0 help' for usage information"
        exit 1
        ;;
esac
