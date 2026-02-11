---
description: Configure Azath for monorepos with multiple packages, shared configuration, and team workflows.
keywords: monorepo secret scanner, azath monorepo, turborepo security, nx security, lerna security
---

# Tutorial: Monorepo Setup

Learn how to configure Azath for monorepos using npm workspaces, pnpm, Yarn, Turborepo, or Nx.

## What You'll Learn

- Shared and per-package Azath configuration
- Efficient scanning strategies
- CI/CD optimization
- Team collaboration

## Supported Monorepo Tools

- npm/yarn/pnpm workspaces
- Turborepo
- Nx
- Lerna
- Rush
- Bazel

## Quick Start

```bash
# Install Azath at root
curl -sSL https://azath.sh/install.sh | sh

# Initialize at root
azath init

# Create root configuration
cat > .azath.yml << 'EOF'
ignore:
  - "**/node_modules/**"
  - "**/dist/**"
  - "**/.turbo/**"
  - "**/.next/**"
  - "**/coverage/**"

allowlist:
  - "test-key"
EOF
```

## Project Structure

```
my-monorepo/
├── .git/
├── .gitignore
├── .azath.yml              # Root config (applies to all)
├── package.json            # Workspace root
├── turbo.json              # Turborepo config
├── packages/
│   ├── ui/
│   │   ├── .azath.yml      # Package-specific overrides
│   │   ├── package.json
│   │   └── src/
│   ├── api/
│   │   ├── package.json
│   │   └── src/
│   └── shared/
│       ├── package.json
│       └── src/
├── apps/
│   ├── web/
│   │   ├── package.json
│   │   └── .env.example
│   └── mobile/
│       └── package.json
└── tools/
    └── scripts/
```

## Configuration Strategies

### 1. Shared Root Configuration

Create `.azath.yml` at the root:

```yaml
# my-monorepo/.azath.yml

# Ignore patterns for all packages
ignore:
  # Dependencies
  - "**/node_modules/**"
  - "**/.pnpm-store/**"
  
  # Build outputs
  - "**/dist/**"
  - "**/build/**"
  - "**/.next/**"
  - "**/.nuxt/**"
  - "**/.output/**"
  - "**/.turbo/**"
  - "**/.cache/**"
  
  # Testing
  - "**/coverage/**"
  - "**/.nyc_output/**"
  - "**/playwright-report/**"
  
  # Common test patterns
  - "**/__tests__/**"
  - "**/*.test.*"
  - "**/*.spec.*"
  - "**/mocks/**"
  - "**/fixtures/**"
  
  # Generated
  - "**/generated/**"
  - "**/*.generated.*"

# Global allowlist
allowlist:
  - "example-key"
  - "test-token"
  - "mock-secret"

# Scan settings
scan:
  max_file_size: 5242880  # 5MB
  workers: 10
```

### 2. Per-Package Configuration

Some packages may need specific rules:

```yaml
# packages/api/.azath.yml

# Merges with root config
ignore:
  # API-specific ignores
  - "**/migrations/**"
  - "**/seeders/**"
  
allowlist:
  # API test keys
  - "api-test-key"
```

### 3. Apps vs Packages

Different rules for applications and libraries:

```yaml
# apps/web/.azath.yml

# Web app ignores
ignore:
  - "public/**"           # Static assets
  - "static/**"
  - "out/**"              # Export output
```

## Tool-Specific Setups

### Turborepo

```json
// turbo.json
{
  "$schema": "https://turbo.build/schema.json",
  "pipeline": {
    "lint": {
      "dependsOn": ["^lint"]
    },
    "scan-secrets": {
      "dependsOn": [],
      "outputs": []
    }
  }
}
```

```json
// package.json (root)
{
  "scripts": {
    "scan": "azath scan-all --summary",
    "scan:watch": "azath watch",
    "scan:ci": "azath scan-all --strict"
  }
}
```

### Nx

```json
// nx.json
{
  "targetDefaults": {
    "scan-secrets": {
      "dependsOn": []
    }
  }
}
```

```javascript
// project.json (in each app/lib)
{
  "targets": {
    "scan-secrets": {
      "executor": "nx:run-commands",
      "options": {
        "command": "azath scan-all {projectRoot}"
      }
    }
  }
}
```

### npm Workspaces

