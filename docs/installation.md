---
description: Install Azath on macOS, Linux, Windows, and CI/CD environments. Multiple installation methods supported.
keywords: install azath, azath setup, secret scanner install, pre-commit hook installation, azath macos, azath linux, azath windows
---

# Installation Guide

Azath supports multiple installation methods across all major platforms. Choose the one that works best for your environment.

---

## macOS

### Homebrew (Recommended)

```bash
# Add the tap
brew tap azathsh/tap

# Install Azath
brew install azath

# Verify installation
azath version
```

To upgrade:
```bash
brew upgrade azath
```

### MacPorts

```bash
sudo port install azath
```

### Binary Download

```bash
# Download the latest release
curl -LO https://github.com/azathsh/azath/releases/latest/download/azath_Darwin_arm64.tar.gz

# Extract
tar -xzf azath_Darwin_arm64.tar.gz

# Move to PATH
sudo mv azath /usr/local/bin/

# Verify
azath version
```

### npm (via npx)

```bash
npx azath@latest version
```

### Docker

```bash
docker run --rm -v $(pwd):/scan azathsh/azath:latest scan-all /scan
```

---

## Linux

### Homebrew

```bash
# Install Homebrew if you haven't
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install Azath
brew tap azathsh/tap
brew install azath
```

### Install Script (Recommended)

```bash
curl -sSL https://azath.sh/install.sh | sh
```

This installs to `~/.local/bin/azath`. Add to your PATH:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Package Managers

#### Debian/Ubuntu (APT)

```bash
# Add repository
curl -fsSL https://azath.sh/gpg.key | sudo gpg --dearmor -o /usr/share/keyrings/azath.gpg
echo "deb [signed-by=/usr/share/keyrings/azath.gpg] https://azath.sh/deb stable main" | sudo tee /etc/apt/sources.list.d/azath.list

# Install
sudo apt update
sudo apt install azath
```

#### RHEL/CentOS/Fedora (DNF/YUM)

```bash
# Add repository
sudo tee /etc/yum.repos.d/azath.repo <<EOF
[azath]
name=Azath Repository
baseurl=https://azath.sh/rpm
enabled=1
gpgcheck=1
gpgkey=https://azath.sh/gpg.key
EOF

# Install
sudo dnf install azath
```

#### Alpine Linux

```bash
apk add --repository https://azath.sh/alpine azath
```

#### Arch Linux (AUR)

```bash
yay -S azath
# or
paru -S azath
```

### Binary Download

```bash
# Detect architecture
ARCH=$(uname -m)
case $ARCH in
    x86_64) ARCH="amd64" ;;
    aarch64) ARCH="arm64" ;;
esac

# Download
curl -LO https://github.com/azathsh/azath/releases/latest/download/azath_Linux_${ARCH}.tar.gz

# Extract and install
tar -xzf azath_Linux_${ARCH}.tar.gz
sudo mv azath /usr/local/bin/

# Verify
azath version
```

### Go Install

Requires Go 1.21 or later:

```bash
go install github.com/azathsh/azath/cmd/azath@latest
```

The binary will be in `$GOPATH/bin` or `$HOME/go/bin`.

### Snap

```bash
sudo snap install azath
```

### npm

```bash
npm install -g azath
```

### Docker

```bash
# Pull image
docker pull azathsh/azath:latest

# Run scan
docker run --rm -v $(pwd):/scan azathsh/azath:latest scan-all /scan

# Create alias
alias azath='docker run --rm -v $(pwd):/scan azathsh/azath:latest'
```

---

## Windows

### Scoop (Recommended)

```powershell
# Add bucket
scoop bucket add azath https://github.com/azathsh/scoop-azath

# Install
scoop install azath

# Update
scoop update azath
```

### Chocolatey

```powershell
choco install azath
```

### Winget

```powershell
winget install Azath.Azath
```

### PowerShell Script

```powershell
# Download and install
Invoke-WebRequest -Uri https://azath.sh/install.ps1 -OutFile install.ps1
.\install.ps1
```

### Binary Download

