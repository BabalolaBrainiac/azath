#!/bin/sh
set -e

# Azat\h Secret Scanner - GitHub Actions Entrypoint
# Usage: entrypoint.sh <scan-path> <fail-on-secrets> <severity-threshold> <output-format> <output-file> <ignore-patterns> <config-file> <api-token> <upload-to-cloud> <project-id>

SCAN_PATH="${1:-.}"
FAIL_ON_SECRETS="${2:-true}"
SEVERITY_THRESHOLD="${3:-medium}"
OUTPUT_FORMAT="${4:-sarif}"
OUTPUT_FILE="${5:-azath-results.sarif}"
IGNORE_PATTERNS="${6:-}"
CONFIG_FILE="${7:-}"
API_TOKEN="${8:-}"
UPLOAD_TO_CLOUD="${9:-false}"
PROJECT_ID="${10:-}"

# Colors for output (if supported)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo ""
echo "🏰 Azat\h Secret Scanner"
echo "════════════════════════════════════════════════════════════"
echo ""

# Verify azath is installed
if ! command -v azath >/dev/null 2>&1; then
    echo "❌ Error: azath not found"
    exit 1
fi

AZATH_VERSION=$(azath version 2>/dev/null | head -n1)
echo "📦 Scanner: $AZATH_VERSION"
echo "📁 Scan path: $SCAN_PATH"
echo "🎯 Severity threshold: $SEVERITY_THRESHOLD"
echo "📊 Output format: $OUTPUT_FORMAT"
echo ""

# Build scan arguments
SCAN_ARGS=""

# Add ignore patterns if provided
if [ -n "$IGNORE_PATTERNS" ]; then
    SCAN_ARGS="$SCAN_ARGS --ignore $IGNORE_PATTERNS"
fi

# Add config file if provided
if [ -n "$CONFIG_FILE" ] && [ -f "$CONFIG_FILE" ]; then
    SCAN_ARGS="$SCAN_ARGS --config $CONFIG_FILE"
fi

# Add output format
if [ "$OUTPUT_FORMAT" != "default" ]; then
    SCAN_ARGS="$SCAN_ARGS --format $OUTPUT_FORMAT"
fi

# Login to cloud if token provided
if [ -n "$API_TOKEN" ]; then
    echo "🔐 Authenticating with Azat\h Cloud..."
    if azath login --token "$API_TOKEN" 2>/dev/null; then
        echo "✅ Authenticated successfully"
    else
        echo "⚠️  Warning: Cloud authentication failed"
    fi
    echo ""
fi

# Run the scan
echo "🔍 Scanning for secrets..."
echo ""

SCAN_EXIT_CODE=0

# Determine scan command based on output format
if [ "$OUTPUT_FORMAT" = "sarif" ] || [ "$OUTPUT_FORMAT" = "json" ]; then
    # Machine-readable format - output to file
    azath scan-all "$SCAN_PATH" $SCAN_ARGS --strict > "$OUTPUT_FILE" 2>&1 || SCAN_EXIT_CODE=$?
else
    # Human-readable format - output to console
    azath scan-all "$SCAN_PATH" $SCAN_ARGS --strict || SCAN_EXIT_CODE=$?
fi

# Count findings (parse from output if SARIF/JSON)
SECRETS_FOUND=0
if [ "$OUTPUT_FORMAT" = "sarif" ] && [ -f "$OUTPUT_FILE" ]; then
    # Parse SARIF to count results
    if command -v jq >/dev/null 2>&1; then
        SECRETS_FOUND=$(jq '[.runs[].results // []] | add | length' "$OUTPUT_FILE" 2>/dev/null || echo "0")
    fi
elif [ "$OUTPUT_FORMAT" = "json" ] && [ -f "$OUTPUT_FILE" ]; then
    # Parse JSON output
    if command -v jq >/dev/null 2>&1; then
        SECRETS_FOUND=$(jq '.summary.total_issues // 0' "$OUTPUT_FILE" 2>/dev/null || echo "0")
    fi
fi

# Upload to cloud if requested
if [ "$UPLOAD_TO_CLOUD" = "true" ] && [ -n "$API_TOKEN" ] && [ -n "$PROJECT_ID" ]; then
    echo ""
    echo "☁️  Uploading findings to Azat\h Cloud..."
    
    # Prepare scan metadata
    REPO_NAME="${GITHUB_REPOSITORY:-unknown}"
    BRANCH="${GITHUB_REF_NAME:-main}"
    COMMIT_SHA="${GITHUB_SHA:-unknown}"
    
    # Upload using azath push command
    if azath push --project "$PROJECT_ID" --file "$OUTPUT_FILE" 2>/dev/null; then
        echo "✅ Findings uploaded successfully"
        DASHBOARD_URL="https://dashboard.azath.sh/projects/$PROJECT_ID"
        echo "📊 View report: $DASHBOARD_URL"
        echo "report-url=$DASHBOARD_URL" >> "$GITHUB_OUTPUT"
    else
        echo "⚠️  Warning: Failed to upload findings to cloud"
    fi
fi

# Output results
echo ""
echo "════════════════════════════════════════════════════════════"
echo "📊 Scan Results"
echo "════════════════════════════════════════════════════════════"

if [ "$SCAN_EXIT_CODE" -eq 0 ]; then
    echo ""
    echo -e "${GREEN}✅ No secrets detected!${NC}"
    echo ""
    echo "secrets-found=0" >> "$GITHUB_OUTPUT"
    echo "scan-status=passed" >> "$GITHUB_OUTPUT"
else
    echo ""
    echo -e "${RED}🚨 Secrets detected!${NC}"
    if [ "$SECRETS_FOUND" -gt 0 ]; then
        echo "   Found $SECRETS_FOUND potential secret(s)"
    fi
    echo ""
    echo "secrets-found=$SECRETS_FOUND" >> "$GITHUB_OUTPUT"
    echo "scan-status=failed" >> "$GITHUB_OUTPUT"
fi

# Set output file path for SARIF upload
echo "output-file=$OUTPUT_FILE" >> "$GITHUB_OUTPUT"

# Determine final exit code
if [ "$FAIL_ON_SECRETS" = "true" ] && [ "$SCAN_EXIT_CODE" -ne 0 ]; then
    echo ""
    echo "❌ Failing workflow due to detected secrets"
    echo "   (Set fail-on-secrets: false to allow the workflow to pass)"
    exit 1
fi

echo ""
echo "✅ Scan complete"
exit 0
