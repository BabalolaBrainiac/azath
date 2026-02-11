---
description: Authenticate with Azath Cloud. Pro and Enterprise feature for dashboard sync.
keywords: azath login, cloud authentication, pro login, enterprise login, azath cloud
---

# azath login (Pro/Enterprise)

Authenticate with Azath Cloud for dashboard synchronization and advanced features.

> 🔒 **Pro/Enterprise Feature**
> This command requires an active Pro or Enterprise subscription.

## Synopsis

```
azath login [flags]
azath logout
```

## Description

The `login` command authenticates your CLI with Azath Cloud, enabling:

- Synchronization of scan results to your dashboard
- Historical tracking of findings
- Team collaboration features
- Policy enforcement
- Audit logging

## Usage

### Interactive Login

```bash
azath login
```

You'll be prompted to:
1. Open a browser to complete authentication
2. Or paste an API key directly

### Login with API Key

```bash
export AZATH_API_KEY="azath_api_your_key_here"
azath login
```

Or:

```bash
azath login --api-key azath_api_your_key_here
```

### Logout

```bash
azath logout
```

## Flags

| Flag | Description |
|------|-------------|
| `--api-key` | API key for non-interactive login |
| `--host` | Azath Cloud host (default: https://cloud.azath.sh) |
| `--help` | Show help |

## Authentication Flow

### Browser-based (Recommended)

1. Run `azath login`
2. A browser window opens
3. Sign in to your Azath account
4. Authorize the CLI
5. Return to terminal — authenticated!

```
🏰 Azath Cloud Login
════════════════════════════════════════════════════════════

A browser window will open for authentication.
Press Enter to continue or Ctrl+C to cancel...

Waiting for authentication...
✅ Successfully authenticated as user@company.com
   Organization: Acme Corp
   Plan: Enterprise
   
You can now use cloud features:
   - azath push          Sync scan results
   - Dashboard: https://cloud.azath.sh

════════════════════════════════════════════════════════════
```

### API Key (CI/CD)

For non-interactive environments:

```bash
export AZATH_API_KEY="azath_api_xxx"
azath login
```

## Post-Login Features

Once authenticated, you can:

### Sync Scan Results

```bash
# Scan and sync to dashboard
azath scan-all --push

# Or use the push command
azath push
```

### View Organization Info

```bash
azath org info
```

### Configure Project

```bash
azath project set my-project
```

## Configuration

After login, credentials are stored in:

```
~/.config/azath/credentials
```

With permissions `0600` (user read/write only).

## Environment Variables

| Variable | Description |
|----------|-------------|
| `AZATH_API_KEY` | API key for authentication |
| `AZATH_HOST` | Custom cloud host URL |
| `AZATH_PROJECT_ID` | Default project identifier |

## CI/CD Authentication

### GitHub Actions

```yaml
- name: Login to Azath
  env:
    AZATH_API_KEY: ${{ secrets.AZATH_API_KEY }}
  run: azath login
```

### GitLab CI

```yaml
secret_scan:
  variables:
    AZATH_API_KEY: $AZATH_API_KEY
  script:
    - azath login
    - azath scan-all --push
```

### Generic

```bash
#!/bin/bash
export AZATH_API_KEY="${AZATH_API_KEY}"
azath login
azath scan-all --push
```

## Troubleshooting

### "Authentication failed"

Check your API key:

```bash
echo $AZATH_API_KEY | head -c 20
```

### "Invalid API key format"

API keys should start with `azath_api_`:

```bash
# Good
azath_api_abc123...

# Bad
abc123...
```

### "Subscription required"

Verify your subscription status:

```bash
azath account status
```

### Session Expired

Re-authenticate:

```bash
azath logout
azath login
```

## Security Notes

- API keys have the same permissions as your account
- Store keys in environment variables or secret managers
- Rotate keys regularly
- Use service accounts for CI/CD
- Never commit API keys to repositories

## See Also

- [azath push](push.md) — Push scan results to cloud
- [Cloud Dashboard](https://cloud.azath.sh)
- [API Documentation](../api.md)
