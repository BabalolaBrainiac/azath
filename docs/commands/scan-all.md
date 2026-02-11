---
description: Deep scan entire directories for secrets. Recursively scan with configurable depth and filters.
keywords: azath scan-all, deep scan, recursive scan, directory scan, full repository scan
---

# azath scan-all

Deep scan entire directories for secrets, API keys, and credentials.

## Synopsis

```
azath scan-all [directory] [flags]
```

## Description

The `scan-all` command recursively scans all files in a directory tree for potential secrets. This is useful for:

- Initial repository audits
- CI/CD pipelines
- Scheduled security scans
- Finding secrets in existing code

## Usage

### Scan Current Directory

```bash
azath scan-all
```

### Scan Specific Directory

```bash
azath scan-all ./src
azath scan-all /path/to/project
```

### Scan with Options

```bash
# Include hidden files
azath scan-all --hidden

# Limit depth
azath scan-all --depth 3

# Show summary only
azath scan-all --summary

# Exit with error on medium+ severity
azath scan-all --strict
```

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--depth` | `-d` | `-1` | Maximum depth to scan (-1 for unlimited) |
| `--hidden` | | `false` | Include hidden files and directories |
| `--all` | `-a` | `false` | Show all findings including low severity |
| `--ignore` | | `[]` | Comma-separated list of patterns to ignore |
| `--summary` | `-s` | `false` | Show compact summary instead of detailed findings |
| `--strict` | | `false` | Exit with error on any medium+ severity findings |
| `--help` | `-h` | | Show help |

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--no-color` | Disable color output |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | No secrets found |
| `1` | Secrets found (or --strict with medium+ severity) |

## Output Formats

### Detailed Output (Default)

```bash
azath scan-all
```

```
  ╭─────────────────────────────────────────╮
  │  🔒  AZATH  Secret Scanner             │
  ╰─────────────────────────────────────────╯

  Scanning /Users/dev/project

  🚨 Secrets Detected:

  📄 config/database.yml
  ────────────────────────────────────────────────────────────
    Password Assignment      pass...123!:11
    PostgreSQL Connection    post...yapp:6

  📄 .env.production
  ────────────────────────────────────────────────────────────
    Sensitive File           .env.production
    Stripe API Key           sk_l...wxyz:8

  ────────────────────────────────────────────────────────────
  156 files scanned  •  149 safe  •  7 with issues  •  24ms
```

### Summary Output

```bash
azath scan-all --summary
```

```
╭──────────────────────────────────────────────╮
│  AZATH SCAN SUMMARY                          │
╰──────────────────────────────────────────────╯

  Files:     156 scanned  •  7 with issues (4.5%)
  Duration:  24ms

  ◉  3 Critical   [███████░░░░░░░░░░░░░]
  ◉  2 High       [█████░░░░░░░░░░░░░░░]
  ○  8 Medium     [████████████████████]
  ○  5 Low        [██████████░░░░░░░░░░]

  Top Affected:
  ├── config/ (5 findings)
  ├── src/utils/ (3 findings)
  └── . (10 findings)

  Use without --summary to see full findings
```

## Examples

### Initial Repository Audit

```bash
# Clone a repository
git clone https://github.com/org/project.git
cd project

# Run full audit
azath scan-all

# If issues found, create a cleanup plan
azath scan-all --summary > audit-summary.txt
```

### CI/CD Integration

```yaml
# .github/workflows/security.yml
name: Security Scan
on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: azathsh/azath-action@v1
      - run: azath scan-all --strict
```

### Ignore Specific Paths

```bash
# Ignore node_modules and tests
azath scan-all --ignore "node_modules,**/*_test.go,**/test/**"

# Multiple ignores
azath scan-all --ignore "vendor" --ignore "dist" --ignore "build"
```

### Limited Depth Scan

```bash
# Only scan top 2 levels
azath scan-all --depth 2

# Useful for large monorepos
azath scan-all packages/core --depth 3
```

### Include Hidden Files

```bash
# Scan hidden files and directories
azath scan-all --hidden

# Example: finds secrets in .env files, .aws/config, etc.
```

### Strict Mode for CI

```bash
# Exit with error on any medium+ severity
azath scan-all --strict

# Useful for enforcing security in CI
```

## Excluded Directories

By default, `scan-all` excludes common non-source directories:

```
.git, .svn, .hg              # Version control
node_modules, vendor         # Dependencies
.venv, venv, env             # Python virtual environments
__pycache__, .cache          # Cache directories
dist, build, out             # Build outputs
.next, .nuxt, .output        # Framework outputs
.terraform, .pulumi          # Infrastructure
.idea, .vscode               # IDE files
target, bin, obj             # Compiled output
```

Customize via `.azath.yml`:

```yaml
scan:
  exclude_dirs:
    - "custom_build_dir"
    - "generated"
```

## Performance

Typical scan performance on a modern machine:

| Files | Size | Time |
|-------|------|------|
| 100 | ~1MB | 20-50ms |
| 1,000 | ~10MB | 100-300ms |
| 10,000 | ~100MB | 1-3s |
| 100,000 | ~1GB | 10-30s |

### Performance Tips

1. **Use `--depth`** to limit scan scope
2. **Add ignores** for generated files
3. **Use `--summary`** for faster output in CI
4. **Exclude large directories** in `.azath.yml`

## Comparison with scan

| | `azath scan` | `azath scan-all` |
|---|---|---|
| **Scope** | Staged files only | All files in directory |
| **Speed** | Very fast (<50ms) | Depends on repository size |
| **Use Case** | Pre-commit hook | Auditing, CI/CD |
| **Default Depth** | N/A | Unlimited (-1) |

## Troubleshooting

### Scan Too Slow

```bash
# Add common ignores
azath scan-all --ignore "vendor,node_modules,dist,build"

# Limit depth
azath scan-all --depth 2

# Use summary mode
azath scan-all --summary
```

### Out of Memory

For very large repositories:

```bash
# Limit concurrent workers
export AZATH_WORKERS=5

# Scan in chunks
azath scan-all packages/frontend
azath scan-all packages/backend
```

### Permission Denied

```bash
# Skip permission errors
azath scan-all 2>/dev/null

# Or fix permissions
sudo chown -R $(whoami) .
```

### Symlinks

By default, symlinks are not followed:

```bash
# Follow symlinks (not recommended)
# Edit .azath.yml:
scan:
  follow_symlinks: true
```

## Best Practices

1. **Run regularly** — Schedule weekly scans
2. **CI integration** — Add to your pipeline
3. **Document ignores** — Comment why patterns are ignored
4. **Review findings** — Don't blindly allowlist
5. **Team training** — Educate on proper secret handling

## See Also

- [azath scan](scan.md) — Scan staged files
- [azath check](check.md) — Check specific files
- [azath watch](watch.md) — Real-time monitoring
