# Installation Guide

Complete installation guide for Azath across all supported platforms.

## Quick Start

Choose your platform:

| Platform | Recommended Method |
|----------|-------------------|
| macOS | [Homebrew](#homebrew) |
| Linux | [Homebrew](#homebrew) or [Direct Install](#direct-install) |
| Windows | [Scoop](#scoop) or [npm](#npm) |
| Any | [npm](#npm) or [Docker](#docker) |

---

## Homebrew (macOS & Linux)

### Install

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

---

## Scoop (Windows)

### Install

```powershell
scoop bucket add azath https://github.com/azathsh/scoop-azath
scoop install azath
```

### Upgrade

```powershell
scoop update
scoop update azath
```

### Uninstall

```powershell
scoop uninstall azath
scoop bucket rm azath
```

---

## npm (Cross-Platform)

### Install

```bash
npm install -g azath
```

### Upgrade

```bash
npm update -g azath
```

### Uninstall

```bash
npm uninstall -g azath
```

---

## Docker

### Pull Image

```bash
docker pull azathsh/azath:latest
```

### Run

```bash
# Scan current directory
docker run --rm -v $(pwd):/code azathsh/azath:latest scan-all /code

# Interactive watch mode
docker run --rm -it -v $(pwd):/code azathsh/azath:latest watch /code
```

### With Docker Compose

```yaml
version: '3.8'
services:
  azath:
    image: azathsh/azath:latest
    volumes:
      - .:/code:ro
    command: ["scan-all", "/code"]
```

```bash
docker-compose run --rm azath
```

---

## Direct Install

One-line installer for macOS, Linux, and WSL:

```bash
curl -sSL https://azath.sh/install.sh | sh
```

With options:

```bash
# Install specific version
curl -sSL https://azath.sh/install.sh | sh -s -- --version v0.3.0

# Install to custom directory
curl -sSL https://azath.sh/install.sh | sh -s -- --install-dir ~/bin

# Skip sudo
curl -sSL https://azath.sh/install.sh | sh -s -- --no-sudo

# Dry run (see what would happen)
curl -sSL https://azath.sh/install.sh | sh -s -- --dry-run
```

---

## GitHub Releases

Download pre-built binaries directly from [GitHub Releases](https://github.com/azathsh/azath/releases):

1. Download the appropriate archive for your platform
2. Extract the archive
3. Move the `azath` binary to a directory in your PATH

Example (Linux/macOS):

```bash
# Download (replace X.Y.Z with actual version)
VERSION="0.3.0"
OS="linux"  # or "darwin" for macOS
ARCH="amd64"  # or "arm64" for Apple Silicon

curl -LO "https://github.com/azathsh/azath/releases/download/v${VERSION}/azath_${VERSION}_${OS}_${ARCH}.tar.gz"

# Extract
tar -xzf "azath_${VERSION}_${OS}_${ARCH}.tar.gz"

# Install
sudo mv azath /usr/local/bin/
chmod +x /usr/local/bin/azath
```

---

## Build from Source

### Prerequisites

- Go 1.23.4 or later
- Git

### Build

```bash
# Clone repository
git clone https://github.com/azathsh/azath.git
cd azath

# Build
go build -o azath ./cmd/azath

# Install
sudo mv azath /usr/local/bin/
```

### Build with Version Info

```bash
go build \
  -ldflags "-s -w \
  -X github.com/azathsh/azath/internal/version.Version=0.3.0 \
  -X github.com/azathsh/azath/internal/version.Commit=$(git rev-parse --short HEAD) \
  -X github.com/azathsh/azath/internal/version.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -trimpath \
  -o azath \
  ./cmd/azath
```

---

## Platform Support

| Platform | Architecture | Homebrew | Scoop | npm | Docker | Binary |
|----------|--------------|----------|-------|-----|--------|--------|
| macOS | Intel (amd64) | ✅ | - | ✅ | ✅ | ✅ |
| macOS | Apple Silicon (arm64) | ✅ | - | ✅ | ✅ | ✅ |
| Linux | x86_64 (amd64) | ✅ | - | ✅ | ✅ | ✅ |
| Linux | ARM64 | ✅ | - | ✅ | ✅ | ✅ |
| Linux | ARM v7 | - | - | - | ✅ | ✅ |
| Windows | x86_64 (amd64) | - | ✅ | ✅ | ✅ | ✅ |
| Windows | ARM64 | - | ✅ | - | ✅ | ✅ |

---

## Verification

After installation, verify Azath is working:

```bash
# Check version
azath version

# Show help
azath --help

# Test scan
echo "API_KEY=test123" > /tmp/test.env
azath check /tmp/test.env
rm /tmp/test.env
```

---

## Troubleshooting

### Command not found

If you get `command not found` after installation:

```bash
# Check if binary exists
which azath

# Add to PATH if needed
export PATH="$HOME/.local/bin:$PATH"  # For local installs
export PATH="/usr/local/bin:$PATH"    # For system installs
```

### Permission denied

```bash
# Fix permissions
chmod +x /path/to/azath

# Or use sudo for system-wide installs
sudo mv azath /usr/local/bin/
```

### Outdated version

Make sure you're using the latest version:

```bash
azath version
# Compare with latest release at https://github.com/azathsh/azath/releases
```

### npm install fails

If behind a corporate proxy:

```bash
npm config set proxy http://proxy.company.com:8080
npm config set https-proxy http://proxy.company.com:8080
```

---

## Next Steps

After installation:

1. [Initialize in your repository](https://azath.sh/docs/init)
2. [Scan for existing secrets](https://azath.sh/docs/scanning)
3. [Configure patterns](https://azath.sh/docs/configuration)

---

## Support

- 📚 [Documentation](https://azath.sh/docs)
- 🐛 [Issue Tracker](https://github.com/azathsh/azath/issues)
- 💬 [Discussions](https://github.com/azathsh/azath/discussions)
