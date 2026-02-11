#!/bin/sh
# Azath Universal Install Script
# https://azath.sh
#
# This script downloads and installs the latest (or specified) version of Azath
# Supports: Linux, macOS, Windows (via WSL/Git Bash)
# Architectures: amd64, arm64
#
# Usage:
#   curl -sSL https://azath.sh/install.sh | sh
#   curl -sSL https://azath.sh/install.sh | sh -s -- --version v0.3.0
#   curl -sSL https://azath.sh/install.sh | sh -s -- --install-dir ~/bin
#   curl -sSL https://azath.sh/install.sh | sh -s -- --no-sudo

set -e

# Configuration
REPO="azathsh/azath"
BINARY_NAME="azath"
GITHUB_URL="https://github.com/${REPO}"
API_URL="https://api.github.com/repos/${REPO}"
INSTALL_DIR=""
VERSION=""
SUDO="sudo"
NO_SUDO=false
DRY_RUN=false
FORCE=false

# Colors (disabled for non-interactive or Windows)
RED=''
GREEN=''
YELLOW=''
BLUE=''
RESET=''

if [ -t 1 ] && command -v tput >/dev/null 2>&1; then
    RED=$(tput setaf 1)
    GREEN=$(tput setaf 2)
    YELLOW=$(tput setaf 3)
    BLUE=$(tput setaf 4)
    RESET=$(tput sgr0)
fi

# Logging functions
log_info() {
    printf "%s==>%s %s\n" "$BLUE" "$RESET" "$1"
}

log_success() {
    printf "%s✓%s %s\n" "$GREEN" "$RESET" "$1"
}

log_warn() {
    printf "%s⚠%s %s\n" "$YELLOW" "$RESET" "$1"
}

log_error() {
    printf "%s✗%s %s\n" "$RED" "$RESET" "$1"
}

# Print banner
print_banner() {
    cat << 'EOF'
    _                  _   
   / \   _ __ ___  ___| |_ 
  / _ \ | '__/ _ \/ __| __|
 / ___ \| | |  __/\__ \ |_ 
/_/   \_\_|  \___||___/\__|
                            
EOF
    echo ""
}

# Detect OS
detect_os() {
    case "$(uname -s)" in
        Linux*)     echo "linux" ;;
        Darwin*)    echo "darwin" ;;
        CYGWIN*|MINGW*|MSYS*|Windows_NT)
                    echo "windows" ;;
        *)          echo "unknown" ;;
    esac
}

# Detect architecture
detect_arch() {
    local arch
    arch=$(uname -m)
    case "$arch" in
        x86_64|amd64)   echo "amd64" ;;
        arm64|aarch64)  echo "arm64" ;;
        armv7l|armv7)   echo "arm" ;;
        i386|i686)      echo "386" ;;
        *)              echo "$arch" ;;
    esac
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Get latest version from GitHub
get_latest_version() {
    local version
    
    # Try using curl with GitHub API
    if command_exists curl; then
        version=$(curl -s "$API_URL/releases/latest" | grep -o '"tag_name": "[^"]*"' | grep -o 'v[0-9.]*')
    fi
    
    # Fallback: use git ls-remote
    if [ -z "$version" ] && command_exists git; then
        version=$(git ls-remote --tags "$GITHUB_URL" | grep -o 'refs/tags/v[0-9.]*' | sort -V | tail -1 | sed 's/refs\///')
    fi
    
    echo "$version"
}

# Download file with progress
download() {
    local url="$1"
    local output="$2"
    
    if command_exists curl; then
        curl -fsSL -o "$output" "$url" 2>&1
    elif command_exists wget; then
        wget -q -O "$output" "$url" 2>&1
    else
        log_error "Neither curl nor wget found. Please install one of them."
        return 1
    fi
}

