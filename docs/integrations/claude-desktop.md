---
description: Integrate Azath with Claude Desktop using the Model Context Protocol (MCP) for AI-powered secret scanning.
keywords: claude desktop azath, mcp secret scanner, ai assistant security, claude mcp integration
---

# Claude Desktop Integration

Azath provides a Model Context Protocol (MCP) server for seamless integration with Claude Desktop. This enables Claude to scan code for secrets in real-time as you work.

## What is MCP?

The Model Context Protocol (MCP) allows AI assistants like Claude to interact with external tools. Azath's MCP server exposes secret scanning capabilities directly to Claude.

## Prerequisites

- Azath v0.3.0 or later
- Claude Desktop app
- A project to work on

## Installation

### Step 1: Verify Azath Installation

```bash
azath version
```

### Step 2: Configure Claude Desktop

Open Claude Desktop settings:

**macOS:**
```bash
open ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

**Windows:**
```
%APPDATA%\Claude\claude_desktop_config.json
```

**Linux:**
```bash
~/.config/Claude/claude_desktop_config.json
```

### Step 3: Add Azath MCP Server

Add Azath to your MCP configuration:

```json
{
  "mcpServers": {
    "azath": {
      "command": "/usr/local/bin/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_LOG_LEVEL": "info"
      }
    }
  }
}
```

Or using the full path to your Azath installation:

```json
{
  "mcpServers": {
    "azath": {
      "command": "/Users/yourname/.local/bin/azath",
      "args": ["mcp"]
    }
  }
}
```

### Step 4: Restart Claude Desktop

Quit and reopen Claude Desktop to load the new MCP server.

## Using Azath with Claude

### Available Tools

Once configured, Claude can use these Azath tools:

#### 1. `azath_scan`

Recursively scan a directory for secrets.

**Parameters:**
- `path` (required): Absolute path to the directory to scan
- `exclude` (optional): Comma-separated list of patterns to exclude

**Example conversation:**

> **You:** "Claude, scan my project for secrets"
>
> **Claude:** "I'll scan your project directory for secrets."
>
> *[Uses azath_scan tool]*
>
> "✅ No secrets found in /Users/you/project"

#### 2. `azath_check`

Check a specific file for secrets.

**Parameters:**
- `path` (required): Absolute path to the file to check

**Example conversation:**

> **You:** "Check this config file for secrets"
>
> **Claude:** "I'll check that config file for any secrets."
>
> *[Uses azath_check tool]*
>
> "🔒 Found 1 secret in config.json:
> - [high] Stripe API Key (Line 8): sk_l...wxyz"

### Example Workflows

#### Before Committing Code

> **You:** "I'm about to commit my changes. Can you make sure there are no secrets?"
>
> **Claude:** "I'll scan your project to check for any secrets before you commit."
>
> *[Runs azath_scan]*
>
> "✅ No secrets detected! Your code is safe to commit."

#### Reviewing Generated Code

> **You:** "I just generated this new API client. Can you check it for secrets?"
>
> **Claude:** "I'll scan the generated code for any hardcoded secrets or credentials."
>
> *[Runs azath_check on the file]*
>
> "⚠️ I found a potential secret in the generated code:
> - Generic API Key (Line 15): api_key = "..."
>
> You should move this to an environment variable."

#### Working with Configuration Files

> **You:** "Can you check my .env file?"
>
> **Claude:** "I'll check your environment file for any secrets."
>
> *[Runs azath_check]*
>
> "🚨 Found 2 secrets in .env:
> - Database Password (Line 3)
> - API Key (Line 5)
>
> Note: It's expected to find secrets in .env files. Make sure this file is:
> 1. Listed in your .gitignore
> 2. Not committed to version control
> 3. Using example values in .env.example"

## Configuration

### Log Level

Control the verbosity of MCP server logs:

```json
{
  "mcpServers": {
    "azath": {
      "command": "/usr/local/bin/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_LOG_LEVEL": "debug"
      }
    }
  }
}
```

Levels: `debug`, `info`, `warn`, `error`

### Custom Config File

Use a specific Azath configuration:

```json
{
  "mcpServers": {
    "azath": {
      "command": "/usr/local/bin/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_CONFIG": "/path/to/.azath.yml"
      }
    }
  }
}
```

## Troubleshooting

### "MCP server not found"

1. Verify Azath is in your PATH:
   ```bash
   which azath
   ```

2. Use the full path in the config:
   ```bash
   which azath | pbcopy  # macOS
   ```

3. Restart Claude Desktop

### "Permission denied"

Make sure Azath is executable:

```bash
chmod +x /usr/local/bin/azath
```

### Tools Not Appearing

1. Check Claude Desktop is updated to the latest version
2. Verify MCP is enabled in Claude settings
3. Check the MCP server logs for errors

### "Connection refused"

The MCP server uses stdio communication. Ensure:
1. No firewall is blocking local communication
2. The path to `azath` is correct
3. Try using the absolute path

## Security Notes

- **Local-only**: MCP communication happens entirely on your machine
- **No cloud upload**: Scans are local unless you explicitly use cloud features
- **Read-only**: The MCP server only reads files, never modifies them
- **Respects .azath.yml**: Your configuration and allowlists are honored

## Advanced Usage

### Multi-Project Setup

For multiple projects with different configs:

```json
{
  "mcpServers": {
    "azath-work": {
      "command": "/usr/local/bin/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_CONFIG": "/work/.azath.yml"
      }
    },
    "azath-personal": {
      "command": "/usr/local/bin/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_CONFIG": "/personal/.azath.yml"
      }
    }
  }
}
```

### Development Mode

When developing with Azath:

```json
{
  "mcpServers": {
    "azath-dev": {
      "command": "/path/to/azath/repo/azath",
      "args": ["mcp"],
      "env": {
        "AZATH_LOG_LEVEL": "debug"
      }
    }
  }
}
```

## Coming Soon

- **Pro Cloud Integration**: Sync scan results with Azath Cloud dashboard
- **Auto-fix Suggestions**: Claude can suggest fixes for detected secrets
- **Policy Enforcement**: Enterprise policy checks within Claude

## Feedback

Have suggestions for the Claude integration? Let us know:

- [GitHub Issues](https://github.com/azathsh/azath/issues)
- [Discord](https://discord.gg/azath)
- Email: feedback@azath.sh

---

*The Azath Houses protect your code from the dangerous powers that threaten it.*
