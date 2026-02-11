# 📧 Re-engagement Campaign

## Campaign Overview

**Trigger**: No activity for 14+ days  
**Goal**: Re-activate dormant users  
**Sequence**: 3 emails over 2 weeks

---

## Email 1: We Miss You (Day 14 of inactivity)

### Subject Lines
1. "Missing your secrets? 😄"
2. "Haven't seen you in a while"
3. "Quick question about Azath"

### Body
```
Subject: Missing your secrets? 😄

Hi {{name}},

We noticed you haven't scanned any files with Azath in the past two weeks.

No pressure—life gets busy! But we wanted to check in and see if there's 
anything we can help with.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

COMMON REASONS PEOPLE STOP USING AZATH

❓ "It was flagging too many false positives"
→ Try adjusting sensitivity: azath scan-all --low-sensitivity
→ Or add patterns to your allowlist

❓ "I forgot how to use it"
→ Quick refresher: azath scan-all (scan everything)
→ Set up hooks: azath init (automatic protection)

❓ "I switched projects/languages"
→ Azath works with any language!
→ New patterns added regularly

❓ "I found a bug"
→ Please report it! We fix bugs fast
→ GitHub: github.com/azathsh/azath/issues

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🆘 NEED HELP?

• Reply to this email
• Join our Discord: [link]
• Check the docs: azath.sh/docs

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Or if Azath just isn't for you, no worries. Thanks for giving it a try!

— The Azath Team
```

---

## Email 2: What's New (Day 21 of inactivity)

### Subject Lines
1. "New in Azath since you left"
2. "We added features you might like"
3. "Azath update: 10 new patterns"

### Body
```
Subject: New in Azath since you left

Hi {{name}},

While you've been away, we've been busy improving Azath.

Here's what's new:

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🆕 NEW PATTERNS (10 added)

• Cohere API keys
• Mistral AI tokens
• New AWS patterns
• Firebase config detection
• Vercel tokens

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

⚡ PERFORMANCE IMPROVEMENTS

• 40% faster scanning for large repos
• Reduced memory usage
• Better parallel processing

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🤖 BETTER AI INTEGRATION

• Improved Claude MCP server
• Better error handling
• Faster response times

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🎨 UI POLISH

• New color themes
• Better mobile terminal support
• Improved error messages

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

WANT TO TRY AGAIN?

Update to the latest version:
   curl -sSL https://azath.sh/install.sh | sh

Or check out what's new:
   https://github.com/azathsh/azath/releases

— The Azath Team
```

---

## Email 3: Final Attempt (Day 30 of inactivity)

### Subject Lines
1. "Should we stop emailing you?"
2. "One last thing about Azath"
3. "Unsubscribe or update preferences"

### Body
```
Subject: Should we stop emailing you?

Hi {{name}},

We haven't heard from you in a month, which is totally fine!

We wanted to give you a few options:

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

OPTION 1: STAY SUBSCRIBED

Keep getting:
• Weekly tips and tricks
• New feature announcements  
• Security news for developers

[Keep Me Subscribed]

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

OPTION 2: REDUCE EMAILS

Only get:
• Major release announcements
• Important security updates

[Reduce Emails]

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

OPTION 3: UNSUBSCRIBE

No hard feelings. You'll still have access to:
• The free Azath CLI
• GitHub repository
• Discord community

[Unsubscribe]

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Either way, thanks for trying Azath. We appreciate it!

— The Azath Team

P.S. If you ever want to come back, just reinstall:
   curl -sSL https://azath.sh/install.sh | sh
```

---

## Re-engagement Metrics

| Metric | Target |
|--------|--------|
| Email 1 open rate | 35%+ |
| Email 1 re-activation | 10%+ |
| Email 2 open rate | 25%+ |
| Email 2 re-activation | 5%+ |
| Unsubscribe rate | <5% |

---

## Alternative Re-engagement: Feature-Specific

### For users who installed but never scanned

**Subject**: "Ready for your first scan?"

```
Hi {{name}},

You installed Azath but haven't run your first scan yet.

No worries—here's how to get started in 30 seconds:

Step 1: Navigate to any project
   cd ~/your-project

Step 2: Run a scan
   azath scan-all

Step 3: See what Azath finds!

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

FIRST SCAN NERVES?

Don't worry—Azath is read-only. It won't modify any files.

It just shows you what it finds. You're always in control.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Ready to try?

[View Quick Start Guide]

— The Azath Team
```

### For users who scanned once and stopped

**Subject**: "Set it and forget it"

```
Hi {{name}},

You tried Azath once but haven't scanned since.

Want to make it automatic? Set up pre-commit hooks:

   cd your-project
   azath init

Now Azath will scan every commit automatically.

Zero effort, maximum protection.

— The Azath Team
```

---

## Re-engagement Best Practices

### Do
- Be genuinely helpful
- Offer easy ways to get support
- Make it easy to unsubscribe
- Test different subject lines
- Track re-activation by cohort

### Don't
- Guilt-trip users
- Send more than 3 re-engagement emails
- Make unsubscribing difficult
- Use manipulative language
- Keep emailing after unsubscribe

### Timing
- First email: 14 days inactive
- Second email: 21 days inactive  
- Final email: 30 days inactive
- Respect unsubscribes immediately

---

## Success Indicators

A successful re-engagement campaign:
- Re-activates 10%+ of dormant users
- Has <5% unsubscribe rate
- Generates positive replies
- Identifies product issues (from feedback)
