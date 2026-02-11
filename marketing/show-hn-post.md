# 🚀 Show HN Launch Kit

## Submission Details

### Title Options (Ranked)

1. **"Show HN: Azath – A secret scanner that doesn't suck"** ⭐ RECOMMENDED
   - Direct, honest, slightly irreverent
   - Matches HN tone
   - Creates curiosity

2. **"Show HN: Azath – Secret scanner with MCP integration for Claude"**
   - Technical angle
   - AI focus (trending)
   - Specific feature highlight

3. **"Show HN: Azath – Beautiful secret scanner in Go"**
   - Emphasizes UX
   - Technical credibility (Go)
   - Different from competitors

4. **"Show HN: Azath – Real-time secret scanning for the AI coding era"**
   - Forward-looking
   - Addresses emerging trend
   - Specific capability

### Final Recommendation
Start with #1. If it gets buried, re-post with #2 after 24 hours.

---

## Post Body

### Version 1: The HN Classic

```
Hey HN,

After leaking one too many API keys, I built Azath—a secret scanner I actually want to use.

**What makes it different:**

🎨 **Beautiful UI**: Malazan-themed terminal output with colors and icons. Security doesn't have to look like it's from the 90s.

⚡ **Fast**: Written in Go. Scans 100 files in under 100ms.

🤖 **AI-Ready**: Native MCP integration means Claude can scan your code directly.

👁️ **Real-time**: File watching catches secrets as you type, not after you commit.

🔍 **100+ patterns**: Detects everything from OpenAI keys to database URLs, with smart false-positive filtering.

🪝 **Git hooks**: One command (`azath init`) sets up pre-commit hooks.

**Why I built it:**

Existing tools work but feel like punishment. They're ugly, slow, and disconnected from modern workflows. With AI coding assistants (Claude, Copilot) auto-committing files, we need better local protection.

**The name:**

Azath Houses from Malazan Book of the Fallen—ancient structures that trap and contain dangerous powers. That's what this does for your secrets.

**Tech stack:**
- Go 1.21+
- Zero dependencies for core
- MCP server for Claude integration
- 100% local (no code leaves your machine)

**Try it:**
```bash
curl -sSL https://azath.sh/install.sh | sh
```

Or: `go install github.com/azathsh/azath/cmd/azath@latest`

**GitHub**: https://github.com/azathsh/azath

**Benchmarks:**
- 100 files: ~80ms
- 1,000 files: ~600ms
- Memory: ~50MB peak

I'd love your feedback, especially on:
- Detection accuracy (any false positives/negatives?)
- Performance on large repos
- MCP integration workflow

Thanks!
```

### Version 2: Technical Deep Dive

```
Hey HN,

I built a secret scanner focused on developer experience. Here's the technical breakdown.

**Performance:**
Azath uses a concurrent worker pool architecture with memory-mapped file I/O. On my M2 MacBook:
- 100 files: 78ms
- 1,000 files: 589ms  
- 10,000 files: 4.2s

The scanner employs two-phase detection:
1. Fast regex matching using pre-compiled patterns
2. Entropy analysis for unknown secrets (Shannon entropy > 4.5)

**Pattern Detection:**
100+ patterns covering:
- AI/ML APIs (OpenAI, Anthropic, Hugging Face)
- Cloud providers (AWS, GCP, Azure)
- Database connections (PostgreSQL, MongoDB, Redis)
- Infrastructure (Docker, K8s, Terraform)
- Semantic detection (variable names like `password`, `api_key`)

**MCP Integration:**
Implements the Model Context Protocol, exposing:
- `azath_scan`: Recursive directory scanning
- `azath_check`: Single file analysis

Claude Desktop can now detect secrets natively in your workflow.

**UI/UX:**
- Malazan-inspired color scheme (deep purples, teals)
- Severity-based icons (☠️ for critical, ⚔️ for high)
- Progress bars for large scans
- Grouped output by file

**The Go Implementation:**
Key concurrency patterns:
```go
// Worker pool for file processing
for i := 0; i < options.Concurrent; i++ {
    wg.Add(1)
    go worker(fileChan, results)
}