```json
// package.json (root)
{
  "workspaces": [
    "apps/*",
    "packages/*"
  ],
  "scripts": {
    "scan": "azath scan-all",
    "scan:changed": "azath check $(git diff --name-only HEAD~1)"
  }
}
```

## CI/CD Optimization

### GitHub Actions with Turborepo

```yaml
# .github/workflows/security.yml
name: Security

on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      
      - name: Setup Node
        uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'npm'
      
      - name: Install dependencies
        run: npm ci
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      # Option 1: Full scan (nightly)
      - name: Full scan
        if: github.event_name == 'schedule'
        run: azath scan-all --summary
      
      # Option 2: Changed files only (PR)
      - name: Scan changed files
        if: github.event_name == 'pull_request'
        run: |
          changed=$(git diff --name-only origin/main...HEAD | tr '\n' ' ')
          if [ -n "$changed" ]; then
            azath check $changed
          fi
      
      # Option 3: Affected packages (Turborepo)
      - name: Scan affected
        run: npx turbo run scan-secrets --since=origin/main
```

### GitLab CI with pnpm

```yaml
# .gitlab-ci.yml
stages:
  - install
  - security
  - build

variables:
  PNPM_CACHE_DIR: "$CI_PROJECT_DIR/.pnpm-store"

install:
  stage: install
  image: node:20-slim
  script:
    - npm install -g pnpm
    - pnpm install
  cache:
    key: ${CI_COMMIT_REF_SLUG}
    paths:
      - .pnpm-store/
      - node_modules/
      - '**/node_modules/'

secret_scan:
  stage: security
  image: node:20-slim
  before_script:
    - curl -sSL https://azath.sh/install.sh | sh
    - export PATH="$HOME/.local/bin:$PATH"
  script:
    - azath scan-all --summary
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
    - if: $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH
```

## Scanning Strategies

### 1. Full Scan (Nightly/Weekly)

```bash
# Scan everything
azath scan-all --summary
```

### 2. Changed Files (PR)

```bash
# Get changed files
git diff --name-only origin/main...HEAD | xargs azath check
```

### 3. Affected Packages

```bash
# Using Nx
nx affected --target=scan-secrets

# Using Turborepo
turbo run scan-secrets --since=origin/main
```

### 4. Specific Package

```bash
# Scan single package
azath scan-all packages/api
```

## Team Workflows

### Pre-commit Hook

```bash
# Root .git/hooks/pre-commit
#!/bin/sh

# Scan staged files only
azath scan
```

### PR Template

Create `.github/pull_request_template.md`:

```markdown
## Security Checklist

- [ ] No secrets added to code
- [ ] Environment variables used for sensitive data
- [ ] `.env` files are in `.gitignore`
- [ ] Test files use mock data only

## Pre-merge Verification

```bash
# Run from repo root
npm run scan:ci
```
```

## Common Issues

### Slow Scans in Large Monorepos

```yaml
# .azath.yml - Add more ignores
ignore:
  - "**/node_modules/**"
  - "**/dist/**"
  - "**/.turbo/**"
  - "**/.cache/**"
  - "**/coverage/**"
  - "**/*.min.js"
  - "**/*.bundle.js"
```

### False Positives in Test Data

```yaml
# packages/api/.azath.yml
ignore:
  - "**/test/fixtures/**"
  
allowlist:
  - "test-api-key"
```

### Multiple Package Managers

```yaml
# .azath.yml - Ignore all lock files
ignore:
  - "**/package-lock.json"
  - "**/yarn.lock"
  - "**/pnpm-lock.yaml"
  - "**/bun.lockb"
```

## Best Practices

1. **Root config for common patterns** — DRY principle
2. **Package overrides for specifics** — Flexibility
3. **CI full scan + PR changed scan** — Balance speed and coverage
4. **Document exceptions** — Comment why things are ignored
5. **Rotate secrets regularly** — Even in monorepos

## Summary

Your monorepo now has:

- ✅ Hierarchical Azath configuration
- ✅ Tool-specific optimizations
- ✅ Efficient CI/CD scanning
- ✅ Team collaboration workflow

## Next Steps

- [Set up advanced CI/CD](../ci-cd/)
- [Configure Pro/Enterprise](../configuration.md)
- [Explore cloud sync features](../commands/login.md)
