# 📱 Reddit Campaign Strategy

## Overview

**Duration**: Week 3 (Days 15-21)  
**Goal**: Drive grassroots adoption, build community  
**Approach**: Problem/solution focused, community engagement

---

## Subreddit Strategy

### r/devops (Day 15)
**Timing**: Tuesday 9am EST  
**Post Type**: Problem/Solution

**Title**: 
```
I built a secret scanner that integrates with your workflow instead of fighting it
```

**Body**:
```
Hey r/devops,

After watching too many production incidents from leaked secrets, I built something I wish existed.

**The Problem with Current Tools**

Most secret scanners are:
- CLI tools that feel like they were built in the 90s
- CI-only (find secrets after they're committed)
- Disconnected from modern AI-assisted workflows
- A pain to configure and maintain

**What I Built**

Azath is a secret scanner designed for how we actually work:

⚡ **Fast**: Written in Go, scans 100 files in <100ms
🔍 **Comprehensive**: 100+ patterns (AI keys, cloud creds, DB connections)
👁️ **Real-time**: File watching catches secrets as you type
🤖 **AI-ready**: MCP integration for Claude Desktop
🎨 **Not ugly**: Actually pleasant terminal UI
🪝 **Git hooks**: One command to protect all commits

**DevOps-Specific Features**

- Kubernetes secret detection
- Terraform state scanning
- Docker registry auth detection
- CloudFormation template analysis
- Works in CI/CD (exit codes for pipeline failures)

**Open Source**

Core is MIT licensed and free forever. We offer PRO/Enterprise for teams who need more.

```bash
curl -sSL https://azath.sh/install.sh | sh
```

GitHub: https://github.com/azathsh/azath

**Questions for you:**

1. What's your current secret scanning workflow?
2. Where do secrets most often slip through in your pipelines?
3. What would make a scanner "just work" for your team?

Would love your feedback!
```

**Comment Strategy**:
- Engage with every comment within 1 hour
- Share specific technical details when asked
- Ask follow-up questions to encourage discussion

---

### r/golang (Day 16)
**Timing**: Wednesday 10am EST  
**Post Type**: Technical Deep Dive

**Title**:
```
Building a concurrent secret scanner in Go: Lessons learned
```

**Body**:
```
Hey r/golang,

I recently built Azath, a secret scanner CLI, and wanted to share some Go-specific learnings from the project.

**Architecture Overview**

```
File Walker → Work Queue → Worker Pool → Results Aggregator
                ↓
         Debounced Watcher (fsnotify)
```

**Concurrency Patterns Used**

1. **Worker Pool Pattern**
```go
files := make(chan string, 1000)
var wg sync.WaitGroup

for i := 0; i < workers; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for path := range files {
            findings := scanFile(path)
            // Send to aggregator
        }
    }()
}
```

2. **Debounced File Watching**
```go
type Watcher struct {
    pending   map[string]time.Time
    pendingMu sync.Mutex
}

func (w *Watcher) handleEvent(event fsnotify.Event) {
    w.pendingMu.Lock()
    w.pending[event.Name] = time.Now()
    w.pendingMu.Unlock()
}

// Separate goroutine processes after debounce threshold
```

**Performance Results**

On M2 MacBook Pro:
- 100 files: 78ms (concurrent) vs 450ms (sequential)
- 1,000 files: 589ms vs 4.2s
- Memory: ~50MB peak with 10 workers

**Optimizations That Mattered**

1. **Memory-mapped files** for large files (using `syscall.Mmap`)
2. **Pre-compiled regex** stored in `sync.Once`
3. **Atomic counters** for hot-path statistics
4. **Buffered channels** to prevent goroutine leaks

**Challenges**

1. **Cross-platform path handling**: `filepath` package saved me, but Windows symlinks were tricky
2. **Graceful shutdown**: Handling SIGINT while scanning required careful context cancellation
3. **Regex performance**: Some patterns caused catastrophic backtracking—had to optimize

**Code Quality Tools Used**

- `golangci-lint` for static analysis
- `go test -race` for race detection
- `pprof` for profiling
- `benchstat` for benchmark comparisons

**Repository**: https://github.com/azathsh/azath

**Questions:**

1. How do you handle graceful shutdown in your CLI tools?
2. Any favorite patterns for file system watchers?
3. Tips for cross-platform path handling?

Would love feedback on the code!
```

**Comment Strategy**:
- Share implementation details
- Discuss Go idioms and patterns
- Be open to code review suggestions

---

### r/security (Day 17)
**Timing**: Thursday 11am EST  
**Post Type**: Educational

**Title**:
```
How attackers find your leaked API keys (and how to stop them)
```