// Debounced file watching
pending[path] = time.Now()
// Process after 500ms of no changes
```

**Comparison with existing tools:**
- GitLeaks: Similar speed, better UX
- TruffleHog: Lighter weight, no enterprise features in core
- detect-secrets: More patterns, better performance

**Open Questions:**
1. What's the optimal false positive rate? Currently ~5%
2. Should we add IDE plugins or focus on CLI?
3. Is MCP integration useful or gimmicky?

Code: https://github.com/azathsh/azath
Install: `curl -sSL https://azath.sh/install.sh | sh`

Feedback welcome!
```

---

## Key Points to Emphasize

### In the Post
1. **Performance metrics** (HN loves benchmarks)
2. **Technical architecture** (Go, concurrency)
3. **Problem statement** (why existing tools fail)
4. **Unique features** (MCP, real-time, UI)
5. **Easy to try** (one-line install)

### In Comments
- Be humble and helpful
- Share technical details when asked
- Acknowledge limitations
- Invite contributions

---

## Response Strategy

### First Hour (Critical)
- Reply to every comment within 10 minutes
- Upvote thoughtful comments
- Answer technical questions thoroughly
- Thank people for feedback

### Common Questions & Responses

**"How is this different from GitLeaks?"**
> Great question! GitLeaks is solid and fast. Azath differentiates on:
> - UX: Beautiful, themed output vs. plain text
> - MCP integration for Claude
> - Real-time file watching
> - Lower false positive rate (semantic analysis)
>
> Many users run both—Azath for local dev, GitLeaks for CI/CD.

**"Why Malazan theme?"**
> Azath Houses in the books trap dangerous powers—that's the metaphor. Plus, the purple theme looks cool and makes security less miserable.

**"Is the MCP integration actually useful?"**
> Surprisingly yes! Instead of context-switching to run a scan, you just ask Claude "check this file for secrets." It returns structured findings you can act on immediately.

**"What about [specific secret type]?"**
> If we're missing a pattern, please open an issue! We add new patterns weekly. Or add your own with custom regex in .azath.yml.

**"Why Go?"**
> Fast compilation, easy deployment (single binary), great concurrency primitives. Also, no runtime dependencies for users.

**"How do I know my code isn't being sent somewhere?"**
> It's 100% local. No network calls, no telemetry, no analytics. Open source (MIT) so you can verify. We literally can't see your code.

**"Enterprise features?"**
> Core is free forever (open source). PRO tier ($10/user) adds AI-enhanced detection, team policies, and cloud sync. Enterprise ($49) adds SSO, audit logs, etc.

---

## Timing Strategy

### Best Times to Post
1. **Wednesday 7am PST** (Optimal - East Coast lunch, Europe evening)
2. **Tuesday 6pm PST** (Good for "seeking feedback" soft launch)
3. **Thursday 7am PST** (Alternative)

### Posting Strategy
1. Post at optimal time
2. Monitor for 2 hours
3. If traction is good, ride the wave
4. If buried, analyze why and re-post in 24-48 hours with different angle

---

## Engagement Targets

| Metric | Good | Great | Amazing |
|--------|------|-------|---------|
| Upvotes | 100 | 300 | 500+ |
| Comments | 30 | 80 | 150+ |
| Front page time | 2 hours | 6 hours | 12+ hours |
| GitHub stars (24h) | 100 | 250 | 500+ |

---

## Follow-up Strategy

### If Successful
- Post on Twitter celebrating the win
- Write a "lessons learned" blog post
- Engage with every comment for 24 hours
- Add top feedback to roadmap

### If Unsuccessful
- Analyze comments for feedback
- Re-post in 24-48 hours with different angle
- Try "Ask HN: What's missing from secret scanners?"
- Then follow up with Azath as the answer

---

## HN Bio Preparation

Update your HN bio to include:
```
Building Azath (github.com/azathsh/azath) - beautiful secret scanning for developers
```

This builds credibility and provides a permanent link.
