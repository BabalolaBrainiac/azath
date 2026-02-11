---
description: Complete configuration reference for Azath. Learn to customize .azath.yml for your project's needs.
keywords: azath configuration, azath.yml, secret scanner config, custom patterns, allowlist, ignore patterns
---

# Configuration Reference

Azath is configured through a `.azath.yml` file in your repository root. This guide covers all available configuration options with examples.

---

## Configuration File Location

Azath looks for `.azath.yml` in the following order:

1. Current directory
2. Parent directories (up to git root)
3. User config: `~/.config/azath/config.yml`

---

## Configuration Schema

```yaml
# .azath.yml

# ─────────────────────────────────────────────────────────
# 1. IGNORE PATTERNS
# ─────────────────────────────────────────────────────────
# Files and directories to exclude from scanning
# Supports glob patterns

ignore:
  # Test directories
  - "**/test/**"
  - "**/tests/**"
  - "**/__tests__/**"
  - "**/*_test.go"
  - "**/*.test.js"
  - "**/*.spec.ts"
  
  # Test data
  - "**/testdata/**"
  - "**/fixtures/**"
  - "**/mocks/**"
  - "**/mock/**"
  
  # Dependencies
  - "**/node_modules/**"
  - "**/vendor/**"
  - "**/.venv/**"
  - "**/venv/**"
  
  # Build outputs
  - "**/dist/**"
  - "**/build/**"
  - "**/.next/**"
  
  # Documentation examples
  - "**/docs/examples/**"
  - "**/example/**"
  
  # Specific files
  - "**/*.min.js"
  - "**/*.bundle.js"

# ─────────────────────────────────────────────────────────
# 2. CUSTOM PATTERNS (Pro/Enterprise)
# ─────────────────────────────────────────────────────────
# Define your own secret detection patterns

custom_patterns:
  - name: "Company API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"
    severity: "high"
    
  - name: "Legacy Auth Token"
    regex: "legacy_token_[a-f0-9]{40}"
    description: "Legacy authentication token"
    severity: "critical"
    
  - name: "Internal Domain"
    regex: "internal\\.company\\.com"
    description: "Internal domain reference"
    severity: "low"

# ─────────────────────────────────────────────────────────
# 3. ALLOWLIST
# ─────────────────────────────────────────────────────────
# Known safe patterns that should not be flagged
# Supports exact strings and regex patterns

allowlist:
  # Example keys (exact match)
  - "sk-example-key-for-documentation"
  - "AKIAIOSFODNN7EXAMPLE"
  - "your-api-key-here"
  
  # Regex patterns
  - "^example_[a-z]+$"
  - "^test_key_[0-9]+$"
  - "^placeholder_.*$"

# ─────────────────────────────────────────────────────────
# 4. SCAN SETTINGS
# ─────────────────────────────────────────────────────────

scan:
  # Maximum file size to scan (bytes)
  max_file_size: 10485760  # 10MB
  
  # Maximum directory depth (-1 for unlimited)
  max_depth: -1
  
  # Include hidden files and directories
  include_hidden: false
  
  # Number of concurrent workers
  workers: 10
  
  # Follow symbolic links
  follow_symlinks: false

# ─────────────────────────────────────────────────────────
# 5. SEVERITY CONFIGURATION
# ─────────────────────────────────────────────────────────

severity:
  # Patterns to treat as specific severity levels
  critical:
    - "Private Key"
    - "AWS Secret"
    - "Password Assignment"
    
  high:
    - "API Key"
    - "Database Connection"
    
  ignore:
    - "Internal IP Address"
    - "Email in Code"

# ─────────────────────────────────────────────────────────
# 6. OUTPUT SETTINGS
# ─────────────────────────────────────────────────────────

output:
  # Output format: text, json, sarif
  format: text
  
  # Show full file paths (instead of relative)
  full_paths: false
  
  # Color output: auto, always, never
  color: auto
  
  # Show summary only (for CI)
  summary_only: false

# ─────────────────────────────────────────────────────────
# 7. WATCH MODE SETTINGS
# ─────────────────────────────────────────────────────────

watch:
  # Debounce time in milliseconds
  debounce_ms: 500
  
  # Rate limit between scans
  rate_limit_ms: 100
  
  # File extensions to watch (empty = all)
  extensions: []
  
  # Only watch config files
  config_only: false
  
  # Low resource mode
  low_resource: false

# ─────────────────────────────────────────────────────────
# 8. GIT HOOK SETTINGS
# ─────────────────────────────────────────────────────────

git:
  # Enable pre-commit hook
  pre_commit: true
  
  # Scan staged files only
  staged_only: true
  
  # Allow commit with warnings (medium/low severity)
  allow_warnings: false
  
  # Custom hook script (appended to generated hook)
  custom_hook: |
    echo "Running custom checks..."
    npm run lint

# ─────────────────────────────────────────────────────────
# 9. PRO/ENTERPRISE SETTINGS
# ─────────────────────────────────────────────────────────

# Cloud dashboard sync (Pro+)
cloud:
  # Enable cloud sync
  enabled: false
  
  # API key for authentication
  api_key: ${AZATH_API_KEY}
  
  # Project identifier
  project_id: my-project
  
  # Sync scan results
  sync_findings: true
  
  # Auto-fix suggestions
  auto_fix: false

# Policy management (Enterprise)
policy:
  # Enforce scanning on all commits
  enforce_scanning: true
  
  # Block commits with secrets
  block_on_secrets: true
  
  # Require approval for bypass
  require_approval: true
  
  # Allowed file patterns
  allowed_patterns: []
  
  # Required patterns (must exist)
  required_patterns: []

# Audit logging (Enterprise)
audit:
  # Enable audit logging
  enabled: false
  
  # Log file path
  log_path: ./azath-audit.log
  
  # Log format: json, text
  format: json
  
  # Include file content
  include_content: false
```

