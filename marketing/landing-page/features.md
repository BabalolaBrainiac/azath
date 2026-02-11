# ✨ Features Section

## Section Title
```
Everything You Need for Secret Scanning
```

## Feature Grid

### 1. 🎨 Beautiful Terminal UI
**Tagline**: "Security tools don't have to be ugly"

**Description**:
Experience secret scanning with a Malazan-inspired purple theme, clear icons, and organized output. Finally, a security tool you'll enjoy using.

**Visual**: Screenshot of terminal output showing:
- Purple headers
- Severity icons (☠️ ⚔️ 🔱 📜)
- Color-coded findings
- Clean summary statistics

---

### 2. ⚡ Blazing Fast
**Tagline**: "100 files scanned in under 100ms"

**Description**:
Written in Go with concurrent worker pools and memory-mapped file I/O. Azath is faster than you can blink, so it never breaks your flow.

**Stats**:
| Files | Time |
|-------|------|
| 100 | 78ms |
| 1,000 | 589ms |
| 10,000 | 4.2s |

**Visual**: Performance benchmark chart

---

### 3. 🤖 Claude/AI Integration
**Tagline**: "Your AI pair programmer for security"

**Description**:
Native MCP (Model Context Protocol) integration means Claude can scan your code directly. Just ask "check this file for secrets"—no context switching required.

**Use Cases**:
- "Claude, scan this project for secrets"
- "Check config/database.yml before I commit"
- "Are there any API keys in this PR?"

**Visual**: Screenshot of Claude Desktop showing Azath integration

---

### 4. 👁️ Real-time File Watching
**Tagline**: "Catch secrets as you type, not after you commit"

**Description**:
Continuous file system monitoring with intelligent debouncing. Azath watches your files as you work and alerts you instantly when secrets are detected.

**Features**:
- Debounced scanning (no duplicate alerts)
- Configurable watch patterns
- Low resource mode available
- Auto-pause when needed

**Visual**: Demo showing file save → instant alert

---

### 5. 🪝 Git Pre-commit Hooks
**Tagline**: "Set it and forget it"

**Description**:
One command (`azath init`) installs pre-commit hooks that scan every commit automatically. Never commit a secret again.

**How it works**:
```bash
$ azath init
✓ Pre-commit hook installed

$ git commit -m "Add feature"
🔍 Scanning staged files...
🚨 Secret detected in config.js
   ⚔️ Stripe API Key: sk_live_...

Commit blocked. Remove secrets and try again.
```

**Visual**: Terminal recording of commit being blocked

---

### 6. 🔍 100+ Detection Patterns
**Tagline**: "Works out of the box"

**Description**:
Comprehensive detection for modern development stacks. From AI API keys to database connections, Azath catches secrets you didn't even know you had.

**Categories**:
| Category | Examples |
|----------|----------|
| AI/ML | OpenAI, Anthropic, Google AI, Hugging Face |
| Cloud | AWS, GCP, Azure, DigitalOcean |
| Databases | PostgreSQL, MongoDB, Redis, MySQL |
| Payments | Stripe, PayPal, Square |
| Communication | Slack, Discord, Twilio |
| Infrastructure | Docker, Kubernetes, Terraform |

**Visual**: Logo cloud or categorized list

---

### 7. 🧠 Smart Detection
**Tagline**: "Low false positives, high confidence"

**Description**:
Advanced detection using multiple techniques to minimize false positives while catching real secrets.

**Techniques**:
- **Pattern Matching**: 100+ pre-built regex patterns
- **Entropy Analysis**: Detects random-looking strings
- **Semantic Detection**: Analyzes variable names
- **Allowlist Support**: Skip known safe patterns

**Visual**: Diagram showing detection pipeline

---

### 8. 📁 Deep Config Scanning
**Tagline**: "No secrets hide in configs"

**Description**:
Deep scanning of configuration files where secrets often hide. Parses JSON, YAML, TOML, .env, XML, and INI files to find embedded credentials.

**Supported Formats**:
- `.env`, `.env.local`, `.env.production`
- `config.json`, `secrets.yml`, `settings.toml`
- Kubernetes YAML, Terraform HCL
- Docker Compose files

**Visual**: Example config file with secrets highlighted

---

## Comparison Section

### Azath vs. Alternatives

| Feature | Azath | GitLeaks | TruffleHog |
|---------|-------|----------|------------|
| Beautiful UI | ✅ | ❌ | ❌ |
| MCP/AI Integration | ✅ | ❌ | ❌ |
| Real-time Watching | ✅ | ❌ | ❌ |
| 100+ Patterns | ✅ | ~ | ~ |
| Open Source Core | ✅ Free | ✅ Free | ✅ Free |
| Performance | ⚡ Fast | ⚡ Fast | ⚡ Fast |

**Caption**: "Use Azath for local development, keep your existing CI/CD tools"

---

## Open Source Highlight

```
🌟 Open Source, Free Forever

Azath's core is MIT licensed and completely free.
No freemium tricks. No feature gates.
Just great secret scanning for everyone.
```

**CTA**: [View on GitHub →]
