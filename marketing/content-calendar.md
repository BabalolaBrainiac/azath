# 📅 Azath 30-Day Content Calendar

## Overview

**Duration**: 30 days (Phase 1 Launch)  
**Goal**: Drive awareness, education, and adoption  
**Platforms**: Blog, Twitter/X, YouTube, Dev.to, LinkedIn

---

## Week 1: Foundation & Teaser

### Day 1 (Monday): Soft Launch Announcement
**Platform**: Twitter/X Thread + LinkedIn

**Twitter Thread** (8 tweets):
```
1/ 🏰 Announcing Azath: The secret scanner that looks better than your code.

After leaking one too many API keys, I built something I actually want to use.

Thread 👇

2/ The problem: Secret scanners are ugly, slow, and feel like punishment.

You know you should use one, but they're a chore.

3/ Azath is different:
• 100+ detection patterns out of the box
• Scans 100 files in <100ms
• Beautiful terminal UI (inspired by Malazan)
• MCP integration for Claude
• Free forever (open source)

4/ Demo time:

[Video/GIF showing azath scan-all with colorful output]

5/ But the killer feature? Real-time file watching.

As you code, Azath watches. Catch secrets as you type, not after you commit.

6/ AI coding assistants (Claude, Copilot) are making secret leaks worse.

They auto-complete and commit files. Azath is your safety net.

7/ Installation is stupid simple:

curl -sSL https://azath.sh/install.sh | sh

That's it. Works immediately.

8/ We're just getting started.

Star us on GitHub: github.com/azathsh/azath

Join our Discord: [link]

RT to save a developer from leaking secrets 🙏
```

**LinkedIn Post**:
> After working with dozens of development teams, I've noticed a pattern: even experienced developers leak secrets. The tools meant to prevent this are slow, ugly, and feel like punishment.
>
> So I built Azath—a secret scanner that's actually a joy to use.
>
> ✨ 100+ detection patterns  
> ⚡ Sub-100ms scanning  
> 🎨 Beautiful terminal UI  
> 🤖 Claude/AI integration  
> 🔓 Open source (free forever)
>
> The future of development is AI-assisted. The future of security should be too.
>
> Check it out: [link]

---

### Day 2 (Tuesday): Behind the Scenes
**Platform**: Twitter/X

**Tweet**:
> Why "Azath"?
>
> Named after the Azath Houses from Malazan Book of the Fallen—ancient structures that trap and contain dangerous powers.
>
> That's exactly what this tool does for your secrets.
>
> Also, the purple theme is pretty sweet 💜

---

### Day 3 (Wednesday): Educational - Why Secrets Leak
**Platform**: Dev.to Blog Post

**Title**: "Why Developers Leak Secrets (And How to Stop)"

**Outline**:
1. The scale of the problem (GitHub stats)
2. Common causes:
   - Hardcoded credentials
   - .env files committed by mistake
   - AI assistants auto-committing
   - Copy-paste from Stack Overflow
3. Prevention strategies
4. Introduce Azath as the solution
5. Call to action

**Key Stats to Include**:
- GitHub detected 12.8 million exposed secrets in 2023
- Average cost of a data breach: $4.45M
- 80% of breaches involve credentials

---

### Day 4 (Thursday): Feature Spotlight - MCP
**Platform**: Twitter/X + Video

**Twitter Thread** (5 tweets):
```
1/ Azath's MCP integration means Claude can scan your code directly.

No context switching. No copy-paste. Just ask Claude to check for secrets.

2/ Example:

You: "Claude, scan this project for secrets"

Claude: [uses azath_scan tool]

"Found 2 potential secrets in config/database.yml..."

3/ This is the future of AI-assisted security.

Your AI pair programmer can now catch security issues before you even think about them.

4/ Setup takes 30 seconds:

Add to your claude_desktop_config.json and you're done.

5/ Demo video below 👇

[2-minute demo video]
```

---

### Day 5 (Friday): Community Spotlight
**Platform**: Twitter/X

**Tweet**:
> Early Azath users are saying:
>
> "Finally, a secret scanner that doesn't make me want to gouge my eyes out" — @dev_user
>
> "The real-time watching is a game changer" — @indie_hacker
>
> "Installed in 10 seconds, found 3 secrets immediately" — @startup_founder
>
> Join them: [link]

---

### Day 6 (Saturday): Technical Deep Dive
**Platform**: GitHub Discussion / Blog

**Title**: "How Azath Scans 100 Files in Under 100ms"

