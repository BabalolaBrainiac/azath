# 🏰 Azath

> *Named after the Azath Houses from Malazan Book of the Fallen — ancient structures that trap and contain dangerous powers.*

**The blazing-fast secret scanner that protects your code before secrets escape.**

[![GitHub release](https://img.shields.io/github/v/release/azathsh/azath?style=flat-square)](https://github.com/azathsh/azath/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/azathsh/azath?style=flat-square)](https://goreportcard.com/report/github.com/azathsh/azath)

```
┌─────────────────────────────────────────────────────────┐
│  🔒 AZATH v0.3.0                                        │
│  Secret Scanner - Protecting your code from leaks       │
├─────────────────────────────────────────────────────────┤
│  ✓ 156 files scanned  •  149 safe  •  7 with issues     │
│  Completed in 24ms                                      │
└─────────────────────────────────────────────────────────┘
```

**[📖 Documentation](https://azath.sh/docs)** • **[🚀 Quick Start](#quick-start)** • **[💰 Pricing](https://azath.sh/pricing)** • **[💬 Discord](https://discord.gg/azath)**

</div>

---

## ✨ Why Azath?

Every day, thousands of API keys, database passwords, and private tokens are accidentally committed to public repositories. Azath is your **last line of defense** — catching secrets **before** they leave your machine.

### The Problem

- 🔴 **GitHub scans** find thousands of exposed API keys daily
- 🔴 **AI coding assistants** can accidentally commit sensitive files  
- 🔴 **"Vibe coding"** moves fast — secrets slip through code review
- 🔴 **One leaked secret** can cost your company millions

### The Solution

Azath scans every commit in **milliseconds**, with **100+ detection patterns** and **semantic analysis** that understands context. It integrates seamlessly with your workflow through git hooks, IDE extensions, and CI/CD pipelines.

---

## 🚀 Quick Start (30 Seconds)

```bash
# 1. Install Azath (macOS/Linux)
curl -sSL https://azath.sh/install.sh | sh

# 2. Navigate to your repository
cd my-project

# 3. Initialize git hooks
azath init

# 4. That's it! Every commit is now protected
```

**[See all installation methods →](installation.md)**

---

## 🎯 What It Detects

### 100+ Patterns Across 12 Categories

| Category | Examples | Count |
|----------|----------|-------|
| **🤖 AI/ML** | OpenAI, Anthropic, Google AI, Hugging Face | 8+ |
| **☁️ Cloud** | AWS, Azure, GCP, Oracle Cloud | 12+ |
| **🔐 Auth** | JWT, OAuth, Bearer tokens, API keys | 15+ |
| **💳 Payments** | Stripe, PayPal, Square, Adyen | 8+ |
| **📡 Communication** | Twilio, SendGrid, Slack, Discord | 10+ |
| **🗄️ Databases** | PostgreSQL, MySQL, MongoDB, Redis | 6+ |
| **🔑 Version Control** | GitHub, GitLab, Bitbucket | 5+ |
| **🐳 Infrastructure** | Docker, Kubernetes, Terraform | 20+ |
| **📊 Monitoring** | Datadog, Sentry, New Relic | 6+ |
| **📋 SaaS** | Notion, Linear, Supabase, Vercel | 10+ |
| **🔒 Files** | .pem, .key, .env, credentials.json | 15+ |
| **🧠 Semantic** | Hardcoded passwords, secrets by variable name | 10+ |

### Detection Features

- ✅ **Pattern Matching** — Regex patterns for known secret formats
- ✅ **Semantic Analysis** — Detects secrets by variable names (`password`, `api_key`)
- ✅ **Entropy Detection** — Catches high-randomness strings
- ✅ **Config File Parsing** — Deep scans JSON, YAML, TOML, .env, XML
- ✅ **Low False Positives** — Smart filtering of examples and placeholders

---

## 📊 Sample Output

```
  ╭─────────────────────────────────────────╮
  │  🔒  AZATH  Secret Scanner             │
  ╰─────────────────────────────────────────╯

  Scanning /Users/dev/myproject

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

---

## 💎 Feature Comparison

| Feature | Core (Free) | Pro ($10/mo) | Enterprise ($49/mo) |
|---------|:-----------:|:------------:|:-------------------:|
| **Secret Scanning** | ✅ Unlimited | ✅ Unlimited | ✅ Unlimited |
| **Git Pre-commit Hooks** | ✅ | ✅ | ✅ |
| **100+ Detection Patterns** | ✅ | ✅ | ✅ |
| **MCP/Claude Integration** | ✅ Local | ✅ Cloud | ✅ Cloud |
| **Custom Patterns** | ❌ | ✅ | ✅ |
| **AI-Powered Detection** | ❌ | ✅ | ✅ |
| **PDF/Doc Scanning** | ❌ | ✅ | ✅ |
| **Cloud Dashboard** | ❌ | ✅ | ✅ |
| **History Tracking** | ❌ | ✅ | ✅ |
| **CI/CD Integration** | ❌ | ❌ | ✅ |
| **Policy Management** | ❌ | ❌ | ✅ |
| **Audit Logs** | ❌ | ❌ | ✅ |
| **SSO/SAML** | ❌ | ❌ | ✅ |
| **Self-Hosted** | ❌ | ❌ | ✅ |
| **Priority Support** | Community | Email | Dedicated |

**[View full pricing →](https://azath.sh/pricing)**

---

## 🛠️ Core Commands

```bash
# Initialize git hooks (run once per repo)
azath init

# Scan staged files before commit
azath scan

# Deep scan entire directory
azath scan-all ./src

# Check specific file or directory
azath check config.json

# Real-time file watching
azath watch ./src

# Start MCP server for Claude
azath mcp
```

**[View command reference →](commands/)**

---

## 🔧 Configuration

Create a `.azath.yml` in your repository root:

```yaml
# Files/directories to ignore
ignore:
  - "**/test/**"
  - "**/*_test.go"
  - "**/testdata/**"
  - "**/fixtures/**"

# Custom patterns for your organization (Pro+)
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"

# Known safe patterns to skip
allowlist:
  - "sk-example-key-for-documentation"
  - "AKIAEXAMPLE1234567890"
```

**[View configuration reference →](configuration.md)**

---

## 🏢 Trusted By

> "Azath caught a production database password that would have leaked in a commit. Saved us from a potential data breach."
> — **Engineering Lead**, FinTech Startup

> "The semantic detection is brilliant — found hardcoded secrets in variable names that other scanners missed."
> — **Security Engineer**, SaaS Company

> "We deployed Azath across 200+ repos in a day. The CI/CD integration is seamless."
> — **DevOps Manager**, Enterprise

---

## 📚 Documentation

- **[Getting Started](getting-started.md)** — Your first 5 minutes with Azath
- **[Installation](installation.md)** — All platforms and methods
- **[Configuration](configuration.md)** — Complete reference
- **[Commands](commands/)** — Detailed command documentation
- **[Patterns](patterns.md)** — All 100+ detection patterns
- **[CI/CD Integration](ci-cd/)** — GitHub Actions, GitLab CI, etc.
- **[Troubleshooting](troubleshooting.md)** — Common issues and solutions
- **[API Reference](api.md)** — Pro/Enterprise API documentation

---

## 🤝 Integrations

### AI Assistants
- **[Claude Desktop](integrations/claude-desktop.md)** — MCP server for real-time scanning
- **[VS Code](integrations/vscode.md)** — Extension (coming soon)
- **[JetBrains](integrations/jetbrains.md)** — Plugin (coming soon)

### CI/CD Platforms
- **[GitHub Actions](ci-cd/github-actions.md)**
- **[GitLab CI](ci-cd/gitlab-ci.md)**
- **[CircleCI](ci-cd/circleci.md)**
- **[Jenkins](ci-cd/jenkins.md)**
- **[Azure DevOps](ci-cd/azure-devops.md)**

### Pre-commit Framework
- **[pre-commit](integrations/pre-commit.md)** — Integration with pre-commit framework

---

## 🌟 Star History

[![Star History Chart](https://api.star-history.com/svg?repos=azathsh/azath&type=Date)](https://star-history.com/#azathsh/azath&Date)

---

## 🤔 FAQ

**Q: Is Azath really free?**  
A: Yes! The Core tier is completely free and open source. Pro and Enterprise add advanced features for teams.

**Q: Does Azath send my code to the cloud?**  
A: No. Core tier scans are 100% local. Pro tier only syncs metadata to the cloud dashboard if you enable it.

**Q: Can I use Azath in CI/CD?**  
A: Yes, Enterprise tier includes CI/CD integrations. Core tier can run in CI but without enterprise features.

**Q: How is this different from TruffleHog or GitLeaks?**  
A: Azath focuses on developer experience — semantic detection, real-time watching, AI assistant integration, and beautiful output.

**[View all FAQs →](https://azath.sh/faq)**

---

## 🤝 Contributing

We welcome contributions! See [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines.

---

## 📜 License

MIT License — see [LICENSE](../LICENSE) for details.

---

<div align="center">

**[🏰 Azath](https://azath.sh)** — *Containing the dangerous powers since 2024*

*[The Azath Houses are the physical manifestation of the will of the universe to contain that which threatens it.]* — Malazan Book of the Fallen

</div>
