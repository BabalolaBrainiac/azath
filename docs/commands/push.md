---
description: Push scan results to Azath Cloud dashboard. Pro and Enterprise feature for tracking and analytics.
keywords: azath push, cloud sync, dashboard sync, scan results, pro features
---

# azath push (Pro/Enterprise)

Push scan results to Azath Cloud dashboard.

> 🔒 **Pro/Enterprise Feature**
> This command requires an active Pro or Enterprise subscription and authentication.

## Synopsis

```
azath push [flags]
azath push --scan-id <id>
```

## Description

The `push` command synchronizes scan results to your Azath Cloud dashboard, enabling:

- Historical tracking of security findings
- Team visibility into scan results
- Trend analysis and reporting
- Compliance documentation
- Automated remediation workflows

## Prerequisites

You must be authenticated:

```bash
azath login
```

## Usage

### Push Last Scan Results

```bash
azath scan-all
azath push
```

### Scan and Push in One Command

```bash
azath scan-all --push
```

### Push Specific Scan

```bash
azath push --scan-id abc-123-def
```

## Flags

| Flag | Description |
|------|-------------|
| `--scan-id` | Push specific scan by ID |
| `--project` | Override project ID |
| `--branch` | Override branch name |
| `--commit` | Override commit SHA |
| `--help` | Show help |

## Output

### Successful Push

```
📤 Pushing scan results to Azath Cloud...

Scan ID:     scan_abc123def456
Project:     my-project
Branch:      main
Commit:      a1b2c3d

Findings:
   Critical:  0
   High:      2
   Medium:    5
   Low:       3

✅ Successfully pushed to dashboard
   View at: https://cloud.azath.sh/projects/my-project/scans/scan_abc123def456
```

### Push with Warnings

```
📤 Pushing scan results...

⚠️  Warning: 2 high-severity secrets detected
   These have been flagged in the dashboard.

✅ Push completed
```

## Configuration

### Project Mapping

In `.azath.yml`:

```yaml
cloud:
  enabled: true
  project_id: my-project
  sync_findings: true
```

### Environment Variables

| Variable | Description |
|----------|-------------|
| `AZATH_PROJECT_ID` | Default project identifier |
| `AZATH_AUTO_PUSH` | Auto-push on scan (true/false) |

## CI/CD Integration

### GitHub Actions

```yaml
name: Security Scan
on: [push, pull_request]

jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: azathsh/azath-action@v1
        with:
          api-key: ${{ secrets.AZATH_API_KEY }}
          
      - name: Scan and push
        run: azath scan-all --push
        env:
          AZATH_PROJECT_ID: ${{ github.repository }}
```

### GitLab CI

```yaml
secret_scan:
  image: azathsh/azath:latest
  script:
    - azath login
    - azath scan-all --push
  variables:
    AZATH_API_KEY: $AZATH_API_KEY
    AZATH_PROJECT_ID: $CI_PROJECT_PATH
```

### Jenkins

```groovy
stage('Security Scan') {
    steps {
        withCredentials([string(credentialsId: 'azath-api-key', variable: 'AZATH_API_KEY')]) {
            sh 'azath login'
            sh 'azath scan-all --push'
        }
    }
}
```

## Dashboard Features

After pushing, view in the dashboard:

### Scan Details

- Full list of findings
- Severity breakdown
- File locations
- Suggested fixes

### Historical Trends

- Findings over time
- Mean time to resolution
- Team performance metrics

### Compliance

- SOC2 reports
- Audit trails
- Policy compliance

## Auto-Push Configuration

Enable automatic pushing:

```yaml
# .azath.yml
cloud:
  enabled: true
  sync_findings: true
  project_id: my-project
```

Or via environment:

```bash
export AZATH_AUTO_PUSH=true
```

## Troubleshooting

### "Not authenticated"

```bash
azath login
```

### "Project not found"

Verify project ID:

```bash
azath org projects
```

### "Rate limit exceeded"

Wait before retrying or upgrade plan:

```bash
# Check rate limits
azath account limits
```

### Push Fails Silently

Check logs:

```bash
azath push --verbose
```

## Data Privacy

- Only metadata is synced (file paths, line numbers, pattern names)
- Secret values are **never** transmitted
- Data is encrypted in transit and at rest
- SOC2 Type II compliant

## See Also

- [azath login](login.md) — Authenticate with cloud
- [Cloud Dashboard](https://cloud.azath.sh)
- [API Documentation](../api.md)
