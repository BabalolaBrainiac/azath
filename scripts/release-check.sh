#!/bin/bash
# Pre-release Check Script
#
# This script performs various checks before creating a release
# to ensure everything is ready.

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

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

# Main checks
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${BLUE}  Azath Pre-Release Check${NC}"
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""

# Check if in git repository
echo -e "${BLUE}Repository Checks:${NC}"
check "Git repository" "git rev-parse --git-dir"
check "Working tree clean" "git diff --quiet && git diff --cached --quiet"
check "On main branch" "git branch --show-current | grep -q '^main$'"
check "No unpushed commits" "git log origin/main..HEAD --oneline | wc -l | grep -q '^0$'"
echo ""

# Check Go environment
echo -e "${BLUE}Go Environment:${NC}"
check "Go installed" "command -v go"
check "Go version 1.23+" "go version | grep -E 'go1\.2[3-9]'"
check "go.mod tidy" "go mod tidy && git diff --quiet go.mod go.sum"
check "gofmt compliance" "test -z \"\$(gofmt -l .)\""
check "go vet clean" "go vet ./..."
echo ""

# Check tests
echo -e "${BLUE}Test Status:${NC}"
check "Tests pass" "go test ./..."
check "Race detector clean" "go test -race ./..."
echo ""

# Check builds
echo -e "${BLUE}Build Verification:${NC}"
check "Linux AMD64 build" "GOOS=linux GOARCH=amd64 go build -o /tmp/azath-linux-amd64 ./cmd/azath"
check "macOS AMD64 build" "GOOS=darwin GOARCH=amd64 go build -o /tmp/azath-darwin-amd64 ./cmd/azath"
check "Windows AMD64 build" "GOOS=windows GOARCH=amd64 go build -o /tmp/azath-windows-amd64.exe ./cmd/azath"
check "Linux ARM64 build" "GOOS=linux GOARCH=arm64 go build -o /tmp/azath-linux-arm64 ./cmd/azath"
check "macOS ARM64 build" "GOOS=darwin GOARCH=arm64 go build -o /tmp/azath-darwin-arm64 ./cmd/azath"
echo ""

# Check Docker
echo -e "${BLUE}Docker Checks:${NC}"
check "Docker installed" "command -v docker"
check "Dockerfile exists" "test -f Dockerfile"
check "Docker build works" "docker build -t azath-check -f Dockerfile ."

# Cleanup docker
if docker images | grep -q "azath-check"; then
    docker rmi azath-check >/dev/null 2>&1 || true
fi
echo ""

# Check configuration files
echo -e "${BLUE}Configuration Files:${NC}"
check ".goreleaser.yml exists" "test -f .goreleaser.yml"
check "goreleaser check" "goreleaser check"
check "Dockerfile.release exists" "test -f Dockerfile.release"
check "install.sh exists" "test -f scripts/install.sh"
check "install.sh executable" "test -x scripts/install.sh"
echo ""

# Check secrets and keys (soft checks)
echo -e "${BLUE}Secrets & Keys (Optional):${NC}"
check "GPG key available" "gpg --list-secret-keys --keyid-format LONG" || true
check "Docker Hub login configured" "docker info" || true
echo ""

# Summary
echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""

if [ $fail_count -eq 0 ]; then
    echo -e "${GREEN}All checks passed!${NC} Ready to release."
    echo ""
    echo "To create a release:"
    echo "  ./scripts/bump-version.sh patch --tag"
    echo "  # or"
    echo "  git tag -a vX.Y.Z -m \"Release vX.Y.Z\""
    echo "  git push --tags"
    exit 0
else
    echo -e "${RED}$fail_count/$check_count checks failed.${NC}"
    echo "Please fix the issues above before releasing."
    exit 1
fi
