---
description: Complete reference for all 100+ secret detection patterns in Azath. Learn what secrets are detected and how to handle them.
keywords: secret patterns, api key detection, password detection, credential scanning, azath patterns
---

# Secret Patterns Reference

Azath detects 100+ types of secrets across 12 categories. This reference documents every pattern, its severity, and how to handle detections.

---

## Pattern Categories

| Category | Patterns | Description |
|----------|----------|-------------|
| [AI/ML](#aiml) | 8+ | AI platform API keys |
| [Cloud](#cloud-providers) | 12+ | AWS, Azure, GCP credentials |
| [Authentication](#authentication) | 15+ | JWT, OAuth, tokens |
| [Payments](#payments) | 8+ | Stripe, PayPal, Square |
| [Communication](#communication) | 10+ | Twilio, SendGrid, Slack |
| [Databases](#databases) | 6+ | Connection strings |
| [Version Control](#version-control) | 5+ | GitHub, GitLab tokens |
| [Infrastructure](#infrastructure) | 20+ | Docker, K8s, Terraform |
| [Monitoring](#monitoring) | 6+ | Datadog, Sentry |
| [SaaS Platforms](#saas-platforms) | 10+ | Notion, Linear, etc. |
| [Files](#sensitive-files) | 15+ | Certificates, keys |
| [Semantic](#semantic-patterns) | 10+ | Variable-based detection |

---

## AI/ML

### OpenAI API Key

```
Pattern: sk-[a-zA-Z0-9]{20,}
Example: sk-abc123def456ghi789jkl012mno345pq
Severity: Critical
```

**Remediation:**
```bash
# Bad
api_key = "sk-abc123..."

# Good
api_key = os.environ["OPENAI_API_KEY"]
```

### Anthropic API Key

```
Pattern: sk-ant-[a-zA-Z0-9\-_]{90,}
Example: sk-ant-api03-abc123... (90+ chars)
Severity: Critical
```

### Google AI API Key

```
Pattern: AIza[0-9A-Za-z\-_]{35}
Example: AIzaSyDdI0hCZtE6vySjMm-WEfRq3CPzqKqqsHI
Severity: Critical
```

### Hugging Face Token

```
Pattern: hf_[a-zA-Z0-9]{34,}
Example: hf_abcdefghijklmnopqrstuvwxyz1234567890
Severity: High
```

### Replicate API Token

```
Pattern: r8_[a-zA-Z0-9]{20,}
Example: r8_abcdefghij1234567890
Severity: High
```

### Cohere API Key

```
Pattern: Detected via Generic API Key pattern
Note: Removed overly broad dedicated pattern in v0.2.0
Severity: High
```

---

## Cloud Providers

### AWS Access Key ID

```
Pattern: AKIA[0-9A-Z]{16}
Example: AKIAIOSFODNN7EXAMPLE
Severity: Critical
```

### AWS Secret Access Key

```
Pattern: (?i)aws_secret_access_key['"\s]*[:=]['"\s]*[a-zA-Z0-9/+]{40}
Example: aws_secret_access_key = wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
Severity: Critical
```

### Azure Storage Key

```
Pattern: (?i)(AccountKey|azure[_-]?storage[_-]?key)['"\s]*[:=]['"\s]*[a-zA-Z0-9+/=]{86,}
Severity: Critical
```

### GCP Service Account

```
Pattern: "type":\s*"service_account"
Description: GCP Service Account JSON detected
Severity: Critical
```

---

## Authentication

### JWT Token

```
Pattern: eyJ[a-zA-Z0-9_-]*\.eyJ[a-zA-Z0-9_-]*\.[a-zA-Z0-9_-]*
Example: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Severity: High
```

**Note:** Detects JWT structure, not necessarily valid tokens.

### Bearer Token

```
Pattern: (?i)bearer\s+[a-zA-Z0-9\-_.]{20,}
Example: Authorization: Bearer eyJhbGci...
Severity: High
```

### Basic Auth

```
Pattern: (?i)basic\s+[a-zA-Z0-9+/=]{20,}
Example: Authorization: Basic dXNlcjpwYXNz
Severity: Critical
```

---

## Payments

### Stripe Live Key

```
Pattern: sk_live_[a-zA-Z0-9]{24,}
Example: sk_live_EXAMPLE_KEY_123456789012345
Severity: Critical
```

### Stripe Test Key

```
Pattern: sk_test_[a-zA-Z0-9]{24,}
Example: sk_test_abcdefghijklmnopqrstuvwxyz
Severity: Medium
```

### PayPal Client ID

```
Pattern: (?i)paypal[_-]?(client[_-]?id|secret)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_]{20,}
Severity: Critical
```

### Square Access Token

```
Pattern: sq0[a-z]{3}-[a-zA-Z0-9\-_]{22,}
Example: sq0atp-abcdefghijklmnopqrstu
Severity: Critical
```

---

## Communication

### Twilio API Key

```
Pattern: SK[a-f0-9]{32}
Example: SK1234567890abcdef1234567890abcd
Severity: Critical
```

### Twilio Account SID

```
Pattern: AC[a-zA-Z0-9]{32}
Example: AC1234567890abcdef1234567890abcd
Severity: High
```

### Twilio Auth Token

```
Pattern: (?i)twilio[_-]?(auth[_-]?token|token)['"\s]*[:=]['"\s]*[a-f0-9]{32}
Severity: Critical
```

### SendGrid API Key

```
Pattern: SG\.[a-zA-Z0-9\-_]{22}\.[a-zA-Z0-9\-_]{43}
Example: SG.xxxxxxx.yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy
Severity: Critical
```

### Slack Token

```
Pattern: xox[baprs]-[0-9]{10,13}-[0-9]{10,13}[a-zA-Z0-9-]*
Example: xoxb-EXAMPLE-TOKEN-123456789012-1234567890123
Severity: Critical
```

### Discord Token

```
Pattern: (?i)(discord[_-]?token|bot[_-]?token)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_.]{50,}
Severity: High
```

---

## Databases

### PostgreSQL Connection String

```
Pattern: postgres(?:ql)?://[^:]+:[^@]+@[^/]+/[^\s'"]+
Example: postgresql://user:password@localhost:5432/dbname
Severity: Critical
```

### MySQL Connection String

```
Pattern: mysql://[^:]+:[^@]+@[^/]+/[^\s'"]+
Example: mysql://user:password@localhost:3306/dbname
Severity: Critical
```

### MongoDB Connection String

```
Pattern: mongodb(\+srv)?://[^:]+:[^@]+@[^\s'"]+
Example: mongodb+srv://user:password@cluster.mongodb.net/db
Severity: Critical
```

### Redis URL

```
Pattern: redis://[^:]*:[^@]+@[^\s'"]+
Example: redis://:password@localhost:6379/0
Severity: Critical
```

---

## Version Control

### GitHub Token

```
Pattern: gh[pousr]_[a-zA-Z0-9]{36,}
Examples:
  - ghp_xxx (Personal Access)
  - gho_xxx (OAuth)
  - ghu_xxx (User-to-server)
  - ghs_xxx (Server-to-server)
  -ghr_xxx (Refresh)
Severity: Critical
```

### GitHub OAuth App

```
Pattern: github_pat_[a-zA-Z0-9]{22}_[a-zA-Z0-9]{59}
Severity: Critical
```

### GitLab Token

```
Pattern: glpat-[a-zA-Z0-9\-_]{20,}
Example: glpat-xxxxxxxxxxxxxxxxxxxx
Severity: Critical
```

### Bitbucket Token

```
Pattern: (?i)bitbucket[_-]?(token|secret|key)['"\s]*[:=]['"\s]*[a-zA-Z0-9\-_]{20,}
Severity: Critical
```

---

## Infrastructure

### Private Key

```
Pattern: -----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP )?PRIVATE KEY-----
Files: *.pem, *.key, id_rsa, id_dsa, id_ecdsa, id_ed25519
Severity: Critical
```

### Kubernetes Secret

```
Pattern: (?i)stringData:\s*\n\s+[a-zA-Z_-]+:\s*[^\n]{8,}
Severity: Critical
```

### Docker ENV Secret

```
Pattern: (?i)ENV\s+(PASSWORD|SECRET|API_KEY|TOKEN|PRIVATE_KEY)\s*=?\s*[^\n]{8,}
Example: ENV API_KEY=secret_value
Severity: Critical
```

### Terraform Sensitive Value

```
Pattern: (?i)(password|secret|key|token)\s*=\s*"[^"]{8,}"
Severity: High
```

### NPM Token

```
Pattern: npm_[a-zA-Z0-9]{36}
Example: npm_abcdefghijklmnopqrstuvwxyz123456
Severity: Critical
```

---

## Monitoring

### Datadog API Key

```
Pattern: (?i)(dd[_-]?api[_-]?key|datadog[_-]?api[_-]?key)['"\s]*[:=]['"\s]*['"]?[a-f0-9]{32}['"]?
Severity: High
```

### Sentry DSN

```
Pattern: https://[a-f0-9]{32}@[a-z0-9]+\.ingest\.sentry\.io
Example: https://abc123@sentry.io/123456
Severity: High
```

### Mailgun API Key

```
Pattern: key-[0-9a-zA-Z]{32}
Example: key-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
Severity: Critical
```

---

## SaaS Platforms

### Notion Token

```
Pattern: secret_[A-Za-z0-9]{43}
Example: secret_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
Severity: High
```

### Linear API Key

```
Pattern: lin_api_[A-Za-z0-9]{40}
Example: lin_api_EXAMPLE_KEY_123456789012345678901234567890
Severity: High
```

### Supabase Key

```
Pattern: sbp_[a-f0-9]{40}
Example: sbp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
Severity: Critical
```

### Postman API Key

```
Pattern: PMAK-[a-f0-9]{24}-[a-f0-9]{34}
Example: PMAK-xxxxxxxxxxxxxxxxxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
Severity: High
```

### Vercel Token

```
Pattern: (?i)vercel[_-]?token['"\s]*[:=]['"\s]*['"]?[A-Za-z0-9]{24}['"]?
Severity: High
```

### PyPI Token

```
Pattern: pypi-[A-Za-z0-9-_]{50,}
Example: pypi-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
Severity: Critical
```

---

## Sensitive Files

| Pattern | Description | Severity |
|---------|-------------|----------|
| `*.pem` | PEM certificate/key file | Critical |
| `*.key` | Private key file | Critical |
| `*.p12` | PKCS#12 certificate bundle | Critical |
| `*.pfx` | PKCS#12 certificate bundle | Critical |
| `*.keystore` | Java keystore file | Critical |
| `*.jks` | Java keystore file | Critical |
| `*.ppk` | PuTTY private key | Critical |
| `id_rsa` | SSH private key | Critical |
| `id_dsa` | SSH private key | Critical |
| `id_ecdsa` | SSH private key | Critical |
| `id_ed25519` | SSH private key | Critical |
| `.env` | Environment file | High |
| `.env.local` | Local environment file | High |
| `.env.production` | Production environment file | Critical |
| `.env.staging` | Staging environment file | High |
| `credentials.json` | Credentials file | Critical |
| `service-account*.json` | GCP service account | Critical |
| `*-credentials.json` | Credentials file | Critical |
| `.npmrc` | NPM config (may contain tokens) | High |
| `.pypirc` | PyPI config (may contain tokens) | High |
| `.docker/config.json` | Docker config (may contain auth) | High |
| `*.htpasswd` | HTTP password file | Critical |
| `.netrc` | Network credentials file | Critical |
| `wp-config.php` | WordPress config | High |
| `settings.py` | Django settings (check for secrets) | Medium |
| `config.php` | PHP config file | Medium |
| `database.yml` | Rails database config | High |
| `secrets.yml` | Secrets configuration file | Critical |
| `vault.yml` | Vault configuration | High |

---

## Semantic Patterns

### Password Assignment

```
Pattern: (?i)(password|passwd|pwd|pass)\s*[:=]\s*['"][^'"]{4,}['"]
Example: password = "mysecret123"
Severity: Critical
Category: credentials
```

### Secret Assignment

```
Pattern: (?i)(secret|secret_key|secretkey|client_secret)\s*[:=]\s*['"][^'"]{8,}['"]
Example: api_secret = "sensitive_value"
Severity: Critical
Category: credentials
```

### API Key Assignment

```
Pattern: (?i)(api[_-]?key|apikey|api[_-]?token|access[_-]?key)\s*[:=]\s*['"][a-zA-Z0-9\-_]{16,}['"]
Example: api_key = "abc123def456ghi789"
Severity: High
Category: api_keys
```

### Token Assignment

```
Pattern: (?i)(auth[_-]?token|access[_-]?token|bearer[_-]?token|session[_-]?token)\s*[:=]\s*['"][^'"]{20,}['"]
Example: auth_token = "eyJhbGciOiJIUzI1Ni..."
Severity: High
Category: tokens
```

### Database Credentials

```
Pattern: (?i)(db[_-]?(user|password|pass)|database[_-]?(user|password|pass))\s*[:=]\s*['"][^'"]+['"]
Example: db_password = "secret123"
Severity: Critical
Category: database
```

### OAuth Client Secret

```
Pattern: (?i)(client[_-]?secret|oauth[_-]?secret)\s*[:=]\s*['"][^'"]{10,}['"]
Example: client_secret = "abc123def456"
Severity: Critical
Category: oauth
```

### URL with Credentials

```
Pattern: https?://[^:]+:[^@]+@[^\s'"]+
Example: https://user:pass@api.example.com
Severity: Critical
Category: credentials
```

---

## Severity Levels

| Level | Description | Action Required |
|-------|-------------|-----------------|
| **Critical** | Production secrets, private keys | Immediate rotation |
| **High** | API keys, tokens, credentials | Rotate within 24h |
| **Medium** | Config files, internal references | Review and fix |
| **Low** | Internal IPs, test credentials | Review |
| **Info** | Documentation, examples | Optional |

---

## False Positive Handling

### Common False Positives

| Pattern | Example | Solution |
|---------|---------|----------|
| Example keys | `sk-example` | Add to allowlist |
| Test credentials | `test_password` | Add to allowlist |
| Documentation | `AKIAIOSFODNN7EXAMPLE` | Add to allowlist |
| Placeholders | `YOUR_API_KEY_HERE` | Add to allowlist |

### Adding to Allowlist

```yaml
# .azath.yml
allowlist:
  # Exact match
  - "sk-example-key"
  
  # Regex pattern
  - "^example_[a-z]+$"
  - "YOUR_.*_HERE"
  
  # Test-specific
  - "test_key_12345"
```

---

## Custom Patterns (Pro/Enterprise)

Define your own patterns:

```yaml
# .azath.yml
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"
    severity: "high"
    
  - name: "Legacy Token"
    regex: "legacy_[a-f0-9]{40}"
    description: "Legacy authentication token"
    severity: "critical"
```

### Pattern Guidelines

1. **Be specific** — Avoid overly broad patterns
2. **Test thoroughly** — Check for false positives
3. **Document clearly** — Explain what the pattern detects
4. **Use anchors** — `^` and `$` to match full strings
5. **Escape properly** — Double backslashes in YAML

---

## Pattern Updates

Azath patterns are regularly updated. Check for updates:

```bash
# Check pattern version
azath patterns version

# Update patterns
azath patterns update

# List all active patterns
azath patterns list
```

---

## Reporting Issues

If you find:
- **Missed secrets** — Report at [github.com/azathsh/azath/issues](https://github.com/azathsh/azath/issues)
- **False positives** — Include example and context
- **Pattern requests** — Describe the secret format

---

## See Also

- [Configuration](configuration.md) — Custom patterns and allowlists
- [Troubleshooting](troubleshooting.md) — False positive handling
- [API Reference](api.md) — Programmatic pattern access
