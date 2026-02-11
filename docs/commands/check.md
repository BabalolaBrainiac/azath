---
description: Check specific files or directories for secrets. Targeted scanning for focused security checks.
keywords: azath check, check file for secrets, scan specific file, targeted scan, file security check
---

# azath check

Check a specific file or directory for secrets.

## Synopsis

```
azath check <path> [flags]
```

## Description

The `check` command scans a single file or directory tree, providing a lightweight way to verify specific resources without scanning the entire repository.

## Usage

### Check Single File

```bash
azath check config.json
```

### Check Directory

```bash
azath check ./src/utils
```

### Check with Absolute Path

```bash
azath check /etc/nginx/nginx.conf
```

## Arguments

| Argument | Required | Description |
|----------|----------|-------------|
| `path` | Yes | File or directory to check |

## Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--help` | `-h` | Show help for check command |

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--no-color` | Disable color output |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | No secrets found |
| `1` | Secrets found or error |

## Output

### File Check

```bash
azath check config.json
```

```
🔍 Checking: /Users/dev/project/config.json

🚨 Secrets Detected:

📄 config.json
────────────────────────────────────────────────────────────
  Stripe API Key           sk_l...wxyz:12
  Database Password        db_p...456:24

❌ 2 secret(s) detected! Check blocked.
```

### Directory Check

```bash
azath check ./src
```

```
🔍 Checking: /Users/dev/project/src

🚨 Secrets Detected:

📄 src/api/client.js
────────────────────────────────────────────────────────────
  API Key Assignment       api_key = "sk_a...789"

📄 src/config/database.js
────────────────────────────────────────────────────────────
  Database Connection      postg...app:15

❌ 2 secret(s) detected! Check blocked.
```

### Clean Check

```bash
azath check README.md
```

```
🔍 Checking: /Users/dev/project/README.md

✅ No secrets detected!
```

## Examples

### Pre-Push Check

```bash
#!/bin/bash
# Check specific sensitive files before push

echo "Checking sensitive files..."

SENSITIVE_FILES=(
    "config/production.yml"
    "src/secrets.ts"
    ".env.production"
)

for file in "${SENSITIVE_FILES[@]}"; do
    if [ -f "$file" ]; then
        echo "Checking $file..."
        azath check "$file" || exit 1
    fi
done

echo "✅ All sensitive files clean!"
```

### IDE Integration

Configure your editor to run `azath check` on save:

```json
// VS Code tasks.json
{
    "version": "2.0.0",
    "tasks": [
        {
            "label": "Check for Secrets",
            "type": "shell",
            "command": "azath check",
            "args": ["${file}"],
            "presentation": {
                "reveal": "always"
            }
        }
    ]
}
```

### File Watcher Script

```bash
#!/bin/bash
# Watch a file and check on change

FILE="config/secrets.yml"

echo "Watching $FILE for changes..."
while inotifywait -e modify "$FILE"; do
    clear
    echo "File changed, checking..."
    azath check "$FILE"
done
```

### CI/CD Specific Files

```yaml
# .github/workflows/security.yml
name: Check Sensitive Files
on:
  push:
    paths:
      - 'config/**'
      - '.env*'

jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: azathsh/azath-action@v1
      
      - name: Check config files
        run: |
          azath check config/ || exit 1
          azath check .env.example || exit 1
```

### Docker Context Check

```bash
# Check files before adding to Docker context
azath check Dockerfile
azath check docker-compose.yml
```

## Behavior

### File Processing

When checking a single file:

1. Reads file content
2. Applies all detection patterns
3. Respects `.azath.yml` configuration
4. Returns immediately with results

### Directory Processing

When checking a directory:

1. Recursively walks directory tree
2. Applies all detection patterns to each file
3. Respects ignore patterns from config
4. Aggregates all findings

### Configuration

The `check` command respects your `.azath.yml`:

```yaml
# Patterns still apply
ignore:
  - "**/test/**"

allowlist:
  - "example-key"
```

## Performance

| Target Type | Typical Time |
|-------------|--------------|
| Single small file (< 1KB) | < 1ms |
| Single large file (1MB) | 5-20ms |
| Directory (100 files) | 50-200ms |
| Directory (1000 files) | 500ms-2s |

## Use Cases

### 1. Focused Security Review

When you know specific files are sensitive:

```bash
# Check new configuration files
azath check config/new-service.yml
```

### 2. Pre-Deployment Check

Before deploying to production:

```bash
# Verify production configs are clean
azath check config/production/
azath check .env.production
```

### 3. Third-Party Code Review

When reviewing external code:

```bash
# Check downloaded scripts
azath check downloaded-script.js
```

### 4. Log File Analysis

Check if logs accidentally contain secrets:

```bash
# Scan log files
azath check logs/application.log
```

### 5. Configuration Validation

Part of configuration management:

```bash
# Validate before applying
azath check /etc/app/config.yml && systemctl restart app
```

## Comparison with Other Commands

| Command | Scope | Best For |
|---------|-------|----------|
| `azath check <path>` | Specific file/directory | Targeted checks, debugging |
| `azath scan` | Staged files | Pre-commit validation |
| `azath scan-all` | Entire repository | Full audits, CI/CD |

## Troubleshooting

### File Not Found

```bash
azath check nonexistent.txt
# Error: path not found: stat nonexistent.txt: no such file or directory
```

**Solution:** Verify the path:

```bash
ls -la nonexistent.txt
```

### Permission Denied

```bash
azath check /etc/shadow
# Error: permission denied
```

**Solution:** Check permissions or use sudo (not recommended for secrets):

```bash
ls -la /etc/shadow
```

### Binary Files

Binary files are automatically skipped:

```bash
azath check image.png
# ✅ No secrets detected! (file skipped - binary)
```

## Best Practices

1. **Check sensitive files** — Always verify config files before commit
2. **Script common checks** — Create aliases for frequently checked paths
3. **Pre-deployment gate** — Use in deployment scripts
4. **Document exceptions** — Comment why certain files are checked

## See Also

- [azath scan](scan.md) — Scan staged files
- [azath scan-all](scan-all.md) — Deep scan entire directory
- [azath watch](watch.md) — Real-time monitoring
