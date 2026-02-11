---
description: VS Code extension for Azath. Real-time secret scanning in your editor.
keywords: vscode azath, vs code secret scanner, ide security, real-time secret detection
---

# VS Code Extension (Coming Soon)

The official Azath VS Code extension is currently in development. This page describes the planned features and how to get notified when it's available.

## Planned Features

### Real-Time Scanning

- Scan files as you type
- Inline diagnostics for detected secrets
- Hover information with remediation suggestions

### Pre-Commit Integration

- Automatic scanning before commits
- Integration with VS Code's source control panel
- One-click allowlist additions

### Configuration Management

- Visual `.azath.yml` editor
- JSON schema validation
- Auto-completion for patterns

### Dashboard Integration (Pro/Enterprise)

- View cloud scan results
- Historical trends
- Team collaboration features

## Subscribe for Updates

Get notified when the VS Code extension launches:

- 📧 [Email updates](https://azath.sh/vscode-updates)
- 🐦 [Follow on Twitter](https://twitter.com/azathsh)
- 💬 [Join Discord](https://discord.gg/azath)

## Current Workarounds

Until the official extension is available:

### Option 1: Tasks

Add to `.vscode/tasks.json`:

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Scan for Secrets",
      "type": "shell",
      "command": "azath",
      "args": ["check", "${file}"],
      "presentation": {
        "reveal": "always"
      },
      "problemMatcher": []
    }
  ]
}
```

Bind to a keyboard shortcut in `keybindings.json`:

```json
{
  "key": "ctrl+shift+s",
  "command": "workbench.action.tasks.runTask",
  "args": "Scan for Secrets"
}
```

### Option 2: Terminal Watcher

Run in VS Code integrated terminal:

```bash
azath watch --verbose
```

### Option 3: Pre-commit Hook

Use Azath's git integration:

```bash
azath init
```

## Beta Testing

Want to help test the VS Code extension before release?

1. [Sign up for beta access](https://azath.sh/vscode-beta)
2. Join our [Discord #vscode-beta channel](https://discord.gg/azath)
3. Help shape the future of IDE security

## Feature Requests

Have ideas for the VS Code extension? We'd love to hear them:

- [Submit feature request](https://github.com/azathsh/azath/issues/new?template=vscode-feature.md)
- [Vote on existing requests](https://github.com/azathsh/azath/labels/vscode)

---

*Coming Q2 2024*