**Body**:
```
Hey r/security,

I see a lot of posts about leaked secrets but not many about prevention. Here's what I've learned about the attack surface.

**How Secrets Get Leaked**

1. **Git history**: Even if you delete a secret, it's in the history
2. **AI assistants**: Claude, Copilot can auto-commit sensitive files
3. **Copy-paste**: Stack Overflow answers with real credentials
4. **Environment files**: .env files committed by mistake
5. **Logs**: Secrets in error messages or debug output

**How Attackers Find Them**

Attackers use tools like:
- GitHub code search with patterns like `AKIA` (AWS keys)
- Automated scanners (TruffleHog, GitLeaks)
- Git history analysis
- Public paste sites monitoring

GitHub's secret scanning found 12.8 million exposed secrets in 2023. The average time between commit and exploitation? Under 5 minutes for high-value targets.

**Defense in Depth**

1. **Pre-commit hooks**: Scan before commit
2. **Local scanning**: Real-time file watching
3. **CI/CD scanning**: Catch what slips through
4. **Secret rotation**: Assume leaks will happen

**The Tool I Built**

Full disclosure: I built Azath (github.com/azathsh/azath) to address this. It's designed for defense in depth:

- Real-time file watching (catch secrets as you type)
- Pre-commit hooks (prevent commits)
- 100+ patterns with entropy detection
- 100% local (privacy-first)

**Discussion Questions**

1. What's your secret rotation policy?
2. How do you handle secrets in AI-assisted workflows?
3. Favorite tools for secret detection?

Would love to hear your approaches!
```

**Comment Strategy**:
- Acknowledge expertise of security community
- Be humble about limitations
- Invite security review of the tool

---

### r/webdev (Day 18)
**Timing**: Friday 10am EST  
**Post Type**: Show and Tell

**Title**:
```
I made a secret scanner that doesn't suck
```

**Body**:
```
Hey r/webdev,

Tired of security tools that look like they were built when Netscape was popular? Me too.

**The Problem**

Secret scanners are important but painful:
- Ugly output that hurts to read
- Slow scans that break your flow
- No integration with modern workflows
- Zero consideration for UX

**The Solution**

Azath is a secret scanner designed for developers who care about their tools:

🎨 **Beautiful UI**: Malazan-themed terminal output with colors, icons, and clear organization

⚡ **Fast**: Scans 100 files in under 100ms. Doesn't break your flow.

🔍 **Smart Detection**: 100+ patterns + semantic analysis + entropy detection

🤖 **AI Integration**: Claude can scan your code directly via MCP

👁️ **Real-time**: File watching catches secrets as you save

**Web Developer Specific**

Detects:
- NPM tokens
- Firebase configs
- Stripe keys
- JWT tokens
- API keys in JS/TS files
- Environment variables

**Demo**

```bash
# Install
curl -sSL https://azath.sh/install.sh | sh

# Set up pre-commit hooks
azath init

# Scan your project
azath scan-all
```

Output: [screenshot of beautiful terminal output]

**Open Source**

MIT licensed, free forever. GitHub: https://github.com/azathsh/azath

**Try it out and let me know what you think!**
```

**Comment Strategy**:
- Focus on UX and design
- Address web-specific use cases
- Share quick tips and tricks

---

### r/commandline (Day 19)
**Timing**: Saturday 11am EST  
**Post Type**: Tool Showcase

**Title**:
```
Azath: A beautiful CLI tool for secret scanning
```

**Body**:
```
Hey r/commandline,

I want to share Azath—a secret scanner CLI that prioritizes user experience.

**What Makes It CLI-Native**

✨ **Beautiful output**: 256-color terminal support, unicode icons, box-drawing characters

⚡ **Fast**: Written in Go, concurrent scanning, minimal memory footprint

🔧 **Unix philosophy**: Does one thing well, pipes friendly, exit codes for scripting

📊 **Multiple formats**: Human-readable (default), JSON, CSV for automation

🎨 **Theming**: Malazan-inspired color scheme that's actually pleasant to look at

**Sample Output**

```
🔍 Deep scanning: ./myproject
────────────────────────────────────────────────────────────

🚨 Secrets Detected:

📄 config/database.yml
────────────────────────────────────────────────────────────
  ☠️ Password Assignment      pass...123!:11
  ⚔️ PostgreSQL Connection    post...yapp:6

════════════════════════════════════════════════════════════
📊 Summary: 5 finding(s) in 2 file(s)
   Categories: Credentials(2), API Keys(2), Files(1)

⏱️  Scan completed in 8ms
```

**Installation**

```bash
# One-liner
curl -sSL https://azath.sh/install.sh | sh

# Go install
go install github.com/azathsh/azath/cmd/azath@latest

