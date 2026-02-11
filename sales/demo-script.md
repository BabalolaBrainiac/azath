# Azath Enterprise Demo Script

## Overview

**Target Audience:** CTO, CISO, Engineering Managers, DevOps leads  
**Duration:** 30 minutes  
**Goal:** Prove value, secure technical win, advance to proposal  

---

## Demo Structure

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  TIME    │  SECTION              │  GOAL                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│  0-2m    │  Agenda & Context     │  Set expectations, build rapport         │
│  2-5m    │  The Problem          │  Establish urgency, pain validation      │
│  5-25m   │  Live Demo            │  Show solution, prove value              │
│  25-28m  │  ROI & Pricing        │  Justify investment                      │
│  28-30m  │  Next Steps           │  Clear commitment                        │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Pre-Demo Checklist

### Research (15 minutes before)

- [ ] Review company's tech stack (GitHub/GitLab, CI/CD tools)
- [ ] Check recent funding news or press releases
- [ ] Review LinkedIn for attendees' backgrounds
- [ ] Look for any security incidents or compliance needs
- [ ] Check if they're using AI coding assistants (Copilot, etc.)

### Technical Setup (10 minutes before)

- [ ] Test screen sharing
- [ ] Open demo environment (terminal, dashboard)
- [ ] Prepare sample repository with secrets
- [ ] Clear browser history (for clean dashboard)
- [ ] Have backup video recording ready
- [ ] Test audio/video

### Materials Ready

- [ ] One-pager PDF
- [ ] Pricing sheet
- [ ] Security questionnaire
- [ ] ROI calculator (customized if possible)
- [ ] Calendar link for follow-up

---

## Section 1: Agenda & Context (2 minutes)

### Opening

> "Thanks for making time today. To make sure we use our 30 minutes well, 
> I'd like to:
> 
> 1. Understand your current setup and challenges
> 2. Show you Azath in action with a live demo
> 3. Discuss pricing and next steps if it makes sense
> 
> Sound good?"

### Discovery Questions (if not already qualified)

> "Before we jump in, quick context:
> - How many developers are on your team?
> - What are you using for secret detection today?
> - What prompted you to look at solutions now?"

**Note:** If already qualified, skip and move to problem.

---

## Section 2: The Problem (3 minutes)

### The Hook

> "Here's what we're seeing across the industry:
> 
> GitHub scans find thousands of exposed API keys every day. The average 
> breach costs $4.45 million. And now with AI coding assistants like 
> Copilot and Claude, developers are moving faster—but AI doesn't know 
> NOT to suggest hardcoded credentials.
> 
> [Pause for reaction]
> 
> How does that resonate with what you're seeing at {{Company}}?"

### The Current State (engage them)

> "Most teams we talk to are in one of three situations:
> 
> 1. **Nothing** — Relying on code review to catch secrets (too late)
> 2. **Open source** — Using TruffleHog or similar (no enterprise features)
> 3. **GitHub/GitLab scanning** — Catching secrets after they're committed
> 
> Which camp are you in, or is it something else?"

### Transition

> "The challenge with all of these is they're reactive. By the time you 
> catch the secret, it's already in git history—which means rotating keys, 
> customer notifications, the whole thing.
> 
> Azath stops secrets before they leave the developer's machine. Let me 
> show you how."

---

## Section 3: Live Demo (20 minutes)

### Demo Setup

**Environment:**
- Clean terminal
- Sample project with intentional secrets
- Azath dashboard open
- CI/CD pipeline ready to show

**Demo Credentials (have ready):**
```
Example "secrets" to detect:
- AWS key: AKIA0000000000EXAMPLE
- Slack token: SLACK-BOT-TOKEN-EXAMPLE-12345
- OpenAI key: sk-proj-00000000000000000000000000000000
- Database URL: postgresql://user:password@host:5432/db
```

---

### Demo Part 1: Pre-Commit Hook (5 minutes)

**Setup:**
```bash
# Show a developer's workflow
$ cd sample-project
$ git status
```

**Narrative:**

> "Here's a developer on your team. They've just finished some work and 
> are ready to commit."

**Action:**
```bash
$ git add .
$ git commit -m "Add new feature"
```

