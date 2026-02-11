# ❓ FAQ Section

## General Questions

### What is Azath?
Azath is a secret scanner CLI tool that detects API keys, passwords, tokens, and other sensitive data in your code. It's designed to be fast, beautiful, and easy to use—with features like real-time file watching, AI integration, and pre-commit hooks.

### Why is it called Azath?
Named after the Azath Houses from *Malazan Book of the Fallen*—ancient structures that trap and contain dangerous powers. That's what Azath does for your secrets.

### Is Azath free?
The core is completely free and open source (MIT license). We offer PRO and Enterprise tiers with additional features for teams who need them.

---

## Installation & Setup

### How do I install Azath?
**Quick install (macOS/Linux):**
```bash
curl -sSL https://azath.sh/install.sh | sh
```

**With Go:**
```bash
go install github.com/azathsh/azath/cmd/azath@latest
```

**Homebrew** (coming soon):
```bash
brew install azath
```

### What are the system requirements?
- macOS 10.15+ or Linux (Windows via WSL)
- Go 1.21+ (if building from source)
- 50MB RAM minimum

### How do I set up pre-commit hooks?
```bash
cd your-project
azath init
```

This installs a pre-commit hook that scans staged files before each commit.

---

## Usage

### How do I scan my project?
```bash
# Scan entire directory
azath scan-all

# Scan specific directory
azath scan-all ./src

# Scan staged files (pre-commit)
azath scan

# Check single file
azath check config.json
```

### What types of secrets does Azath detect?
- AI/ML API keys (OpenAI, Anthropic, Google AI, Hugging Face)
- Cloud credentials (AWS, GCP, Azure)
- Database connections (PostgreSQL, MongoDB, Redis, MySQL)
- Payment processors (Stripe, PayPal, Square)
- Communication services (Slack, Discord, Twilio)
- Authentication tokens (JWT, OAuth, Bearer tokens)
- Private keys (SSH, PGP, RSA)
- Infrastructure configs (Docker, Kubernetes, Terraform)

### How accurate is the detection?
Azath uses multiple techniques for high accuracy:
- 100+ specific regex patterns
- Entropy analysis for unknown secrets
- Semantic detection (analyzing variable names)
- Smart false-positive filtering

Typical accuracy is ~95% with proper configuration.

---

## Privacy & Security

### Is my code sent to your servers?
**Absolutely not.** Azath is 100% local. Your code never leaves your machine. We have no servers to receive it, and the code is open source so you can verify this.

### Does Azath collect telemetry or analytics?
No. Azath collects zero data. No usage statistics, no error reports, no analytics. We're privacy-first by design.

### How can I trust Azath with my code?
1. The code is open source (MIT)—audit every line
2. It works offline with no network calls
3. Zero telemetry or data collection
4. Active community reviewing the code

### Can I use Azath for proprietary/closed-source projects?
Yes! The MIT license allows commercial use. Your proprietary code stays on your machine.

---

## AI Integration

### What is MCP integration?
MCP (Model Context Protocol) is a standard for AI assistants to interact with tools. Azath's MCP server allows Claude Desktop to scan your code directly.

### How do I set up Claude integration?
1. Enable MCP in Azath settings
2. Add to your Claude Desktop config:
```json
{
  "mcpServers": {
    "azath": {
      "command": "azath",
      "args": ["mcp"]
    }
  }
}
```
3. Ask Claude to scan your code!

### Does it work with other AI assistants?
Currently optimized for Claude via MCP. Copilot and other assistants can use the CLI directly. We're exploring additional integrations.

---

## Features

### What is real-time file watching?
Azath can monitor your files as you work and alert you immediately when secrets are detected—before you even save or commit.

```bash
azath watch
```

### Can I add custom patterns?
Yes! Create a `.azath.yml` file in your project root:

```yaml
custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key"
```

### How do I reduce false positives?
1. Use an allowlist for known safe patterns:
```yaml
allowlist:
  - "sk-example-key-for-documentation"
  - "test-api-key-123"
```

2. Upgrade to PRO for AI-enhanced detection (80% fewer false positives)

3. Adjust entropy thresholds in settings

### Does Azath work in CI/CD?
The CORE version works via exit codes:
```bash
azath scan-all || exit 1
```

Enterprise tier includes native CI/CD integrations with GitHub Actions, GitLab CI, and more.

---

## Troubleshooting

### Azath isn't finding a secret I know exists
1. Check if the pattern is in our database: `azath patterns list`
2. Add a custom pattern in `.azath.yml`
3. Report the missing pattern on GitHub

### Too many false positives
1. Add false positives to your allowlist
2. Adjust sensitivity: `azath scan-all --low-sensitivity`
3. Upgrade to PRO for AI-enhanced filtering

### Pre-commit hook is too slow
- Azath typically scans in <100ms
- If slower, check for very large files
- Use `--staged-only` flag for pre-commit

### Windows support?
Currently macOS and Linux only. Windows support via WSL works great. Native Windows support is on the roadmap.

---

## Comparison

### How does Azath compare to GitLeaks?
| Feature | Azath | GitLeaks |
|---------|-------|----------|
| Speed | ⚡ Fast | ⚡ Fast |
| UI | ✅ Beautiful | ❌ Plain |
| AI Integration | ✅ Yes | ❌ No |
| Real-time watching | ✅ Yes | ❌ No |
| Price | Free/Paid | Free |

Many users run both—Azath for local development, GitLeaks for CI/CD.

### How does Azath compare to TruffleHog?
TruffleHog is enterprise-focused with more features for large organizations. Azath prioritizes developer experience and local workflows.

### Should I replace my existing scanner?
Not necessarily. Azath complements existing tools:
- Use Azath for local development (better UX)
- Keep existing tools for CI/CD (if working well)
- Run both for defense in depth

---

## Contributing & Support

### How can I contribute?
- Star the repo on GitHub
- Report bugs and request features
- Submit pull requests
- Spread the word!

GitHub: https://github.com/azathsh/azath

### Where can I get help?
- **Discord**: [link] (fastest response)
- **GitHub Issues**: For bugs and features
- **Email**: support@azath.sh (PRO/Enterprise)

### How do I report a bug?
1. Check existing issues first
2. Create a new issue with:
   - Azath version (`azath --version`)
   - Operating system
   - Steps to reproduce
   - Expected vs actual behavior

### Is there a roadmap?
Yes! View it on GitHub: https://github.com/azathsh/azath/projects/1

---

## Business & Licensing

### What license is Azath under?
Core: MIT License (free for personal and commercial use)

### Can I use Azath at work?
Yes! The MIT license allows commercial use. For team features, check out PRO or Enterprise tiers.

### Do you offer refunds?
30-day money-back guarantee for PRO and Enterprise, no questions asked.

### How do I upgrade or cancel?
Manage your subscription at https://azath.sh/account or email billing@azath.sh

---

## Still have questions?

Join our [Discord community](link) or email [support@azath.sh](mailto:support@azath.sh)

[🚀 Install Now]  [⭐ Star on GitHub]