**Topics**:
- Go concurrency patterns
- Memory-mapped file reading
- Regex optimization
- Worker pool architecture

---

### Day 7 (Sunday): Rest & Prep
**Platform**: None

Prep for Week 2 Show HN launch.

---

## Week 2: Show HN & Momentum

### Day 8 (Monday): Show HN Launch
**Platform**: Hacker News + Twitter/X

See `show-hn-post.md` for full post content.

**Twitter Support**:
```
🏰 Just posted Azath on Hacker News!

The secret scanner built for the AI coding era.

If you're tired of ugly security tools, we'd love your feedback.

🔗 [HN link]
```

---

### Day 9 (Tuesday): Response & Engagement
**Platform**: HN Comments + Twitter/X

- Respond to every HN comment
- Share interesting discussions on Twitter
- Quote tweet positive feedback

---

### Day 10 (Wednesday): Tutorial Post
**Platform**: Dev.to / Medium

**Title**: "Setting Up Pre-commit Hooks with Azath"

**Outline**:
1. Why pre-commit hooks matter
2. Installation
3. `azath init` command
4. Customizing behavior
5. Team rollout strategies

---

### Day 11 (Thursday): Comparison Content
**Platform**: Twitter/X Thread

**Thread** (6 tweets):
```
1/ Azath vs. GitLeaks vs. TruffleHog

An honest comparison of secret scanners 👇

2/ GitLeaks:
✅ Fast, well-established
❌ CLI output is... functional
❌ No AI integration
❌ No real-time watching

3/ TruffleHog:
✅ Enterprise features
✅ Good detection
❌ Expensive for teams
❌ Heavyweight

4/ Azath:
✅ Beautiful UI
✅ MCP/AI integration
✅ Real-time watching
✅ Free core
❌ Newer (smaller community)

5/ My recommendation?

Try Azath for local development (the UX is unmatched).

Keep GitLeaks/TruffleHog for CI/CD if you need enterprise features.

6/ The best security stack is layered.

Azath + [existing tool] = 💪
```

---

### Day 12 (Friday): Meme/Fun Content
**Platform**: Twitter/X

**Tweet**:
> Developers: "I would never commit secrets to git"
>
> Also developers: *pushes .env file*
>
> Azath: 🏰⛓️

[Meme format: Drake approving Azath, rejecting "hope and prayers"]

---

### Day 13 (Saturday): AMA/Office Hours
**Platform**: Discord + Twitter/X

**Tweet**:
> 🎙️ Azath Office Hours today at 3pm PST
>
> Join our Discord to:
> • Ask questions about secret scanning
> • See live demos
> • Influence the roadmap
>
> [Discord link]

---

### Day 14 (Sunday): Week in Review
**Platform**: Twitter/X + Newsletter

**Tweet**:
> Week 2 recap:
> • Show HN: [stats]
> • GitHub stars: [count]
> • New Discord members: [count]
>
> Thank you to everyone who tried Azath!
>
> Next week: Reddit campaign begins 🚀

---

## Week 3: Reddit Campaign & Expansion

### Day 15 (Monday): r/devops Post
**Platform**: Reddit

See `reddit-posts.md` for full content.

---

### Day 16 (Tuesday): r/golang Post + Tutorial
**Platform**: Reddit + Blog

**Blog Title**: "Building a Concurrent Secret Scanner in Go"

**Outline**:
1. Why Go for this problem
2. Architecture overview
3. Concurrency patterns used
4. Performance optimizations
5. Lessons learned

---

### Day 17 (Wednesday): r/security Post
**Platform**: Reddit

See `reddit-posts.md` for full content.

---

### Day 18 (Thursday): Video Demo 1
**Platform**: YouTube + Twitter/X

**Title**: "Azath Demo: Real-time Secret Scanning"

**Content** (3-4 minutes):
1. Introduction (30s)
2. Installation (30s)
3. Basic scan demo (1m)
4. File watching demo (1m)
5. Pre-commit hooks (1m)
6. Outro with CTA (30s)

---

### Day 19 (Friday): r/commandline Post
**Platform**: Reddit

See `reddit-posts.md` for full content.

---

### Day 20 (Saturday): Feature Request Thread
**Platform**: GitHub Discussions + Twitter/X

**Tweet**:
> What features would make Azath indispensable for you?
>
> Reply with your #1 request 👇
>
> Top requests so far:
> • IDE plugins
> • More AI integrations
> • Team dashboards

---

### Day 21 (Sunday): Week in Review
**Platform**: Twitter/X + Newsletter

