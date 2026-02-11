---
description: JetBrains plugin for Azath. Real-time secret scanning in IntelliJ IDEA, WebStorm, PyCharm, and other JetBrains IDEs.
keywords: jetbrains azath, intellij secret scanner, pycharm security, webstorm security, ide plugin
---

# JetBrains Plugin (Coming Soon)

The official Azath plugin for JetBrains IDEs is currently in development. This page describes the planned features and supported IDEs.

## Supported IDEs

The plugin will support all JetBrains IDEs:

- IntelliJ IDEA (Ultimate & Community)
- WebStorm
- PyCharm (Professional & Community)
- GoLand
- PhpStorm
- RubyMine
- Rider
- CLion
- DataGrip
- Android Studio

## Planned Features

### Real-Time Analysis

- Background scanning as you code
- In-editor highlighting of secrets
- Quick fixes with Alt+Enter

### VCS Integration

- Pre-commit checks
- Commit dialog integration
- Diff scanning for merge requests

### Project Configuration

- GUI for `.azath.yml` editing
- Project-level settings
- Team-shared configurations

### Cloud Dashboard (Pro/Enterprise)

- Tool window for scan history
- Team activity feed
- Policy notifications

## Subscribe for Updates

Get notified when the JetBrains plugin launches:

- 📧 [Email updates](https://azath.sh/jetbrains-updates)
- 🐦 [Follow on Twitter](https://twitter.com/azathsh)
- 💬 [Join Discord](https://discord.gg/azath)

## Current Workarounds

### External Tool Configuration

1. Go to **Settings** → **Tools** → **External Tools**
2. Add new tool:
   - Name: `Azath Scan`
   - Program: `azath`
   - Arguments: `check $FilePath$`
   - Working directory: `$ProjectFileDir$`

3. Assign keyboard shortcut in **Keymap**

### File Watcher

Use the built-in File Watcher plugin:

1. Go to **Settings** → **Tools** → **File Watchers**
2. Add new watcher:
   - Name: `Azath`
   - File type: `Any`
   - Scope: `Project Files`
   - Program: `azath`
   - Arguments: `check $FilePath$`

### Terminal Tool Window

Run in the integrated terminal:

```bash
azath watch --verbose
```

### Git Integration

```bash
azath init
```

## Beta Testing

Want early access to the JetBrains plugin?

1. [Sign up for beta](https://azath.sh/jetbrains-beta)
2. Join our [Discord #jetbrains-beta channel](https://discord.gg/azath)

## Feature Requests

Help us build the IDE plugin you want:

- [Submit feature request](https://github.com/azathsh/azath/issues/new?template=jetbrains-feature.md)

---

*Coming Q2 2024*
