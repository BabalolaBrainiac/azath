---
description: Initialize Azath in your repository. Install pre-commit hooks to scan for secrets before every commit.
keywords: azath init, git pre-commit hook, secret scanner setup, install git hooks, azath initialize
---

# azath init

Initialize Azath in the current git repository by installing pre-commit hooks.

## Synopsis

```
azath init [flags]
```

## Description

The `init` command installs a pre-commit hook that automatically scans staged files for secrets before each commit. This is the primary way to protect your repository from accidental secret leaks.

## Behavior

### New Installation

If no pre-commit hook exists:

```bash
azath init
```

Output:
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

### Existing Hook

If a pre-commit hook already exists, Azath:

1. Checks if Azath is already installed
2. Backs up the existing hook to `pre-commit.backup`
3. Installs the Azath hook

```bash
azath init
```

Output:
```
📦 Backed up existing pre-commit hook to .git/hooks/pre-commit.backup
🏰 Azath initialized successfully!
```

### Already Initialized

If Azath is already installed:

```bash
azath init
```

Output:
```
✅ Azath hooks already installed
```

## Generated Hook

The installed pre-commit hook:

```sh
#!/bin/sh
# Azath pre-commit hook
# Scans staged files for secrets before allowing commit

# Run azath scan
azath scan

# Exit with the same code as azath
exit $?
```

## How It Works

1. When you run `git commit`, Git executes the pre-commit hook
2. The hook runs `azath scan` on all staged files
3. If secrets are found:
   - The commit is blocked
   - Findings are displayed
   - You must fix the issues or use `--force` to bypass
4. If no secrets are found, the commit proceeds normally

## Example Workflow

```bash
# Stage your changes
git add config.json src/utils.js

# Try to commit
git commit -m "Add new feature"

# Azath automatically scans staged files
🔍 Scanning 2 staged file(s)...

❌ 1 secret(s) detected! Commit blocked.
   Fix the issues above or use --force to bypass (not recommended)

# Fix the secret in config.json
# ... edit file ...

git add config.json
git commit -m "Add new feature"

# ✅ Commit succeeds - no secrets found
[main a1b2c3d] Add new feature
 2 files changed, 50 insertions(+)
```

## Flags

| Flag | Description |
|------|-------------|
| `-h, --help` | Show help for init command |

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--no-color` | Disable color output |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success — hook installed |
| `1` | Error — not a git repository, permission denied, etc. |

## Common Issues

### "not a git repository"

```bash
azath init
# Error: not a git repository (or any parent up to mount point)
```

**Solution:** Initialize git first:

```bash
git init
azath init
```

### Permission Denied

```bash
azath init
# Error: failed to write pre-commit hook: permission denied
```

**Solution:** Check hook directory permissions:

```bash
ls -la .git/hooks/
# Should be writable by your user
```

### Hook Not Running

If commits aren't being scanned:

```bash
# Check if hook exists
ls -la .git/hooks/pre-commit

# Check if it's executable
file .git/hooks/pre-commit

# Make it executable if needed
chmod +x .git/hooks/pre-commit
```

## Uninstalling

To remove Azath's pre-commit hook:

```bash
# Remove the hook
rm .git/hooks/pre-commit

# Restore backup if exists
mv .git/hooks/pre-commit.backup .git/hooks/pre-commit
```

## Advanced: Custom Hooks

To add custom logic to the pre-commit hook, edit `.git/hooks/pre-commit`:

```sh
#!/bin/sh
# Azath pre-commit hook

# Custom: Run tests first
echo "Running tests..."
npm test || exit 1

# Run azath scan
azath scan

# Exit with the same code as azath
exit $?
```

Or use a dedicated git hooks manager like [Husky](https://typicode.github.io/husky/) or [pre-commit](https://pre-commit.com/).

## Best Practices

1. **Run `init` after cloning** — Always initialize Azath in new repositories
2. **Team consistency** — Include hook setup in your onboarding docs
3. **CI/CD backup** — Don't rely solely on local hooks; add CI scanning
4. **Regular updates** — Re-run `init` after updating Azath

## See Also

- [azath scan](scan.md) — Scan staged files manually
- [azath scan-all](scan-all.md) — Deep scan entire directory
- [CI/CD Integration](../ci-cd/) — Add scanning to your pipeline