Recap Reddit campaign results and preview Product Hunt launch.

---

## Week 4: Product Hunt & Finale

### Day 22 (Monday): Product Hunt Prep
**Platform**: Twitter/X

**Tweet**:
> 🚀 Product Hunt launch coming this Sunday!
>
> 6 days to prepare.
>
> Want to support? Here's how:
> 1. Create PH account now
> 2. Follow me for notifications
> 3. Set a reminder for Sunday 12:01 AM PST
>
> Let's make this happen 💪

---

### Day 23 (Tuesday): Maker Story Content
**Platform**: Twitter/X Thread

**Thread**: Personal story of building Azath
- The incident that sparked it
- Development journey
- Why open source
- What's next

---

### Day 24 (Wednesday): Tutorial - Advanced Usage
**Platform**: Blog Post

**Title**: "Advanced Azath: Custom Patterns & Configuration"

**Topics**:
- .azath.yml configuration
- Custom pattern syntax
- Allowlists
- Team workflows

---

### Day 25 (Thursday): Video Demo 2
**Platform**: YouTube + Twitter/X

**Title**: "Azath + Claude: AI-Powered Security"

**Content** (4-5 minutes):
1. MCP setup
2. Claude scanning workflow
3. Real-world examples
4. Benefits of AI integration

---

### Day 26 (Friday): Final Prep
**Platform**: All channels

- Share Product Hunt listing preview
- Thank early supporters
- Build anticipation

---

### Day 27 (Saturday): Product Hunt Launch
**Platform**: Product Hunt + All social

See `product-hunt.md` for full strategy.

**Launch Day Schedule**:
| Time (PST) | Action |
|------------|--------|
| 12:01 AM | Launch goes live |
| 12:15 AM | Maker comment posted |
| 6:00 AM | Email supporters |
| 9:00 AM | Twitter thread |
| 12:00 PM | Midday update |
| 6:00 PM | Thank you post |

---

### Day 28 (Monday): Launch Aftermath
**Platform**: All channels

- Thank supporters
- Share results
- Address feedback

---

### Day 29 (Tuesday): Launch Retrospective
**Platform**: Blog Post

**Title**: "30 Days of Azath: Launch Retrospective"

**Outline**:
1. What we did
2. What worked
3. What didn't
4. Metrics and results
5. Lessons learned
6. What's next

---

### Day 30 (Wednesday): Phase 2 Preview
**Platform**: Twitter/X + Newsletter

**Tweet**:
> Phase 1 complete! 🎉
>
> In 30 days:
> • [GitHub stars] stars
> • [Installs] installs
> • [Users] active users
>
> Phase 2 starts now:
> • Team features
> • CI/CD integrations
> • More AI integrations
>
> Join us: [link]

---

## Content Production Schedule

### Weekly Rhythm

| Day | Content Type | Platform | Time to Create |
|-----|--------------|----------|----------------|
| Monday | Announcement/Update | Twitter/X, LinkedIn | 1 hour |
| Tuesday | Educational | Blog/Dev.to | 3 hours |
| Wednesday | Technical | Twitter/X, GitHub | 1 hour |
| Thursday | Demo/Visual | Video/Twitter | 2 hours |
| Friday | Community | Twitter/X | 30 min |
| Saturday | Deep Dive | Blog/Discussion | 3 hours |
| Sunday | Rest/Prep | - | - |

### Batch Content Creation

**Weekend Sessions** (4 hours each):
- Record 2-3 demo videos
- Write 2 blog posts
- Create 5+ tweet drafts

---

## Content Templates

### Announcement Template
```
🎉 [Feature] is now live!

[Brief description]

✅ Benefit 1
✅ Benefit 2
✅ Benefit 3

[Link]

[Call to action]
```

### Educational Template
```
🧠 [Topic]

[Problem statement]

Here's how to solve it:

1. [Step 1]
2. [Step 2]
3. [Step 3]

[Example with Azath]

[Call to action]
```

### Social Proof Template
```
💬 "[Quote]"

— @[User], [Role]

[Context about how they use Azath]

[Call to action]
```

---

## Metrics to Track

| Metric | Target | Tracking Tool |
|--------|--------|---------------|
| Blog post views | 1,000/post | Google Analytics |
| Twitter impressions | 100K/month | Twitter Analytics |
| Video views | 500/video | YouTube Analytics |
| Dev.to reactions | 50/post | Dev.to dashboard |
| Newsletter opens | 40%+ | Mailchimp/ConvertKit |