```powershell
# Download
Invoke-WebRequest -Uri https://github.com/azathsh/azath/releases/latest/download/azath_Windows_x86_64.zip -OutFile azath.zip

# Extract
Expand-Archive -Path azath.zip -DestinationPath C:\Tools\Azath

# Add to PATH
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";C:\Tools\Azath", "User")

# Verify
azath version
```

### npm

```powershell
npm install -g azath
```

### Docker

```powershell
docker run --rm -v ${PWD}:/scan azathsh/azath:latest scan-all /scan
```

### WSL (Windows Subsystem for Linux)

Follow the [Linux installation instructions](#linux) within your WSL distribution.

---

## CI/CD Installation

### GitHub Actions

```yaml
- name: Install Azath
  uses: azathsh/azath-action@v1
  with:
    version: latest

- name: Scan for secrets
  run: azath scan-all
```

### GitLab CI

```yaml
test:secrets:
  image: azathsh/azath:latest
  script:
    - azath scan-all
```

### CircleCI

```yaml
jobs:
  secret-scan:
    docker:
      - image: azathsh/azath:latest
    steps:
      - checkout
      - run: azath scan-all
```

### Jenkins

```groovy
pipeline {
    agent {
        docker { image 'azathsh/azath:latest' }
    }
    stages {
        stage('Secret Scan') {
            steps {
                sh 'azath scan-all'
            }
        }
    }
}
```

### Azure DevOps

```yaml
steps:
- task: Docker@2
  inputs:
    command: 'run'
    arguments: '--rm -v $(Build.SourcesDirectory):/scan azathsh/azath:latest scan-all /scan'
```

### Travis CI

```yaml
services:
  - docker

script:
  - docker run --rm -v $(pwd):/scan azathsh/azath:latest scan-all /scan
```

---

## Verification

After installation, verify Azath is working:

```bash
# Check version
azath version

# Expected output:
# Azath v0.3.0
# https://azath.sh

# Test with a scan
azath scan-all --help
```

---

## Post-Installation Steps

### 1. Shell Completion (Optional)

#### Bash

```bash
# Add to ~/.bashrc
echo 'source <(azath completion bash)' >> ~/.bashrc
```

#### Zsh

```bash
# Add to ~/.zshrc
echo 'source <(azath completion zsh)' >> ~/.zshrc
```

#### Fish

```bash
azath completion fish > ~/.config/fish/completions/azath.fish
```

### 2. Update Check

Enable automatic update notifications:

```bash
azath config set check_updates true
```

### 3. First Repository Setup

```bash
cd your-repo
azath init
```

---

## Uninstallation

### Homebrew

```bash
brew uninstall azath
brew untap azathsh/tap
```

### APT

```bash
sudo apt remove azath
sudo rm /etc/apt/sources.list.d/azath.list
```

### DNF/YUM

```bash
sudo dnf remove azath
sudo rm /etc/yum.repos.d/azath.repo
```

### Manual

```bash
rm /usr/local/bin/azath
rm -rf ~/.config/azath
```

---

## Troubleshooting Installation

### "Permission denied" on macOS

If you get a security warning on macOS:

1. Go to **System Preferences** → **Security & Privacy**
2. Click **Open Anyway** at the bottom
3. Or run: `xattr -dr com.apple.quarantine /path/to/azath`

### "command not found" after installation

Ensure the installation directory is in your PATH:

```bash
# Check where azath is installed
which azath

# If not found, add to PATH
export PATH="$HOME/.local/bin:$PATH"  # Linux/macOS
```

### Go install fails with "no required module provides package"

Make sure you have Go 1.21 or later:

```bash
go version

# Update if needed
go install golang.org/dl/go1.21@latest
go1.21 download
```

### Docker permission denied

Add your user to the docker group:

```bash
sudo usermod -aG docker $USER
# Log out and back in
```

---

## Next Steps

- **[Getting Started Guide](getting-started.md)** — Your first scan
- **[Configuration Reference](configuration.md)** — Customize Azath
- **[CI/CD Integration](ci-cd/)** — Add to your pipelines
