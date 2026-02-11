# Homebrew Tap for Azath

🏰 [Azath](https://azath.sh) - Protect your secrets from leaking into git

This is the official Homebrew tap for Azath, a pre-commit secret scanner that protects your API keys, tokens, and credentials from accidentally being committed to git.

## Installation

### Quick Install

```bash
brew tap azathsh/azath
brew install azath
```

### Upgrade

```bash
brew update
brew upgrade azath
```

### Uninstall

```bash
brew uninstall azath
brew untap azathsh/azath
```

## Features

- 🔍 **40+ Secret Patterns** - Detects API keys, tokens, passwords, and more
- ⚡ **High Performance** - Parallel scanning with entropy detection
- 🔧 **Git Integration** - Pre-commit hooks to catch secrets before commit
- 👁️ **Watch Mode** - Real-time file monitoring for AI coding assistants
- 🐳 **Docker Support** - Run in containers without local installation
- 🔒 **Security First** - All releases signed with Cosign

## Quick Start

```bash
# Install git hooks in your repository
azath init

# Scan for existing secrets
azath scan-all .

# Watch for changes in real-time
azath watch

# Get help
azath --help
```

## Available Platforms

| Platform | Architecture | Status |
|----------|-------------|--------|
| macOS    | Intel (amd64) | ✅ Supported |
| macOS    | Apple Silicon (arm64) | ✅ Supported |
| Linux    | x86_64 (amd64) | ✅ Supported |
| Linux    | ARM64 | ✅ Supported |

## Documentation

For full documentation, visit: https://azath.sh/docs

## Other Installation Methods

- **Scoop (Windows)**: `scoop bucket add azath https://github.com/azathsh/scoop-azath && scoop install azath`
- **npm**: `npm install -g azath`
- **Docker**: `docker run --rm -v $(pwd):/code azathsh/azath:latest scan-all /code`
- **Direct Install**: `curl -sSL https://azath.sh/install.sh | sh`

## Development

This tap is automatically updated via GoReleaser when a new release is published.

## License

MIT License - see [LICENSE](https://github.com/azathsh/azath/blob/main/LICENSE) for details.

## Support

- 🐛 [Issue Tracker](https://github.com/azathsh/azath/issues)
- 💬 [Discussions](https://github.com/azathsh/azath/discussions)
- 📧 [Security Issues](mailto:security@azath.sh)
