#!/bin/sh
# Docker entrypoint script for Azath
# Provides helpful shortcuts and environment setup

set -e

# Show help if no arguments
if [ $# -eq 0 ]; then
    echo "🏰 Azath - Protect your secrets from leaking into git"
    echo ""
    echo "Usage: docker run --rm -v \$(pwd):/code azathsh/azath [command]"
    echo ""
    echo "Commands:"
    echo "  scan-all /code          Deep scan entire directory"
    echo "  check /code/file        Check specific file"
    echo "  watch /code             Watch for changes"
    echo "  init                    Install git hooks (requires git)"
    echo "  version                 Show version"
    echo "  help                    Show this help"
    echo ""
    echo "Examples:"
    echo "  # Scan current directory"
    echo "  docker run --rm -v \$(pwd):/code azathsh/azath scan-all /code"
    echo ""
    echo "  # Scan with specific options"
    echo "  docker run --rm -v \$(pwd):/code azathsh/azath scan-all /code --summary"
    echo ""
    echo "  # Watch mode (interactive)"
    echo "  docker run --rm -it -v \$(pwd):/code azathsh/azath watch /code"
    echo ""
    exit 0
fi

# Execute azath with all provided arguments
exec azath "$@"
