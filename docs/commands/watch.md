---
description: Real-time file watching for secrets. Monitor files as you code and get instant alerts.
keywords: azath watch, file watcher, real-time secret detection, monitor files, live scanning
---

# azath watch

Real-time file monitoring for secrets.

## Synopsis

```
azath watch [directory] [flags]
```

## Description

The `watch` command monitors files for changes and scans them in real-time. Perfect for:

- **AI coding assistants** that auto-save files
- Long coding sessions where secrets might slip in
- Monitoring configuration files
- Development workflow integration

## Usage

### Watch Current Directory

```bash
azath watch
```

### Watch Specific Directory

```bash
azath watch ./src
azath watch /path/to/project
```

### Watch with Options

```bash
# Include hidden files
azath watch --hidden

# Watch only config files
azath watch --config-only

# Low resource mode
azath watch --low-resource

# Watch specific extensions
azath watch --ext .js,.ts,.env

# Verbose output
azath watch --verbose
```

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--hidden` | | `false` | Include hidden files and directories |
| `--verbose` | `-v` | `false` | Show all scanned files |
| `--debounce` | | `500` | Debounce time in milliseconds |
| `--config-only` | | `false` | Only watch config files (.env, .yaml, .json, etc.) |
| `--low-resource` | | `false` | Minimize CPU impact (slower detection) |
| `--ext` | | `[]` | Only watch specific extensions (comma-separated) |
| `--rate-limit` | | `100` | Minimum ms between scans (0 = no limit) |
| `--help` | `-h` | | Show help |

## Global Flags

| Flag | Description |
|------|-------------|
| `--config` | Path to config file |
| `--no-color` | Disable color output |

## Output

### Startup Banner

```bash
azath watch ./src
```

```
🏰 Azath Watch Mode
════════════════════════════════════════════════════════════
   Watching:  /Users/dev/project/src
   Mode:      Standard
   Debounce:  500ms
   Rate Limit: 100ms
════════════════════════════════════════════════════════════
   Monitoring for secrets in real-time...
   Press Ctrl+C to stop
════════════════════════════════════════════════════════════
```

### Alert Output

When a secret is detected:

```
🏰 AZATH ALERT #3 - 14:32:18
────────────────────────────────────────────────────────────
   📁 File: src/config.js
   ⛓️  Secrets Trapped:
      ☠️  Stripe API Key: sk_l...wxyz (line 15)
      ⚔️  Generic API Key: api_k...789 (line 23)

   💡 Remove before the Azath traps it forever!
════════════════════════════════════════════════════════════
```

### Verbose Output

```bash
azath watch --verbose
```

```
✓ src/utils.js (clean)
✓ src/api.js (clean)
🏰 AZATH ALERT #1 - 14:33:45
   📁 File: src/secrets.js
   ⛓️  Secrets Trapped:
      ☠️  Password Assignment: password = "..."
```

### Shutdown Stats

```
🛑 Stopping watcher...

📊 Session Stats:
   Files scanned: 127 | Skipped: 15
   Secrets found: 3 | Alerts: 3

👋 Goodbye!
```

## Watch Modes

### Standard Mode

Default configuration for active development:

```bash
azath watch
```

- 500ms debounce
- Max 10 scans/second
- Watches all non-binary files

### Config-Only Mode

Monitor only configuration files:

```bash
azath watch --config-only
```

Watches: `.env`, `.yaml`, `.yml`, `.json`, `.toml`, `.ini`, `.cfg`, `.conf`, `.properties`, `.xml`

Useful for:
- DevOps workflows
- Configuration management
- Lower CPU usage

### Low Resource Mode

Minimize CPU impact:

```bash
azath watch --low-resource
```

Settings:
- 1 second debounce
- Max 2 scans/second
- Smaller batch size
- Higher idle timeout

Useful for:
- Laptops on battery
- Shared development servers
- Large codebases

### Extension Filter

Watch only specific file types:

```bash
# JavaScript and TypeScript only
azath watch --ext .js,.ts

# Configuration files
azath watch --ext .json,.yaml,.yml,.env

# Multiple extensions
azath watch --ext .go,.mod,.sum
```

## Examples

### AI Coding Assistant Workflow

When using Claude, Copilot, or other AI assistants:

```bash
# Terminal 1: Start watcher
azath watch

