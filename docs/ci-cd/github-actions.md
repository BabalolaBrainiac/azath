---
description: Integrate Azath with GitHub Actions for automated secret scanning in your CI/CD pipeline.
keywords: github actions secret scanner, azath github actions, ci cd security, automated secret detection
---

# GitHub Actions Integration

Integrate Azath into your GitHub Actions workflows for automated secret scanning on every push and pull request.

## Quick Start

Create `.github/workflows/secrets.yml`:

```yaml
name: Secret Scan

on:
  push:
    branches: [main, master]
  pull_request:
    branches: [main, master]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
        
      - name: Scan for secrets
        run: azath scan-all --strict
```

## Official Action

### Basic Usage

```yaml
- name: Install Azath
  uses: azathsh/azath-action@v1
  with:
    version: latest
```

### With Cloud Sync (Pro/Enterprise)

```yaml
- name: Scan with Cloud Sync
  uses: azathsh/azath-action@v1
  with:
    api-key: ${{ secrets.AZATH_API_KEY }}
    project-id: ${{ github.repository }}
```

## Manual Installation

If you prefer not to use the official action:

```yaml
- name: Install Azath
  run: |
    curl -sSL https://azath.sh/install.sh | sh
    echo "$HOME/.local/bin" >> $GITHUB_PATH

- name: Run scan
  run: azath scan-all
```

## Complete Workflow Examples

### Basic Security Scan

```yaml
# .github/workflows/security.yml
name: Security

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]
  schedule:
    - cron: '0 0 * * 0'  # Weekly

jobs:
  secret-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # Full history for better scanning
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Scan repository
        run: azath scan-all --summary
```

### With Staged Files Check

```yaml
name: Pre-Commit Check

on: [push, pull_request]

jobs:
  check-staged:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Check for secrets
        run: |
          git add .
          azath scan || exit 1
```

### Monorepo Setup

```yaml
name: Monorepo Security

on: [push, pull_request]

jobs:
  scan-changed:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Get changed files
        id: changed
        run: |
          echo "files=$(git diff --name-only HEAD^ HEAD | tr '\n' ',')" >> $GITHUB_OUTPUT
      
      - name: Scan changed files
        run: azath check ${{ steps.changed.outputs.files }}
```

### Enterprise with Policy Enforcement

```yaml
name: Enterprise Security

on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
        with:
          api-key: ${{ secrets.AZATH_API_KEY }}
      
      - name: Login to Azath
        run: azath login
      
      - name: Scan and push results
        run: azath scan-all --strict --push
        env:
          AZATH_PROJECT_ID: ${{ github.repository }}
      
      - name: Check policy compliance
        run: azath policy check
```

## Configuration

### Using .azath.yml

Commit `.azath.yml` to your repository:

```yaml
# .azath.yml
ignore:
  - "**/test/**"
  - "**/*_test.go"

allowlist:
  - "sk-example-key"
```

### Environment Variables

```yaml
- name: Scan with custom config
  run: azath scan-all
  env:
    AZATH_CONFIG: ./ci/azath.yml
    AZATH_OUTPUT_FORMAT: json
```

## Advanced Patterns

### Scan on Specific File Changes

```yaml
name: Config Security

on:
  push:
    paths:
      - 'config/**'
      - '.env*'
      - '**/secrets.*'
  pull_request:
    paths:
      - 'config/**'
      - '.env*'

jobs:
  scan-config:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Scan configuration files
        run: |
          azath check config/
          azath check .env.example || true
```

### Multi-OS Testing

```yaml
name: Cross-Platform Scan

on: [push, pull_request]

strategy:
  matrix:
    os: [ubuntu-latest, windows-latest, macos-latest]

runs-on: ${{ matrix.os }}

steps:
  - uses: actions/checkout@v4
  
  - name: Install Azath
    uses: azathsh/azath-action@v1
  
  - name: Run scan
    run: azath scan-all --summary
```

### With SARIF Output

```yaml
name: Security with SARIF

on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Scan with SARIF output
        run: azath scan-all --format sarif --output results.sarif
      
      - name: Upload SARIF
        uses: github/codeql-action/upload-sarif@v2
        with:
          sarif_file: results.sarif
```

## Security Best Practices

### 1. Fail on Secrets

Always fail the workflow when secrets are found:

```yaml
- name: Scan
  run: azath scan-all --strict
```

### 2. Use Least Privilege

```yaml
permissions:
  contents: read
  security-events: write  # For SARIF upload only
```

### 3. Scan Before Merge

Require the scan to pass before merging:

```yaml
# In branch protection rules
# Settings -> Branches -> Add rule
# Require status checks: secret-scan
```

### 4. Regular Scheduled Scans

```yaml
on:
  schedule:
    - cron: '0 0 * * 0'  # Weekly
```

## Troubleshooting

### Workflow Fails on Secrets

This is expected behavior. Fix the secrets or add to allowlist:

```yaml
# .azath.yml
allowlist:
  - "your-test-key"
```

### Slow Scans

Add ignores for large directories:

```yaml
# .azath.yml
ignore:
  - "**/node_modules/**"
  - "**/vendor/**"
  - "**/dist/**"
```

### Permission Denied

Ensure correct permissions:

```yaml
- name: Fix permissions
  run: chmod +x $HOME/.local/bin/azath
```

## Complete Example Repository

```
.
├── .github/
│   └── workflows/
│       ├── secrets.yml          # Main security workflow
│       ├── secrets-pr.yml       # PR-specific checks
│       └── secrets-scheduled.yml # Weekly deep scan
├── .azath.yml                   # Repository configuration
└── README.md
```

## See Also

- [GitLab CI Integration](gitlab-ci.md)
- [Configuration Reference](../configuration.md)
- [Troubleshooting Guide](../troubleshooting.md)
