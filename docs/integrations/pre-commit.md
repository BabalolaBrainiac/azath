---
description: Use Azath with the pre-commit framework for cross-language git hooks.
keywords: pre-commit azath, pre-commit framework, git hooks secret scanner, pre-commit integration
---

# Pre-commit Framework Integration

Use Azath with the [pre-commit](https://pre-commit.com/) framework for managing git hooks across multiple languages and tools.

## Why Use Pre-commit Framework?

While Azath's built-in `azath init` is sufficient for most projects, the pre-commit framework offers:

- Multi-language hook support
- Automatic hook updates
- Consistent configuration across team
- Integration with other tools (linters, formatters)

## Installation

### 1. Install Pre-commit

```bash
pip install pre-commit
# or
brew install pre-commit
```

### 2. Create `.pre-commit-config.yaml`

Add Azath to your pre-commit configuration:

```yaml
repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
```

### 3. Install Hooks

```bash
pre-commit install
```

## Configuration Options

### Basic Scan

```yaml
repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
        stages: [commit]
```

### Scan with Arguments

```yaml
repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
        args: ['--strict']
```

### Multiple Azath Hooks

```yaml
repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      # Pre-commit scan
      - id: azath-scan
        stages: [commit]
      
      # Pre-push deep scan
      - id: azath-scan-all
        stages: [push]
        args: ['--summary']
```

## Available Hooks

| Hook ID | Description |
|---------|-------------|
| `azath-scan` | Scan staged files (pre-commit) |
| `azath-scan-all` | Deep scan entire repo |
| `azath-check` | Check specific files |

## Complete Example

```yaml
# .pre-commit-config.yaml
repos:
  # General hooks
  - repo: https://github.com/pre-commit/pre-commit-hooks
    rev: v4.5.0
    hooks:
      - id: trailing-whitespace
      - id: end-of-file-fixer
      - id: check-yaml
      - id: check-added-large-files

  # Language-specific hooks
  - repo: https://github.com/psf/black
    rev: 23.12.0
    hooks:
      - id: black

  # Azath secret scanning
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
        stages: [commit]
```

## Manual Run

Test pre-commit hooks without committing:

```bash
# Run all hooks on all files
pre-commit run --all-files

# Run only Azath
pre-commit run azath-scan

# Run on specific files
pre-commit run azath-scan --files src/config.js
```

## CI Integration

Add to your CI pipeline:

```yaml
# .github/workflows/pre-commit.yml
name: pre-commit

on:
  pull_request:
  push:
    branches: [main]

jobs:
  pre-commit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-python@v5
      - uses: pre-commit/action@v3.0.0
```

## Migration from Azath Init

If you're currently using `azath init`:

1. Keep the hook for now:
   ```bash
   # Backup existing hook
   cp .git/hooks/pre-commit .git/hooks/pre-commit.backup
   ```

2. Set up pre-commit framework

3. Test thoroughly

4. Remove Azath's hook:
   ```bash
   rm .git/hooks/pre-commit
   mv .git/hooks/pre-commit.backup .git/hooks/pre-commit
   # Or remove entirely if only using pre-commit framework
   ```

## Troubleshooting

### Hook Not Found

```bash
# Update hooks
pre-commit autoupdate

# Clean and reinstall
pre-commit clean
pre-commit install
```

### Azath Not Found

Ensure Azath is in your PATH before running pre-commit:

```yaml
- repo: local
  hooks:
    - id: azath-scan
      name: Azath Secret Scan
      entry: /usr/local/bin/azath scan
      language: system
      pass_filenames: false
```

### Slow Scans

```yaml
- id: azath-scan
  args: ['--summary']
```

## Comparison

| Feature | `azath init` | Pre-commit Framework |
|---------|--------------|---------------------|
| Setup | One command | Config file + install |
| Updates | Manual | Automatic |
| Multi-language | No | Yes |
| CI Integration | Separate | Built-in |
| Team Consistency | Good | Excellent |

## See Also

- [Pre-commit documentation](https://pre-commit.com/)
- [Azath init command](../commands/init.md)