---

## Configuration Examples

### Basic Project Setup

```yaml
# Simple setup for most projects
ignore:
  - "**/test/**"
  - "**/*_test.go"
  - "**/testdata/**"
  - "**/node_modules/**"

allowlist:
  - "sk-example"
  - "test-token"
```

### JavaScript/TypeScript Project

```yaml
ignore:
  - "**/node_modules/**"
  - "**/dist/**"
  - "**/build/**"
  - "**/.next/**"
  - "**/*.min.js"
  - "**/*.bundle.js"
  - "**/coverage/**"
  - "**/__tests__/**"
  - "**/*.test.{js,ts,jsx,tsx}"
  - "**/*.spec.{js,ts,jsx,tsx}"
  - "**/mocks/**"
  - "**/fixtures/**"

allowlist:
  - "sk-example"
  - "pk_test_"
  - "pk_live_"
```

### Go Project

```yaml
ignore:
  - "**/vendor/**"
  - "**/testdata/**"
  - "**/*_test.go"
  - "**/mock/**"
  - "**/mocks/**"
  - "**/cmd/**/fixtures/**"
  - "**/bin/**"
  - "**/dist/**"

allowlist:
  - "AKIAIOSFODNN7EXAMPLE"
```

### Python Project

```yaml
ignore:
  - "**/__pycache__/**"
  - "**/.venv/**"
  - "**/venv/**"
  - "**/env/**"
  - "**/dist/**"
  - "**/build/**"
  - "**/*.egg-info/**"
  - "**/tests/**"
  - "**/test_*.py"
  - "**/*_test.py"
  - "**/conftest.py"
  - "**/fixtures/**"
  - "**/mocks/**"

allowlist:
  - "sk-example"
  - "test-secret"
```

### Ruby Project

```yaml
ignore:
  - "**/vendor/**"
  - "**/.bundle/**"
  - "**/spec/**"
  - "**/test/**"
  - "**/features/**"
  - "**/fixtures/**"
  - "**/Vagrantfile"
  - "**/Gemfile.lock"

allowlist:
  - "sk-example"
```

### Infrastructure/Terraform

