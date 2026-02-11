---
description: Scan staged files for secrets. Run manually or as part of pre-commit hook.
keywords: azath scan, scan staged files, pre-commit scan, secret detection, git commit scan
---

# azath scan

Scan staged files for secrets, API keys, and credentials.

## Synopsis

```
azath scan [flags]
```

## Description

The `scan` command checks all files staged for commit (in Git's index) for potential secrets. This is the command used by the pre-commit hook.

## Usage

### Basic Scan

```bash
# Stage some files
git add config.json src/utils.js

# Scan staged files
azath scan
```

### Force Mode (Bypass)

```bash
# Bypass secret detection (not recommended)
azath scan --force
```

## Output

### No Secrets Found

```
🔍 Scanning 3 staged file(s)...

✅ No secrets detected!
```

### Secrets Found

```
🔍 Scanning 2 staged file(s)...

🚨 Secrets Detected:

📄 config.json
────────────────────────────────────────────────────────────
  Stripe API Key           sk_l...wxyz:12

📄 src/utils.js
────────────────────────────────────────────────────────────
  GitHub Token             ghp_...7890:45

❌ 2 secret(s) detected! Commit blocked.
   Fix the issues above or use --force to bypass (not recommended)
```

## Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--force` | `-f` | Bypass and allow commit even if secrets are found |
| `--help` | `-h` | Show help for scan command |

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--no-color` | Disable color output |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success — no secrets found or force mode used |
| `1` | Secrets found (commit should be blocked) |

## Behavior

### What Gets Scanned

Only files **staged for commit** are scanned:

```bash
# This file WILL be scanned
git add config.json

# This file will NOT be scanned
# (not staged yet)
```

### Pattern Matching

The scan checks for:

- API keys and tokens (100+ patterns)
- Hardcoded passwords and credentials
- Private keys and certificates
- Database connection strings
- Semantic patterns (variable names like `password`, `api_key`)

### Respecting Configuration

The scan respects your `.azath.yml`:

```yaml
# Files matching these patterns are skipped
ignore:
  - "**/test/**"
  - "**/*.test.js"

# These patterns won't be flagged
allowlist:
  - "sk-example-key"
```

## Examples

### Pre-Commit Workflow

```bash
# Make changes
echo "API_KEY=sk_live_actual_key" > .env

# Stage the file
git add .env

# Try to commit
git commit -m "Add API key"

# Azath blocks the commit
🔍 Scanning 1 staged file(s)...

🚨 Secrets Detected:

📄 .env
────────────────────────────────────────────────────────────
  Sensitive File           .env
  Stripe API Key           sk_l...xyz:1

❌ 2 secret(s) detected! Commit blocked.

# Fix the issue — use environment variables
echo "API_KEY=\${API_KEY}" > .env

# Stage and commit again
git add .env
git commit -m "Add API key config"

✅ No secrets detected!
[main a1b2c3d] Add API key config
```

### CI Integration

```bash
# In CI, scan what would be committed
git add .
azath scan || exit 1
```

### Script Integration

```bash
#!/bin/bash
# pre-push hook

echo "Scanning for secrets..."

if ! azath scan; then
    echo "❌ Secrets detected! Push aborted."
    exit 1
fi

echo "✅ No secrets found. Proceeding with push..."
```

## Difference from scan-all

| Command | Scope | Use Case |
|---------|-------|----------|
| `azath scan` | Staged files only | Pre-commit hook, CI |
| `azath scan-all` | Entire directory | Auditing, initial setup |

## Performance

Typical scan performance:

| Files | Time |
|-------|------|
| 1-5 | < 10ms |
| 10-20 | 10-50ms |
| 50+ | 50-200ms |

## Troubleshooting

### Scan Takes Too Long

If scanning is slow:

```bash
# Check number of staged files
git diff --cached --name-only | wc -l

# Unstage unnecessary files
git reset HEAD large-file.log
```

### False Positives

Add to `.azath.yml`:

```yaml
allowlist:
  - "your-false-positive-pattern"
```

### Not Scanning Expected Files

Ensure files are staged:

```bash
# Check staged files
git diff --cached --name-only

# Stage if needed
git add your-file.js
```

## Security Note

The `--force` flag should be used sparingly and only when:

1. You're absolutely certain the detected pattern is not a real secret
2. You've verified the pattern is a false positive
3. You're adding the pattern to your allowlist in the same commit

**Never use `--force` to commit actual secrets.**

## See Also

- [azath init](init.md) — Install pre-commit hooks
- [azath scan-all](scan-all.md) — Deep scan entire directory
- [azath check](check.md) — Check specific files
