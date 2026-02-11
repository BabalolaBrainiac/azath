# 🏰 Azath

> *Named after the Azath Houses from Malazan Book of the Fallen - ancient structures that trap and contain dangerous powers.*

**Azath** is a lightweight, blazing-fast CLI tool that protects your secrets from leaking into git. It deeply scans for API keys, tokens, passwords, and credentials before they ever leave your machine.

## ✨ Features

- 🔍 **100+ Detection Patterns** - AI keys, cloud credentials, database URLs, private keys
- 🧠 **Semantic Detection** - Finds hardcoded passwords by variable names
- 📁 **Config File Parsing** - Deep scans JSON, YAML, TOML, .env, XML, INI
- 🐳 **Infrastructure Secrets** - Docker, Kubernetes, Terraform, CloudFormation
- ⚡ **Blazing Fast** - Concurrent scanning, scanned 5 files in 8ms
- 🎯 **Low False Positives** - Smart filtering of examples and placeholders
- 🔢 **Entropy Detection** - Catches high-randomness strings
- 🪝 **Git Integration** - Automatic pre-commit hooks
- 📊 **Severity Categories** - Organized output by risk level

## 🚀 Installation

```bash
# Coming soon: One-line install
curl -sSL https://azath.sh/install.sh | sh

# Or with Go
go install github.com/azathsh/azath/cmd/azath@latest
```

## 📖 Usage

### Initialize git hooks
```bash
azath init
```

### Scan staged files (pre-commit)
```bash
azath scan
```

### Deep scan entire directory
```bash
azath scan-all                    # Scan current directory
azath scan-all ./src              # Scan specific directory
azath scan-all --hidden           # Include hidden files
azath scan-all --depth 3          # Limit depth
```

### Check specific file or directory
```bash
azath check config.json           # Single file
azath check ./secrets             # Directory
```

## 🔍 What It Detects

| Category | Examples |
|----------|----------|
| **AI/ML** | OpenAI, Anthropic, Google AI, Hugging Face, Replicate |
| **Cloud** | AWS, Azure, GCP service accounts |
| **Version Control** | GitHub, GitLab, Bitbucket tokens |
| **Databases** | PostgreSQL, MySQL, MongoDB, Redis connection strings |
| **Payments** | Stripe, PayPal, Square |
| **Communication** | Twilio, SendGrid, Slack, Discord |
| **Auth** | JWTs, Bearer tokens, OAuth secrets |
| **Infrastructure** | Docker, Kubernetes, Terraform, Ansible |
| **Files** | .pem, .key, .env, credentials.json |
| **Semantic** | Variables named `password`, `secret`, `api_key` |

## 📊 Sample Output

```
🔍 Deep scanning: ./myproject
────────────────────────────────────────────────────────────

🚨 Secrets Detected:

📄 config/database.yml
────────────────────────────────────────────────────────────
  Password Assignment      pass...123!:11
  PostgreSQL Connection    post...yapp:6

📄 .env.production
────────────────────────────────────────────────────────────
  Sensitive File           .env.production
  Stripe API Key           sk_l...wxyz:8
  GitHub Token             ghp_...7890:11

════════════════════════════════════════════════════════════
📊 Summary: 5 finding(s) in 2 file(s)
   Categories: Credentials(2), API Keys(2), Files(1)

⏱️  Scan completed in 8ms
```

## ⚙️ Configuration

Create a `.azath.yml` in your repository root:

```yaml
# Files/directories to ignore
ignore:
  - "**/test/**"
  - "**/*_test.go"
  - "**/testdata/**"

# Custom patterns for your organization
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"

# Known safe patterns to skip
allowlist:
  - "sk-example-key-for-documentation"
```

## 🛡️ Why Azath?

Leaked secrets are a massive security risk:
- **GitHub scans** find thousands of exposed API keys daily
- **AI coding assistants** can accidentally commit sensitive files
- **Vibe coding** moves fast - secrets slip through

Azath is your last line of defense before secrets leave your machine.

## 📜 License

MIT License - see [LICENSE](LICENSE) for details.

---

*"The Azath Houses are the physical manifestation of the will of the universe to contain that which threatens it."* - Malazan Book of the Fallen
