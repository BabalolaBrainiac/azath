#!/bin/bash
# Azath Version Bump Script
# 
# Usage:
#   ./scripts/bump-version.sh patch   # 0.3.0 -> 0.3.1
#   ./scripts/bump-version.sh minor   # 0.3.0 -> 0.4.0
#   ./scripts/bump-version.sh major   # 0.3.0 -> 1.0.0
#   ./scripts/bump-version.sh 1.2.3   # Set specific version
#
# This script:
# - Updates version in all relevant files
# - Creates a git commit
# - Optionally creates a git tag

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Get current version from git tags or default
get_current_version() {
    local latest_tag
    latest_tag=$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0")
    echo "${latest_tag#v}"  # Remove 'v' prefix
}

# Bump version based on type
bump_version() {
    local version=$1
    local bump_type=$2
    
    local major=$(echo "$version" | cut -d. -f1)
    local minor=$(echo "$version" | cut -d. -f2)
    local patch=$(echo "$version" | cut -d. -f3)
    
    case "$bump_type" in
        major)
            major=$((major + 1))
            minor=0
            patch=0
            ;;
        minor)
            minor=$((minor + 1))
            patch=0
            ;;
        patch)
            patch=$((patch + 1))
            ;;
        *)
            echo "Invalid bump type: $bump_type"
            exit 1
            ;;
    esac
    
    echo "${major}.${minor}.${patch}"
}

# Validate semantic version
validate_version() {
    local version=$1
    if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        echo -e "${RED}Error: Invalid version format: $version${NC}"
        echo "Version must be in semantic versioning format (e.g., 1.2.3)"
        exit 1
    fi
}

# Update version in a file
update_file() {
    local file=$1
    local old_version=$2
    local new_version=$3
    local pattern=${4:-"$old_version"}
    
    if [ ! -f "$file" ]; then
        echo -e "${YELLOW}Warning: $file not found, skipping...${NC}"
        return
    fi
    
    # Check if file contains the old version
    if grep -q "$pattern" "$file"; then
        # Use sed to replace version
        if [[ "$OSTYPE" == "darwin"* ]]; then
            # macOS sed
            sed -i '' "s/$pattern/$new_version/g" "$file"
        else
            # Linux sed
            sed -i "s/$pattern/$new_version/g" "$file"
        fi
        echo -e "  ${GREEN}✓${NC} Updated $file"
    else
        echo -e "  ${YELLOW}⚠${NC} Pattern not found in $file"
    fi
}

# Main function
main() {
    local bump_type=${1:-patch}
    local create_tag=${2:-false}
    
    # Get current version
    local current_version
    current_version=$(get_current_version)
    
    # Determine new version
    local new_version
    if [[ "$bump_type" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        new_version="$bump_type"
    else
        new_version=$(bump_version "$current_version" "$bump_type")
    fi
    
    validate_version "$new_version"
    
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${BLUE}  Azath Version Bump${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
    echo -e "Current version: ${YELLOW}v${current_version}${NC}"
    echo -e "New version:     ${GREEN}v${new_version}${NC}"
    echo ""
    
    # Confirm
    read -p "Continue? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}Aborted.${NC}"
        exit 0
    fi
    
    echo ""
    echo -e "${BLUE}Updating files...${NC}"
    
    # Update all version references
    
    # 1. Go version package (hardcoded fallback version)
    update_file "internal/version/version.go" "$current_version" "$new_version" "Version = \"${current_version}\"" || true
    
    # 2. npm package
    update_file "npm/azath/package.json" "$current_version" "$new_version" "\"version\": \"${current_version}\"" || true
    
    # 3. Scoop manifest
    update_file "scoop/azath.json" "$current_version" "$new_version" "\"version\": \"${current_version}\"" || true
    
    # 4. Homebrew formula
    update_file "homebrew-azath/Formula/azath.rb" "$current_version" "$new_version" "version \"${current_version}\"" || true
    
    # 5. Update URLs in Homebrew formula with version
    if [ -f "homebrew-azath/Formula/azath.rb" ]; then
        # Update version in URLs (from v0.3.0 to v0.4.0)
        if [[ "$OSTYPE" == "darwin"* ]]; then
            sed -i '' "s|/v${current_version}/|/v${new_version}/|g" "homebrew-azath/Formula/azath.rb"
        else
            sed -i "s|/v${current_version}/|/v${new_version}/|g" "homebrew-azath/Formula/azath.rb"
        fi
        echo -e "  ${GREEN}✓${NC} Updated Homebrew URLs"
    fi
    
    # 6. Update URLs in Scoop manifest
    if [ -f "scoop/azath.json" ]; then
        if [[ "$OSTYPE" == "darwin"* ]]; then
            sed -i '' "s|_${current_version}_|_${new_version}_|g" "scoop/azath.json"
            sed -i '' "s|v${current_version}|v${new_version}|g" "scoop/azath.json"
        else
            sed -i "s|_${current_version}_|_${new_version}_|g" "scoop/azath.json"
            sed -i "s|v${current_version}|v${new_version}|g" "scoop/azath.json"
        fi
        echo -e "  ${GREEN}✓${NC} Updated Scoop URLs"
    fi
    
    echo ""
    echo -e "${BLUE}Git operations...${NC}"
    
    # Check if we're in a git repository
    if [ -d ".git" ]; then
        # Stage changes
        git add -A
        
        # Create commit
        git commit -m "chore(release): bump version to v${new_version}"
        echo -e "  ${GREEN}✓${NC} Created commit"
        
        # Create tag if requested
        if [ "$create_tag" = "true" ]; then
            git tag -a "v${new_version}" -m "Release v${new_version}"
            echo -e "  ${GREEN}✓${NC} Created tag v${new_version}"
            echo ""
            echo -e "${GREEN}Version bumped to v${new_version}!${NC}"
            echo ""
            echo "To push the changes and trigger the release:"
            echo "  git push && git push --tags"
        else
            echo ""
            echo -e "${GREEN}Version bumped to v${new_version}!${NC}"
            echo ""
            echo "To create a tag and trigger the release:"
            echo "  git tag -a v${new_version} -m \"Release v${new_version}\""
            echo "  git push && git push --tags"
        fi
    else
        echo -e "  ${YELLOW}⚠${NC} Not a git repository, skipping git operations"
        echo ""
        echo -e "${GREEN}Version files updated to v${new_version}!${NC}"
    fi
    
    echo ""
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
}

# Show help
show_help() {
    cat << 'EOF'
Azath Version Bump Script

Usage:
  ./scripts/bump-version.sh <type> [options]

Types:
  patch       Bump patch version (0.3.0 -> 0.3.1)
  minor       Bump minor version (0.3.0 -> 0.4.0)
  major       Bump major version (0.3.0 -> 1.0.0)
  X.Y.Z       Set specific version (e.g., 1.2.3)

Options:
  --tag, -t   Create a git tag after bumping
  --help, -h  Show this help message

Examples:
  ./scripts/bump-version.sh patch
  ./scripts/bump-version.sh minor --tag
  ./scripts/bump-version.sh 1.0.0

EOF
}

# Parse arguments
CREATE_TAG=false
BUMP_TYPE="patch"

for arg in "$@"; do
    case $arg in
        --tag|-t)
            CREATE_TAG=true
            shift
            ;;
        --help|-h)
            show_help
            exit 0
            ;;
        *)
            BUMP_TYPE="$arg"
            shift
            ;;
    esac
done

# Run main function
main "$BUMP_TYPE" "$CREATE_TAG"