**Result:**
```
🔍 Azath Pre-Commit Scan
────────────────────────────────────────────────────────────

🚨 Secrets Detected:

📄 config/database.yml
────────────────────────────────────────────────────────────
  PostgreSQL Connection    postgresql://user:****@host:5432/db

📄 .env.production  
────────────────────────────────────────────────────────────
  AWS Access Key           AKIA0000000000EXAMPLE
  Slack Bot Token          xoxb-123456789012-****

════════════════════════════════════════════════════════════
📊 Summary: 3 finding(s) in 2 file(s)

⛔ Commit blocked. Run with --no-verify to override (not recommended).

⏱️  Scan completed in 8ms
```

**Key Points:**
- "Eight milliseconds—developers won't even notice it"
- "Commit is blocked, not just flagged"
- "Shows exactly where the secret is and what type"

**Transition:**

> "So the developer catches this immediately, fixes it, and commits safely. 
> But what if they override or push directly? That's where CI/CD comes in."

---

### Demo Part 2: CI/CD Integration (5 minutes)

**Show:** GitHub Actions workflow file

```yaml
# .github/workflows/azath.yml
name: Secret Scan
on: [push, pull_request]
jobs:
  scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Azath Secret Scan
        uses: azathsh/azath-action@v1
        with:
          fail-on-secrets: true
```

**Narrative:**

> "Azath integrates with your existing CI/CD—GitHub Actions, GitLab CI, 
> Jenkins, CircleCI, you name it. Here's what happens when a secret slips 
> through:"

**Show:** Failed CI run with Azath output

**Key Points:**
- "Fails the build—secrets never reach production"
- "Works with your existing workflow"
- "No changes to developer workflow needed"

**Ask:**

> "Are you on GitHub, GitLab, or something else for CI/CD?"

---

### Demo Part 3: AI-Powered Detection (3 minutes)

**Setup:** Show comparison between basic and AI detection

**Narrative:**

> "One of the biggest complaints about secret scanners is false positives. 
> Nobody wants to waste time on test keys and examples.
> 
> Azath uses AI to understand context and reduce false positives by 80%."

**Show:** Same scan with AI enabled vs. disabled

```
# Without AI
✗ Test API key detected in test file
✗ Example credential in documentation
✗ Placeholder in config template

# With AI  
✓ Test file (safe, filtered by AI)
✓ Documentation example (safe, filtered by AI)
✓ Placeholder pattern (safe, filtered by AI)
🚨 ACTUAL SECRET in production config (flagged)
```

**Key Points:**
- "Learns your code patterns"
- "Developers trust it because it doesn't cry wolf"
- "Focused on real threats"

---

### Demo Part 4: Enterprise Dashboard (4 minutes)

**Show:** Admin dashboard

**Narrative:**

> "For security and compliance teams, we provide a centralized dashboard 
> with everything you need for audits and reporting."

**Walk through:**

1. **Organization Overview**
   - Total scans, secrets caught, team adoption
   - Trend graphs over time

2. **Compliance Reports**
   - Click "Generate SOC2 Report"
   - Show sample output
   > "One-click compliance documentation"

3. **Audit Logs**
   - Show complete trail
   > "Every scan, every finding, every action—documented"

4. **Policy Management**
   - Show custom policy creation
   > "Enforce organization-wide rules"

**Ask:**

> "What compliance requirements are you working with—SOC2, ISO 27001, something else?"

---

### Demo Part 5: MCP/AI Assistant Integration (3 minutes)

**Setup:** Show Claude Desktop with MCP

**Narrative:**

> "Here's something unique to Azath—MCP integration for AI assistants."

**Demo:**
```
User: Claude, help me write a Python script that connects to PostgreSQL

Claude: [writes code]

Azath MCP: ⚠️ I notice the generated code includes a placeholder password.
Would you like me to:
1. Use environment variables instead
2. Add the file to .gitignore
3. Scan before committing
```

**Key Points:**
- "Only scanner with native AI assistant integration"
- "Prevents secrets at the source"
- "Future-proof for AI-assisted development"

---

## Section 4: ROI & Pricing (3 minutes)

### Value Summary

> "So to recap what you saw:
> - Pre-commit scanning: Secrets stopped before git
> - CI/CD integration: Backup protection in pipeline  
> - AI detection: 80% fewer false positives
> - Compliance: One-click audit reports
> - AI integration: Future-proof protection
>
> The question is: what's the cost of NOT having this?"

### ROI Discussion

> "Let's do some quick math:
>
> If a developer accidentally commits a production secret, how many hours 
> does your team spend on remediation? [Let them answer]
>
> At an average of 20 hours per incident, and [X] incidents per year, 
> that's [calculation] in engineering time alone.
>
> Plus the risk of a breach—average cost is $4.45M."