# Homebrew (coming soon)
brew install azath
```

**Features for CLI Power Users**

- Config via `.azath.yml` or environment variables
- Shell completions (bash, zsh, fish)
- Man pages included
- Silent mode for scripts (`--quiet`)
- Configurable output formats
- Excludes via `.gitignore` patterns

**Open Source**

https://github.com/azathsh/azath

MIT licensed, free forever.

**What other CLI tools have great UX? Always looking for inspiration!**
```

**Comment Strategy**:
- Discuss CLI design philosophy
- Share shell configuration tips
- Compare with other CLI tools

---

### r/selfhosted (Day 20)
**Timing**: Sunday 10am EST  
**Post Type**: Open Source Angle

**Title**:
```
Self-hosted secret scanning for your repos
```

**Body**:
```
Hey r/selfhosted,

I built a secret scanner that respects your privacy by being 100% local.

**Why Self-Hosted Matters for Secret Scanning**

Your code contains:
- API keys
- Database credentials
- Internal infrastructure details
- Proprietary algorithms

Sending this to a SaaS scanner means trusting them with your most sensitive data.

**Azath: 100% Local Secret Scanning**

🔒 **Zero network calls**: Your code never leaves your machine
🔓 **Open source**: MIT licensed, audit the code
📴 **Works offline**: No internet connection required
🏠 **Self-contained**: Single binary, no dependencies

**Technical Details**

- Written in Go, single static binary
- 100+ detection patterns built-in
- Semantic analysis (no cloud AI needed)
- Entropy detection for unknown patterns
- Real-time file watching (fsnotify)

**Comparison with SaaS Alternatives**

| Feature | Azath | SaaS Scanners |
|---------|-------|---------------|
| Privacy | ✅ 100% local | ❌ Code uploaded |
| Speed | ✅ <100ms/100 files | ❌ Network latency |
| Cost | ✅ Free | 💰 Per-repo pricing |
| Custom patterns | ✅ Unlimited | Limited by plan |
| CI integration | ✅ Exit codes | Webhooks/APIs |

**Use Cases**

- Personal projects (protect your keys)
- Corporate repos (compliance requirement)
- Air-gapped environments
- Paranoid developers (I get it)

**Installation**

```bash
curl -sSL https://azath.sh/install.sh | sh
```

Or download the binary directly from GitHub releases.

**GitHub**: https://github.com/azathsh/azath

**Other self-hosted security tools you recommend?**
```

**Comment Strategy**:
- Emphasize privacy and self-hosting benefits
- Discuss air-gapped environments
- Share other self-hosted security tools

---

## Cross-Posting Strategy

1. Wait 24 hours after initial post
2. Cross-post to related subreddits with modified title
3. Reference original discussion
4. Adapt content for new audience

---

## Comment Response Templates

### Positive Feedback
```
Thank you! 🙏 Really glad you like it. Let me know if you run into any issues or have feature requests!
```

### Technical Question
```
Great question! [Detailed answer with code examples if relevant]. Happy to elaborate if you're curious about the implementation details.
```

### Feature Request
```
Love this idea! Adding it to the roadmap. Want to open a GitHub issue so we can track it and discuss the implementation?
```

### Criticism/Negative Feedback
```
Fair point! [Acknowledge concern]. Here's how we address it: [explanation]. Would love your suggestions on how to improve this.
```

### Comparison Request
```
Good question! Here's how they compare: [objective comparison]. They each have strengths depending on your use case. Many people actually use both!
```

---

## Reddit Best Practices

### Do's
- Follow the 10:1 rule (10 helpful comments for every self-post)
- Post at optimal times (9am-12pm EST weekdays)
- Engage with comments for at least 2 hours after posting
- Use descriptive titles that don't sound marketing-y
- Be transparent about your involvement

### Don'ts
- Use URL shorteners
- Post the same content to multiple subreddits simultaneously
- Ignore negative comments
- Use clickbait titles
- Spam or over-promote

---

## Metrics to Track

| Subreddit | Upvotes | Comments | Traffic to GitHub |
|-----------|---------|----------|-------------------|
| r/devops | Target: 200 | Target: 50 | Track via UTM |
| r/golang | Target: 300 | Target: 80 | Track via UTM |
| r/security | Target: 150 | Target: 40 | Track via UTM |
| r/webdev | Target: 250 | Target: 60 | Track via UTM |
| r/commandline | Target: 400 | Target: 100 | Track via UTM |
| r/selfhosted | Target: 300 | Target: 70 | Track via UTM |

---

## UTM Tracking

Add UTM parameters to GitHub links:
```
https://github.com/azathsh/azath?utm_source=reddit&utm_medium=social&utm_campaign=phase1&utm_content=SUBREDDIT_NAME
```