# Verify checksum
verify_checksum() {
    local file="$1"
    local checksum_file="$2"
    local binary_name="$3"
    
    if ! command_exists sha256sum && ! command_exists shasum; then
        log_warn "sha256sum/shasum not found. Skipping checksum verification."
        return 0
    fi
    
    local expected_checksum
    if command_exists sha256sum; then
        expected_checksum=$(grep "$(basename "$file")" "$checksum_file" | awk '{print $1}')
    else
        expected_checksum=$(grep "$(basename "$file")" "$checksum_file" | awk '{print $1}')
    fi
    
    if [ -z "$expected_checksum" ]; then
        log_warn "Could not find checksum for $(basename "$file"). Skipping verification."
        return 0
    fi
    
    local actual_checksum
    if command_exists sha256sum; then
        actual_checksum=$(sha256sum "$file" | awk '{print $1}')
    else
        actual_checksum=$(shasum -a 256 "$file" | awk '{print $1}')
    fi
    
    if [ "$expected_checksum" != "$actual_checksum" ]; then
        log_error "Checksum verification failed!"
        log_error "Expected: $expected_checksum"
        log_error "Actual:   $actual_checksum"
        return 1
    fi
    
    log_success "Checksum verified"
    return 0
}

# Extract archive
extract_archive() {
    local archive="$1"
    local dest="$2"
    
    case "$archive" in
        *.tar.gz|*.tgz)
            tar -xzf "$archive" -C "$dest"
            ;;
        *.zip)
            if command_exists unzip; then
                unzip -q -o "$archive" -d "$dest"
            else
                log_error "unzip not found. Cannot extract $archive"
                return 1
            fi
            ;;
        *)
            log_error "Unknown archive format: $archive"
            return 1
            ;;
    esac
}

# Find binary in extracted directory
find_binary() {
    local dir="$1"
    local name="$2"
    
    # Look for binary in extracted directory
    find "$dir" -type f -name "$name" 2>/dev/null | head -1
}

# Install binary
install_binary() {
    local binary="$1"
    local dest_dir="$2"
    local sudo_cmd="$3"
    
    local dest="${dest_dir}/${BINARY_NAME}"
    
    # Create destination directory if it doesn't exist
    if [ ! -d "$dest_dir" ]; then
        if [ -n "$sudo_cmd" ] && [ "$NO_SUDO" = false ]; then
            $sudo_cmd mkdir -p "$dest_dir"
        else
            mkdir -p "$dest_dir"
        fi
    fi
    
    # Check if destination is writable
    if [ -w "$dest_dir" ] || [ "$NO_SUDO" = true ]; then
        cp -f "$binary" "$dest"
        chmod +x "$dest"
    else
        $sudo_cmd cp -f "$binary" "$dest"
        $sudo_cmd chmod +x "$dest"
    fi
}

# Main installation function
main() {
    print_banner
    
    # Parse arguments
    while [ $# -gt 0 ]; do
        case "$1" in
            --version|-v)
                VERSION="$2"
                shift 2
                ;;
            --install-dir|-d)
                INSTALL_DIR="$2"
                shift 2
                ;;
            --no-sudo)
                NO_SUDO=true
                SUDO=""
                shift
                ;;
            --dry-run)
                DRY_RUN=true
                shift
                ;;
            --force|-f)
                FORCE=true
                shift
                ;;
            --help|-h)
                cat << 'EOF'
Azath Install Script

Usage: install.sh [OPTIONS]

Options:
  --version, -v      Install specific version (default: latest)
  --install-dir, -d  Installation directory (default: auto-detect)
  --no-sudo          Do not use sudo
  --dry-run          Show what would be done without executing
  --force, -f        Force installation even if already installed
  --help, -h         Show this help message

Examples:
  curl -sSL https://azath.sh/install.sh | sh
  curl -sSL https://azath.sh/install.sh | sh -s -- --version v0.3.0
  curl -sSL https://azath.sh/install.sh | sh -s -- --install-dir ~/bin
  curl -sSL https://azath.sh/install.sh | sh -s -- --no-sudo

