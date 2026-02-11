---
description: Get started with Azath in 5 minutes. Learn to install, configure, and run your first secret scan.
keywords: azath getting started, secret scanner tutorial, api key detection setup, prevent secrets in git, pre-commit hook setup
---

# Getting Started with Azath

Welcome to Azath! This guide will take you from zero to fully protected in under 5 minutes.

## What You'll Learn

- ✅ Install Azath on your system
- ✅ Run your first secret scan
- ✅ Set up automatic git hook protection
- ✅ Configure Azath for your project

---

## Prerequisites

Before you begin, ensure you have:

- A Unix-like environment (macOS, Linux, or WSL on Windows)
- Git installed (for hook integration)
- A project to scan

---

## Step 1: Install Azath

### macOS (Homebrew)

```bash
brew tap azathsh/tap
brew install azath
```

### Linux (curl)

```bash
curl -sSL https://azath.sh/install.sh | sh
```

### Go Install

```bash
go install github.com/azathsh/azath/cmd/azath@latest
```

### Verify Installation

```bash
azath version
```

Expected output:
```
Azath v0.3.0
https://azath.sh
```

**[See all installation methods →](installation.md)**

---

## Step 2: Navigate to Your Project

```bash
cd /path/to/your/project
```

Make sure this is a git repository:

```bash
git status
```

If you haven't initialized git yet:

```bash
git init
```

---

## Step 3: Initialize Git Hooks

This installs the pre-commit hook that scans for secrets before every commit:

```bash
azath init
```

Expected output:
```
🏰 Azath initialized successfully!

   Pre-commit hook installed at:
   .git/hooks/pre-commit

   Your secrets are now protected. Every commit will be
   scanned for API keys, tokens, and credentials.

   Commands:
     azath scan        Manually scan staged files
     azath scan --force  Bypass protection (not recommended)
```

---

## Step 4: Run Your First Scan

### Option A: Scan Staged Files

If you have files staged for commit:

```bash
git add config.json
azath scan
```

### Option B: Deep Scan Your Repository

To scan your entire project:

```bash
azath scan-all
```

### Option C: Check a Specific File

```bash
azath check config/database.yml
```

---

## Step 5: Understanding the Output

### ✅ Clean Scan

```
  ╭─────────────────────────────────────────╮
  │  ✓  No secrets detected                 │
  ╰─────────────────────────────────────────╯

  156 files scanned  •  All safe  •  24ms
```

### 🚨 Secrets Found

```
  ╭─────────────────────────────────────────╮
  │  🔒  AZATH  Secret Scanner             │
  ╰─────────────────────────────────────────╯

  🚨 Secrets Detected:

  📄 .env.production
  ────────────────────────────────────────────────────────────
    Stripe API Key           sk_l...wxyz:8
    GitHub Token             ghp_...7890:11

  ════════════════════════════════════════════════════════════
  📊 Summary: 2 finding(s) in 1 file(s)
     Categories: API Keys(2)
```

**What to do:**
1. Move secrets to environment variables
2. Use a secrets manager (Vault, AWS Secrets Manager, etc.)
3. Rotate any exposed credentials immediately

---

## Step 6: Basic Configuration (Optional)

Create a `.azath.yml` file in your project root:

```yaml
# Ignore test files and directories
ignore:
  - "**/test/**"
  - "**/*_test.go"
  - "**/testdata/**"
  - "**/fixtures/**"

# Allow example keys used in documentation
allowlist:
  - "sk-example-key-for-documentation"
  - "AKIAIOSFODNN7EXAMPLE"
```

**[See configuration reference →](configuration.md)**

---

## Step 7: Real-Time Protection (Optional)

For continuous protection during development:

```bash
# Watch current directory
azath watch

# Watch specific directory with verbose output
azath watch ./src --verbose

# Watch only config files (lower CPU usage)
azath watch --config-only
```

---

## Next Steps

### 🎓 Learn More
- **[Configuration Guide](configuration.md)** — Master `.azath.yml` options
- **[Command Reference](commands/)** — Explore all commands
- **[Pattern Reference](patterns.md)** — See all detection patterns

### 🔧 Integrate
- **[CI/CD Integration](ci-cd/)** — Add Azath to your pipelines
- **[Claude Desktop](integrations/claude-desktop.md)** — AI assistant integration
- **[pre-commit](integrations/pre-commit.md)** — Framework integration

### 📖 Tutorials
- **[Secure Next.js App](tutorials/secure-nextjs-app.md)**
- **[Python Project Setup](tutorials/python-project-setup.md)**
- **[Go Project Setup](tutorials/go-project-setup.md)**
- **[Monorepo Setup](tutorials/monorepo-setup.md)**

---

## Common First-Time Issues

### "command not found: azath"

Make sure the binary is in your PATH:

```bash
# If installed via install.sh
export PATH="$HOME/.local/bin:$PATH"

# Or for system-wide
export PATH="/usr/local/bin:$PATH"
```

### "not a git repository"

Azath's `init` command requires a git repository:

```bash
git init
azath init
```

### Too many false positives?

Add patterns to your allowlist:

```yaml
allowlist:
  - "your-test-api-key"
  - "example_.*"
```

**[See troubleshooting guide →](troubleshooting.md)**

---

## Quick Command Cheat Sheet

| Command | Description |
|---------|-------------|
| `azath init` | Install git hooks |
| `azath scan` | Scan staged files |
| `azath scan --force` | Scan and bypass (not recommended) |
| `azath scan-all` | Deep scan current directory |
| `azath scan-all ./src` | Scan specific directory |
| `azath check file.js` | Check single file |
| `azath watch` | Real-time monitoring |
| `azath version` | Show version |

---

## Getting Help

- **Documentation**: [azath.sh/docs](https://azath.sh/docs)
- **GitHub Issues**: [github.com/azathsh/azath/issues](https://github.com/azathsh/azath/issues)
- **Discord**: [discord.gg/azath](https://discord.gg/azath)
- **Email**: support@azath.sh

---

*Welcome to the world of secret-free commits! 🏰*