# Terminal 2: Start your AI assistant
claude

# Work normally - Azath alerts if secrets are generated
```

### Focused Configuration Monitoring

```bash
# Watch only config files in a microservices repo
azath watch --config-only ./services

# Watch specific service configs
azath watch ./services/auth/config
```

### Battery-Friendly Watching

```bash
# On laptop battery
azath watch --low-resource
```

### CI/CD File Watching

```bash
# In a development container
azath watch --verbose /workspace/src
```

### Daemon Mode (Background)

```bash
# Start watcher in background
azath watch > azath-watch.log 2>&1 &
echo $! > azath-watch.pid

# Stop watcher later
kill $(cat azath-watch.pid)
```

## Configuration File Integration

Watch mode respects `.azath.yml`:

```yaml
watch:
  debounce_ms: 300
  rate_limit_ms: 50
  extensions: []
  config_only: false
  low_resource: false

ignore:
  - "**/node_modules/**"
  - "**/dist/**"
```

## Performance Tuning

### Debounce Time

Control how quickly files are scanned after changes:

```bash
# Fast response (may scan incomplete saves)
azath watch --debounce 100

# Balanced (default)
azath watch --debounce 500

# Conservative (wait for save to complete)
azath watch --debounce 1000
```

### Rate Limiting

Prevent CPU spikes during heavy editing:

```bash
# No limit
azath watch --rate-limit 0

# Balanced (default)
azath watch --rate-limit 100

# Conservative
azath watch --rate-limit 500
```

## Use Cases

### 1. AI Pair Programming

When using AI coding assistants that generate code:

```bash
# Watch your working directory
azath watch --ext .js,.ts,.py
```

### 2. Configuration Development

When editing infrastructure configs:

```bash
azath watch --config-only ./terraform
```

### 3. Long Coding Sessions

For extended development work:

```bash
azath watch --low-resource
```

### 4. Code Review Preparation

Before submitting a PR:

```bash
# Watch and fix any issues
azath watch --verbose
```

### 5. Teaching/Workshops

When demonstrating code:

```bash
azath watch --verbose ./demo-project
```

## Comparison with Other Commands

| | `azath watch` | `azath scan` | `azath scan-all` |
|---|---|---|---|
| **When** | Continuous | At commit time | On demand |
| **Scope** | File changes | Staged files | All files |
| **Speed** | Real-time | Fast | Full scan |
| **Use Case** | Development | Pre-commit | Auditing |

## Troubleshooting

### Too Many Alerts

If you're getting flooded with alerts:

```bash
# Increase debounce time
azath watch --debounce 1000

# Use low resource mode
azath watch --low-resource

# Watch only config files
azath watch --config-only
```

### High CPU Usage

```bash
# Use low resource mode
azath watch --low-resource

# Limit to specific extensions
azath watch --ext .env,.yaml

# Increase rate limiting
azath watch --rate-limit 500
```

### Missing Files

If changed files aren't being detected:

```bash
# Include hidden files
azath watch --hidden

# Check if file type is supported
azath watch --verbose

# Verify file is not in ignore list
cat .azath.yml | grep ignore
```

### "too many open files" Error

On macOS/Linux with large projects:

```bash
# Increase file descriptor limit
ulimit -n 4096

# Or watch a smaller scope
azath watch ./src/components
```

## Best Practices

1. **Use appropriate mode** — Match watch mode to your task
2. **Start early** — Begin watching before you start coding
3. **Fix immediately** — Address alerts as they appear
4. **Configure ignores** — Add build directories to ignore list
5. **Monitor battery** — Use `--low-resource` on laptops

## Integration Examples

### VS Code Task

```json
// .vscode/tasks.json
{
    "label": "Watch for Secrets",
    "type": "shell",
    "command": "azath watch --config-only",
    "isBackground": true,
    "problemMatcher": []
}
```

### tmux Integration

```bash
# In tmux, split window and start watcher
tmux split-window -h "azath watch"
tmux select-pane -L
```

### Makefile Target

```makefile
watch:
	azath watch --low-resource

watch-strict:
	azath watch --verbose
```

## See Also

- [azath scan](scan.md) — Scan staged files
- [azath scan-all](scan-all.md) — Deep scan directory
- [Configuration](../configuration.md) — Watch settings
