#!/bin/bash
# Release Verification Script
#
# This script verifies a release by checking:
# - GitHub release exists and has all artifacts
# - Docker images are available
# - Homebrew formula is updated
# - Scoop manifest is updated
# - npm package is published

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
REPO="azathsh/azath"
VERSION="${1#v}"  # Remove 'v' prefix if present

if [ -z "$VERSION" ]; then
    echo -e "${RED}Error: Version required${NC}"
    echo "Usage: $0 <version>"
    echo "Example: $0 0.3.0"
    exit 1
fi

echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${BLUE}  Verifying Azath v${VERSION}${NC}"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""

check_count=0
fail_count=0

# Check function
check() {
    local name=$1
    local command=$2
    
    check_count=$((check_count + 1))
    echo -n "  Checking $name... "
    
    if eval "$command" >/dev/null 2>&1; then
        echo -e "${GREEN}✓${NC}"
        return 0
    else
        echo -e "${RED}✗${NC}"
        fail_count=$((fail_count + 1))
        return 1
    fi
}

# 1. Check GitHub Release
echo -e "${BLUE}GitHub Release:${NC}"
check "Release exists" "curl -sI 'https://github.com/${REPO}/releases/tag/v${VERSION}' | grep -q '200 OK'"
check "Linux AMD64 binary" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/azath_${VERSION}_linux_amd64.tar.gz' | grep -q '302\|200'"
check "Linux ARM64 binary" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/azath_${VERSION}_linux_arm64.tar.gz' | grep -q '302\|200'"
check "macOS AMD64 binary" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/azath_${VERSION}_darwin_amd64.tar.gz' | grep -q '302\|200'"
check "macOS ARM64 binary" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/azath_${VERSION}_darwin_arm64.tar.gz' | grep -q '302\|200'"
check "Windows AMD64 binary" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/azath_${VERSION}_windows_amd64.zip' | grep -q '302\|200'"
check "Checksums file" "curl -sI 'https://github.com/${REPO}/releases/download/v${VERSION}/checksums.txt' | grep -q '302\|200'"
check "SBOM files" "curl -s 'https://api.github.com/repos/${REPO}/releases/tags/v${VERSION}' | grep -q 'sbom'"
echo ""

# 2. Check Docker Images
echo -e "${BLUE}Docker Images:${NC}"
check "Docker Hub manifest (amd64)" "curl -s 'https://hub.docker.com/v2/repositories/azathsh/azath/tags/${VERSION}' | grep -q 'amd64'"
check "Docker Hub manifest (arm64)" "curl -s 'https://hub.docker.com/v2/repositories/azathsh/azath/tags/${VERSION}' | grep -q 'arm64'"
check "GHCR manifest" "curl -sI 'https://ghcr.io/v2/${REPO}/manifests/${VERSION}' | grep -q '200\|401'"
echo ""

# 3. Check Homebrew
echo -e "${BLUE}Homebrew Tap:${NC}"
check "Formula accessible" "curl -s 'https://raw.githubusercontent.com/azathsh/homebrew-tap/main/Formula/azath.rb' | grep -q '${VERSION}'"
check "Formula version match" "curl -s 'https://raw.githubusercontent.com/azathsh/homebrew-tap/main/Formula/azath.rb' | grep 'version' | grep -q '${VERSION}'"
echo ""

# 4. Check Scoop
echo -e "${BLUE}Scoop Bucket:${NC}"
check "Manifest accessible" "curl -s 'https://raw.githubusercontent.com/azathsh/scoop-azath/main/bucket/azath.json' | grep -q '${VERSION}'"
check "Manifest version match" "curl -s 'https://raw.githubusercontent.com/azathsh/scoop-azath/main/bucket/azath.json' | jq -r '.version' | grep -q '^${VERSION}$'"
echo ""

# 5. Check npm
echo -e "${BLUE}npm Registry:${NC}"
check "Package exists" "curl -s 'https://registry.npmjs.org/azath' | jq -r '.versions.\"${VERSION}\"' | grep -q 'version'"
check "Version published" "curl -s 'https://registry.npmjs.org/azath/${VERSION}' | grep -q 'version'"
echo ""

# 6. Check Signatures
echo -e "${BLUE}Signatures:${NC}"
check "Cosign signatures present" "curl -s 'https://api.github.com/repos/${REPO}/releases/tags/v${VERSION}' | grep -q '.sig'"
check "Certificate files present" "curl -s 'https://api.github.com/repos/${REPO}/releases/tags/v${VERSION}' | grep -q '.pem'"
echo ""

# Summary
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""

if [ $fail_count -eq 0 ]; then
    echo -e "${GREEN}All checks passed!${NC} v${VERSION} is fully released."
    echo ""
    echo "Installation commands:"
    echo "  Homebrew:  brew install azathsh/azath/azath"
    echo "  Scoop:     scoop install azath"
    echo "  npm:       npm install -g azath@${VERSION}"
    echo "  Docker:    docker pull azathsh/azath:${VERSION}"
    exit 0
else
    echo -e "${YELLOW}$fail_count/$check_count checks failed.${NC}"
    echo "Some distribution channels may not be fully updated yet."
    echo "This is normal immediately after a release - allow 5-10 minutes for propagation."
    exit 1
fi