EOF
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                exit 1
                ;;
        esac
    done
    
    # Detect platform
    local os arch
    os=$(detect_os)
    arch=$(detect_arch)
    
    if [ "$os" = "unknown" ]; then
        log_error "Unsupported operating system: $(uname -s)"
        exit 1
    fi
    
    log_info "Detected platform: ${os}/${arch}"
    
    # Determine install directory
    if [ -z "$INSTALL_DIR" ]; then
        if [ "$os" = "windows" ]; then
            INSTALL_DIR="/usr/local/bin"
        elif [ -d "$HOME/.local/bin" ]; then
            INSTALL_DIR="$HOME/.local/bin"
        elif [ -w "/usr/local/bin" ]; then
            INSTALL_DIR="/usr/local/bin"
        else
            INSTALL_DIR="$HOME/.local/bin"
        fi
    fi
    
    # Check if already installed
    if [ "$FORCE" = false ] && command_exists "$BINARY_NAME"; then
        local current_version
        current_version=$($BINARY_NAME version 2>/dev/null | grep -o 'v[0-9.]*' || echo "unknown")
        log_warn "Azath is already installed (version: $current_version)"
        printf "Reinstall? [y/N] "
        read -r response
        case "$response" in
            [Yy]*)
                log_info "Reinstalling..."
                ;;
            *)
                log_info "Installation cancelled"
                exit 0
                ;;
        esac
    fi
    
    # Get version
    if [ -z "$VERSION" ]; then
        log_info "Fetching latest version..."
        VERSION=$(get_latest_version)
        if [ -z "$VERSION" ]; then
            log_error "Could not determine latest version"
            exit 1
        fi
    fi
    
    # Remove 'v' prefix if present for URL construction
    local version_no_v="${VERSION#v}"
    log_info "Installing Azath ${VERSION}..."
    
    # Construct download URL
    local filename
    if [ "$os" = "windows" ]; then
        filename="${BINARY_NAME}_${version_no_v}_${os}_${arch}.zip"
    else
        filename="${BINARY_NAME}_${version_no_v}_${os}_${arch}.tar.gz"
    fi
    
    local download_url="${GITHUB_URL}/releases/download/${VERSION}/${filename}"
    local checksum_url="${GITHUB_URL}/releases/download/${VERSION}/checksums.txt"
    
    if [ "$DRY_RUN" = true ]; then
        echo ""
        echo "Dry run - would execute:"
        echo "  OS:        $os"
        echo "  Arch:      $arch"
        echo "  Version:   $VERSION"
        echo "  Install:   $INSTALL_DIR"
        echo "  Download:  $download_url"
        echo "  Checksum:  $checksum_url"
        exit 0
    fi
    
    # Create temp directory
    local tmpdir
    tmpdir=$(mktemp -d)
    trap 'rm -rf "$tmpdir"' EXIT
    
    # Download binary
    log_info "Downloading ${filename}..."
    local archive_path="${tmpdir}/${filename}"
    
    if ! download "$download_url" "$archive_path"; then
        log_error "Failed to download from: $download_url"
        log_info "The requested version may not exist or your platform may not be supported."
        exit 1
    fi
    
    log_success "Downloaded successfully"
    
    # Download and verify checksum
    log_info "Verifying checksum..."
    local checksum_path="${tmpdir}/checksums.txt"
    if download "$checksum_url" "$checksum_path" 2>/dev/null; then
        if verify_checksum "$archive_path" "$checksum_path" "$filename"; then
            log_success "Checksum verified"
        fi
    else
        log_warn "Could not download checksums. Skipping verification."
    fi
    
    # Extract archive
    log_info "Extracting archive..."
    local extract_dir="${tmpdir}/extract"
    mkdir -p "$extract_dir"
    
    if ! extract_archive "$archive_path" "$extract_dir"; then
        log_error "Failed to extract archive"
        exit 1
    fi
    
    # Find binary
    local binary_path
    binary_path=$(find_binary "$extract_dir" "$BINARY_NAME")
    
    if [ -z "$binary_path" ]; then
        log_error "Could not find binary in archive"
        exit 1
    fi
    
    # Install binary
    log_info "Installing to ${INSTALL_DIR}..."
    if ! install_binary "$binary_path" "$INSTALL_DIR" "$SUDO"; then
        log_error "Failed to install binary"
        exit 1
    fi
    
    log_success "Installed successfully!"
    
    # Verify installation
    if command_exists "$BINARY_NAME"; then
        local installed_version
        installed_version=$($BINARY_NAME version 2>/dev/null | head -1)
        log_success "Azath is ready: $installed_version"
    else
        log_warn "Azath was installed but is not in your PATH"
        log_info "Add the following to your shell profile:"
        echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    fi
    
    # Post-install message
    echo ""
    echo "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
    echo ""
    log_info "Next steps:"
    echo ""
    echo "  1. Navigate to your project:"
    echo "     cd /path/to/your/project"
    echo ""
    echo "  2. Initialize Azath in your repository:"
    echo "     azath init"
    echo ""
    echo "  3. Scan for existing secrets:"
    echo "     azath scan-all ."
    echo ""
    echo "  4. Check out the documentation:"
    echo "     https://azath.sh/docs"
    echo ""
    echo "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${RESET}"
    echo ""
}

# Run main function
main "$@"
