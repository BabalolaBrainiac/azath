# 🎯 Azath Key Messaging Framework

## Brand Foundation

### Brand Personality
- **Voice**: Smart, helpful, slightly nerdy (Malazan references), confident but humble
- **Tone**: Technical but accessible, witty but not sarcastic
- **Values**: Developer-first, privacy-focused, open source, craftsmanship

### Origin Story
Named after the Azath Houses from *Malazan Book of the Fallen* - ancient structures that trap and contain dangerous powers. Azath does the same for your secrets.

---

## Tagline Options

### Primary Options

1. **"The secret scanner that looks better than your code"** ⭐ RECOMMENDED
   - Highlights UX differentiation
   - Memorable and shareable
   - Appeals to developer pride

2. **"Trap secrets before they escape"**
   - Direct reference to origin story
   - Action-oriented
   - Clear value proposition

3. **"Built for the AI coding era"**
   - Forward-looking
   - Addresses emerging pain point
   - Differentiates from legacy tools

### Secondary Options

4. **"Your last line of defense before secrets leave your machine"**
5. **"Beautiful secret scanning for beautiful code"**
6. **"Because leaked secrets are expensive"**
7. **"The git guardian your secrets deserve"**
8. **"Scan secrets at the speed of thought"**
9. **"Secret scanning that doesn't suck"**
10. **"Where secrets go to be contained"**

### Use Case Matrix

| Channel | Recommended Tagline | Why |
|---------|---------------------|-----|
| Product Hunt | "The secret scanner that looks better than your code" | Visual, memorable |
| Show HN | "Trap secrets before they escape" | Technical, clever |
| Reddit | "Built for the AI coding era" | Trending topic |
| LinkedIn | "Your last line of defense before secrets leave your machine" | Professional |
| Twitter | "Secret scanning that doesn't suck" | Punchy, shareable |

---

## Elevator Pitch (30 Seconds)

### Version 1: The Quick Pitch

> Azath is a secret scanner CLI that actually looks good and works with your AI workflow. It detects 100+ types of secrets—from OpenAI keys to database URLs—in under 100ms, with a beautiful terminal UI inspired by the Malazan books. Unlike other scanners that feel like 90s tools, Azath integrates seamlessly with Claude, has real-time file watching, and installs in 10 seconds.

### Version 2: The Problem/Solution

> Developers leak secrets constantly. GitHub finds thousands of exposed API keys daily, and AI coding assistants are making it worse by auto-committing sensitive files. Azath is the secret scanner built for modern development—blazing fast, beautiful UI, MCP integration for Claude, and it catches secrets before they ever leave your machine. Oh, and the core is free forever.

### Version 3: The Technical

> Azath is a Go-based secret scanner with 100+ detection patterns, semantic analysis, entropy detection, and real-time file watching. It's got pre-commit hooks, MCP server integration for AI assistants, and a unique Malazan-themed UI that makes security actually enjoyable. Scans 100 files in under 100ms.

---

## Feature Benefits Matrix

| Feature | What It Does | Benefit to User | Key Message |
|---------|--------------|-----------------|-------------|
| 100+ Detection Patterns | Detects API keys, tokens, passwords | Comprehensive coverage without configuration | "Works out of the box" |
| Beautiful UI | Colored output, Malazan theme, icons | Security doesn't have to be boring | "The only security tool you'll enjoy using" |
| MCP Integration | Claude Desktop integration | AI-assisted security scanning | "Your AI pair programmer for security" |
| Real-time Watching | File system monitoring | Catch secrets as you type | "Never commit a secret again" |
| Git Pre-commit Hooks | Automatic scanning before commit | Zero-friction security | "Set it and forget it" |
| Entropy Detection | Finds random-looking strings | Catches unknown secret types | "Even catches secrets we don't know about" |
| Semantic Detection | Analyzes variable names | Finds hardcoded passwords | "Smart enough to understand your code" |
| Config File Parsing | Deep scans YAML, JSON, .env | No secrets hide in configs | "Config files are where secrets hide" |
| Go-Powered Speed | Concurrent scanning | Doesn't slow you down | "100 files in <100ms" |
| Open Source Core | Free forever | No vendor lock-in | "Core is free, forever" |

---

## Competitive Differentiation

### Comparison Matrix

| Feature | Azath | GitLeaks | TruffleHog | detect-secrets |
|---------|-------|----------|------------|----------------|
| Beautiful UI | ✅ | ❌ | ❌ | ❌ |
| MCP/AI Integration | ✅ | ❌ | ❌ | ❌ |
| Real-time Watching | ✅ | ❌ | ❌ | ❌ |
| Pre-commit Hooks | ✅ | ✅ | ✅ | ✅ |
| Entropy Detection | ✅ | ✅ | ✅ | ✅ |
| 100+ Patterns | ✅ | ~ | ~ | ~ |
| Go Performance | ✅ | ✅ | ✅ (Python) | ❌ |
| Open Source | ✅ | ✅ | ✅ | ✅ |
| Themed Design | ✅ | ❌ | ❌ | ❌ |

### Key Differentiators

1. **UX Excellence**
   - "While others look like they were built in the 90s, Azath looks like it belongs in 2025"
   - Malazan-themed design makes security enjoyable
   - Clear, actionable output