### Pricing

> "Azath Enterprise is $500 per month base platform fee plus $29 per user 
> per month. That includes:
> - Everything you saw today
> - Unlimited scans
> - SSO and audit logs
> - Compliance reporting
> - Priority support
>
> For a team your size, that works out to roughly [calculation] annually.
>
> If we prevent just one secret leak, it pays for itself multiple times over."

**Pause for questions.**

---

## Section 5: Next Steps (2 minutes)

### The Ask

> "Based on what you saw, does this seem like it would solve the challenges 
> you mentioned at {{Company}}?"

**If YES:**

> "Great! Here's what I recommend as next steps:
>
> 1. **Trial** — 30-day full Enterprise trial with your team
> 2. **Security review** — I'll send over our security questionnaire 
>    and compliance docs
> 3. **Technical evaluation** — Your DevOps lead can test CI/CD integration
>
> Sound reasonable?"

**If MAYBE:**

> "What questions or concerns do you have?"

**If NO:**

> "I appreciate your candor. What would need to be different for this 
> to be a fit?"

### Schedule Follow-Up

> "Let's get something on the calendar. I have [Day 1] or [Day 2] available 
> for a technical deep-dive with your team. Which works better?"

**Book it now if possible.**

---

## Common Questions & Responses

| Question | Response |
|----------|----------|
| "How does this compare to GitGuardian?" | "Similar detection capabilities, but half the price and better developer experience. Plus our MCP integration is unique." |
| "We already have GitHub Secret Scanning" | "GitHub catches secrets after they're committed. Azath stops them before they leave the machine. Defense in depth." |
| "What about false positives?" | "Our AI detection reduces false positives by 80%. We also learn your code patterns over time." |
| "How long does implementation take?" | "Most teams are fully deployed in under a week. Pre-commit hooks in minutes, CI/CD in hours." |
| "Do you support self-hosting?" | "Yes, Enterprise includes a self-hosted option for air-gapped environments." |
| "What about pricing for non-profits/open source?" | "We have special programs—let me connect you with our team for custom pricing." |

---

## Technical Deep-Dive Appendix

Use these if technical attendees need more detail.

### Architecture Questions

**Q: How does the pre-commit hook work?**
> "It's a standard git pre-commit hook that runs the Azath CLI before 
> allowing the commit. The hook is installed via `azath init` and can be 
> distributed across your team."

**Q: What patterns do you detect?**
> "Over 100 built-in patterns covering AWS, Azure, GCP, OpenAI, Slack, 
> databases, payment processors, and more. Plus you can add custom patterns 
> for internal APIs."

**Q: How do you handle monorepos?**
> "Azath handles repos of any size. We scan only staged files for pre-commit, 
> and support incremental scans in CI/CD."

**Q: Can we integrate with our SIEM?**
> "Yes, Enterprise includes webhook support for Splunk, Datadog, and custom 
> endpoints. Audit logs can also be exported as JSON or CSV."

### Customization Questions

**Q: Can we customize detection rules?**
> "Absolutely. Enterprise includes a policy management console where you 
> can create custom regex patterns, adjust severity levels, and set 
> organization-wide rules."

**Q: How do we handle false positives?**
> "Developers can mark findings as false positives in the CLI. These are 
> synced to the cloud dashboard and used to train our AI detection. You 
> can also maintain an allowlist in `.azath.yml`."

---

## Post-Demo Actions

### Immediate (Within 1 hour)

- [ ] Send thank-you email with recap
- [ ] Include promised resources (security questionnaire, pricing, etc.)
- [ ] Calendar invite for follow-up
- [ ] Update CRM with notes

### Within 24 Hours

- [ ] Send trial activation (if agreed)
- [ ] Introduce customer success manager
- [ ] Share relevant case study

### Follow-Up Cadence

| Day | Action |
|-----|--------|
| 1 | Thank you + resources |
| 3 | Check-in on trial/questions |
| 7 | Technical deep-dive offer |
| 14 | Proposal deadline |
| 21 | Final follow-up |

---

## Demo Tips

1. **Keep it conversational** — Not a lecture
2. **Pause for questions** — Every 5 minutes
3. **Show, don't tell** — Live demo beats slides
4. **Use their language** — Mirror their terminology
5. **End early if possible** — 25 minutes > 30 minutes
6. **Have a backup** — Video recording if live fails
7. **Close strong** — Always ask for next step