```yaml
ignore:
  - "**/.terraform/**"
  - "**/terraform.tfstate*"
  - "**/.terraform.lock.hcl"
  - "**/modules/**/examples/**"

custom_patterns:
  - name: "Terraform Cloud Token"
    regex: "tfe-[a-zA-Z0-9]{20}"
    description: "Terraform Cloud API token detected"
    severity: "critical"
```

### Monorepo Setup

```yaml
# Root configuration that applies to all packages
ignore:
  - "**/node_modules/**"
  - "**/dist/**"
  - "**/build/**"
  - "**/.turbo/**"
  - "**/.cache/**"
  - "**/coverage/**"
  - "**/playwright-report/**"
  - "**/storybook-static/**"

# Package-specific overrides
packages:
  apps/web:
    ignore:
      - "public/**"
      - "static/**"
  
  packages/api:
    custom_patterns:
      - name: "Internal API Token"
        regex: "internal_[a-z0-9]{32}"
        severity: "high"
```

### Enterprise Setup

```yaml
# Strict enterprise configuration
scan:
  include_hidden: true
  follow_symlinks: false

severity:
  critical:
    - "Private Key"
    - "Password"
    - "Secret"
  
  ignore: []

policy:
  enforce_scanning: true
  block_on_secrets: true
  require_approval: true

audit:
  enabled: true
  log_path: /var/log/azath/audit.log
  format: json
  include_content: false

cloud:
  enabled: true
  project_id: ${AZATH_PROJECT_ID}
  api_key: ${AZATH_API_KEY}
```

---

## Environment Variables

Azath supports configuration via environment variables:

| Variable | Description | Example |
|----------|-------------|---------|
| `AZATH_CONFIG` | Path to config file | `/path/to/.azath.yml` |
| `AZATH_API_KEY` | API key for cloud sync | `azath_api_xxx` |
| `AZATH_PROJECT_ID` | Project identifier | `my-project` |
| `AZATH_OUTPUT_FORMAT` | Default output format | `json` |
| `AZATH_COLOR` | Color output setting | `auto` |
| `AZATH_LOG_LEVEL` | Logging level | `info` |

Environment variables override config file settings.

---

## Per-Directory Configuration

Azath supports hierarchical configuration:

```
project/
├── .azath.yml          # Root configuration
├── backend/
│   ├── .azath.yml      # Merges with root
│   └── src/
├── frontend/
│   └── .azath.yml      # Merges with root
└── infra/
    └── .azath.yml      # Merges with root
```

Child configurations **merge** with parent configurations:

```yaml
# project/.azath.yml
ignore:
  - "**/node_modules/**"
allowlist:
  - "global-example"

# project/backend/.azath.yml
ignore:
  - "**/vendor/**"  # Adds to parent ignore list
allowlist:
  - "backend-example"  # Adds to parent allowlist
```

---

## Validation

Validate your configuration:

```bash
# Check config file syntax
azath config validate

# Show effective configuration
azath config show

# Show configuration for a directory
azath config show ./backend
```

---

## Troubleshooting Configuration

### Changes Not Taking Effect

1. Check file location: `ls -la .azath.yml`
2. Validate syntax: `azath config validate`
3. Show effective config: `azath config show`

### Ignore Patterns Not Working

Use absolute paths for debugging:

```bash
# Show what files are being ignored
azath scan-all --verbose --show-ignored
```

### Allowlist Not Matching

Test your patterns:

```bash
# Test allowlist against a string
azath config test-allowlist "your-string-here"
```

---

## Best Practices

1. **Commit `.azath.yml`** to your repository so the whole team uses the same configuration
2. **Use specific patterns** rather than broad ignores
3. **Document custom patterns** with clear descriptions
4. **Regular review** — update allowlists as your codebase changes
5. **Test changes** — validate config before committing

---

## Next Steps

- **[Commands Reference](commands/)** — Learn all Azath commands
- **[Patterns Reference](patterns.md)** — See all built-in patterns
- **[CI/CD Integration](ci-cd/)** — Configure for your pipeline