2. **AI-Ready**
   - Native MCP integration
   - Built for Claude, Copilot, and the AI coding revolution
   - Other tools treat AI as an afterthought

3. **Real-time Protection**
   - File watching catches secrets as you type
   - Instant feedback loop
   - No waiting for git commit

4. **Developer Experience**
   - 10-second installation
   - Works immediately with zero config
   - Opinionated but flexible

---

## Objection Handling

### "I already use GitLeaks/TruffleHog"

**Response**:
> Totally fair! Azath complements your existing setup. Many users run both—Azath for real-time watching and beautiful local UX, GitLeaks for CI/CD. Plus, Azath's MCP integration means Claude can scan your code directly. Try it side-by-side for a day; you'll see the difference in speed and UX.

### "Why not just use git-secrets?"

**Response**:
> git-secrets is great for basic patterns, but it hasn't been updated in years. Azath detects 100+ modern patterns including AI keys (OpenAI, Anthropic), cloud credentials, and infrastructure secrets. Plus, you get real-time file watching, entropy detection, and a UI that doesn't make your eyes bleed.

### "Is it really necessary? I never commit secrets"

**Response**:
> Famous last words! 😄 GitHub finds thousands of exposed secrets daily, often from experienced developers. AI coding assistants (Claude, Copilot) are making it worse by auto-completing and committing files. Azath is your safety net—better to spend 10 seconds installing than hours rotating leaked keys.

### "Another tool to maintain..."

**Response**:
> Azath actually reduces maintenance:
> - Zero-config by default (works immediately)
> - Auto-updates patterns (no manual rule management)
> - Pre-commit hooks run automatically (set it and forget it)
> - 10-second install: `curl -sSL azath.sh/install.sh | sh`

### "Is my code being sent somewhere?"

**Response**:
> Absolutely not. Azath is 100% local—your code never leaves your machine. The core is open source (MIT), so you can audit every line. No telemetry, no analytics, no cloud processing. We literally can't see your code even if we wanted to.

### "What about enterprise/compliance needs?"

**Response**:
> The open source core covers most needs. For teams, we offer PRO ($10/user/month) with AI-enhanced detection, team policies, and cloud sync. Enterprise ($49/user/month) adds SSO, audit logs, and compliance reporting. But the core? Free forever.

### "Will it slow down my commits?"

**Response**:
> Azath is built in Go for speed. Benchmarks show 100 files scanned in under 100ms. The pre-commit hook adds negligible time—you won't notice it. Compare that to the hours spent rotating leaked keys!

---

## Messaging by Audience

### Individual Developers

**Pain Points**:
- Accidentally committing secrets
- Slow, ugly security tools
- Too many tools to configure

**Key Messages**:
- "10-second install, works immediately"
- "Beautiful UI you'll actually enjoy"
- "Set it and forget it"

**Channels**: Twitter, Reddit, Hacker News

### Open Source Maintainers

**Pain Points**:
- Protecting contributors from mistakes
- Managing secrets across forks
- No budget for security tools

**Key Messages**:
- "Core is free forever"
- "Protect your contributors"
- "Easy to add to any repo"

**Channels**: GitHub, Reddit (r/opensource)

### AI-Assisted Developers

**Pain Points**:
- AI suggesting insecure patterns
- Auto-committed sensitive files
- No security in AI workflow

**Key Messages**:
- "Built for the AI coding era"
- "Claude can scan your code directly"
- "Your AI pair programmer for security"

**Channels**: Twitter, AI communities, Discord

### Security-Conscious Indie Hackers

**Pain Points**:
- One mistake could kill their startup
- Can't afford expensive security tools
- Need something that just works

**Key Messages**:
- "Your last line of defense"
- "Free core, paid features when you grow"
- "Catch secrets before they cost you"

**Channels**: Indie Hackers, Twitter, Product Hunt

### Consultants/Agencies

**Pain Points**:
- Multiple client projects to protect
- Need professional reporting
- Reputation risk from leaked secrets

**Key Messages**:
- "Protect every client project"
- "Professional security for freelancers"
- "One tool, unlimited repos"

**Channels**: LinkedIn, Twitter

---

## Messaging Do's and Don'ts

### ✅ Do
- Use Malazan references (for fans, it's delightful)
- Be technical and specific
- Show, don't tell (demos > claims)
- Admit limitations honestly
- Celebrate the community

### ❌ Don't
- Fear-monger about security
- Trash competitors directly
- Overpromise AI capabilities
- Ignore feedback
- Use generic marketing speak

---

## Key Terms & Vocabulary

### Brand Terms
- **Trapped** (not "detected"): "Secrets trapped"
- **Contain** (not "protect"): "Contain dangerous powers"
- **Warren**: Reference to Malazan magic system
- **Azath House**: The origin metaphor

### Technical Terms
- Secret scanning (not "credential scanning")
- Pre-commit hooks
- Entropy detection
- MCP (Model Context Protocol)
- File watching

### Avoid
- "Cybersecurity" (too enterprise)
- "Solution" (too salesy)
- "Platform" (we're a tool)
- "AI-powered" (overused, be specific)
