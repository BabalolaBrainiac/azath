# Trial Nurture Sequence (7-Touch)

## Overview

**Target:** Enterprise trial users (14-30 day trials)  
**Goal:** Drive activation, expansion to paid  
**Duration:** 30 days  
**Expected Conversion:** 40-50% to paid  

---

## Trial Journey Map

```
Day 0    Day 3    Day 7    Day 14   Day 21   Day 30
  │        │        │        │        │        │
  ▼        ▼        ▼        ▼        ▼        ▼
Setup   First    Team     Halfway  Expand   Convert
Email   Scan     Onboard  Check    Push     or Extend
```

---

## Touch 1: Day 0 - Welcome & Setup

### Trigger
- Trial account created

### Subject Line

```
Welcome to Azath Enterprise! Let's get you set up 🚀
```

### Email Body

```
Hi {{First Name}},

Welcome to your Azath Enterprise trial! I'm excited to help {{Company}} 
secure your development pipeline.

🎯 YOUR TRIAL INCLUDES:
• Full Enterprise feature access
• Up to {{Seat Limit}} team members
• Priority support (reply to any email)
• 30 days to evaluate

🚀 RECOMMENDED FIRST STEPS:

1. Install the CLI (2 minutes)
   $ curl -sSL https://azath.sh/install.sh | sh

2. Set up pre-commit hooks
   $ azath init

3. Run your first scan
   $ azath scan-all

4. Invite your team
   [Admin Dashboard Link]

📚 RESOURCES:
• [Quick Start Guide]
• [Video: Setting up Azath in 5 minutes]
• [CI/CD Integration Docs]

❓ NEED HELP?
Just reply to this email or book time with me: [Calendar Link]

Let's catch some secrets! 🏰

{{Your Name}}
Customer Success, Azath
{{Email}} | {{Phone}}
```

### Notes
- Clear next steps
- Multiple learning formats
- Direct support access

---

## Touch 2: Day 3 - Activation Check

### Condition
- Trial active, check for first scan

### Subject Line Options

```
How's your Azath trial going?
```

### Email Body

```
Hi {{First Name}},

It's been a few days since you started your Azath trial—wanted to check in 
and see how the setup is going.

Quick questions:

❓ Were you able to run your first scan?
❓ Any issues with the pre-commit hooks?
❓ Have you invited any team members yet?

If you're stuck on anything, just reply to this email—I'm here to help.

💡 TIP OF THE WEEK:
Run `azath scan-all --hidden` to include hidden files and directories 
in your scan. Great for catching secrets in `.env` files!

[View your dashboard →]

{{Your Name}}
```

### Variant A: If No Scan Yet

```
Hi {{First Name}},

I noticed you haven't run your first scan yet—no worries, getting started 
with new tools can take time.

Want me to walk you through it? I can hop on a quick 15-minute call to:
• Get Azath installed and configured
• Run your first scan together
• Answer any questions

[Book time here →]

Or if you prefer, check out this 3-minute setup video: [Link]

{{Your Name}}
```

### Variant B: If Active User

```
Hi {{First Name}},

Great to see you're actively using Azath! I noticed you've already run 
{{Scan Count}} scans—that's awesome.

A few suggestions for getting even more value:

🎯 NEXT STEPS:
• [Set up CI/CD integration] — Catch secrets in your pipeline
• [Configure custom patterns] — Scan for company-specific secrets
• [Invite more team members] — Security works better together

Want to review your findings together? [Book a quick call →]

{{Your Name}}
```

---

## Touch 3: Day 7 - Team Expansion

### Subject Line

```
Security is a team sport 🏆
```

### Email Body

```
Hi {{First Name}},

You're one week into your Azath trial! By now you've probably seen how 
effective pre-commit scanning can be.

But here's the thing: secret detection works best when your whole team 
is using it.

🚀 TEAM ADOPTION TIPS:

1. Share the wins
   Show your team what Azath has caught. Developers love avoiding 
   embarrassing incidents.

2. Make it easy
   Use our [team onboarding template] to announce Azath internally.

3. Lead by example
   The more you use it, the more natural it becomes for everyone.

📊 YOUR TRIAL SO FAR:
• Scans run: {{Scan Count}}
• Secrets caught: {{Secret Count}}
• Team members: {{User Count}}/{{Seat Limit}}

[Invite more team members →]

Questions about team rollout? Just reply or grab time: [Calendar Link]

{{Your Name}}
```

---

## Touch 4: Day 14 - Mid-Trial Check

### Subject Line

```
You're halfway through your Azath trial
```

### Email Body

```
Hi {{First Name}},

You're at the halfway point of your Azath Enterprise trial. Time flies!

Let's make sure you're getting the most out of your evaluation:

📊 YOUR USAGE:
• Scans run: {{Scan Count}}
• Secrets detected: {{Secret Count}}
• False positive rate: {{FP Rate}}% (industry average: 15%)
• Team adoption: {{User Count}}/{{Seat Limit}} users

🔥 ENTERPRISE FEATURES YOU HAVEN'T TRIED YET:
• [CI/CD Integration] — Block secrets in your pipeline
• [Policy Management] — Set organization-wide rules
• [Compliance Reports] — Generate audit documentation
• [SSO Setup] — Enable team authentication

Want a personalized walkthrough of these features? 
[Book a 30-minute session →]

Or if you have questions about pricing, implementation, or anything else, 
just reply to this email.

{{Your Name}}
```

### Variant: If Low Usage

```
Hi {{First Name}},

I noticed you haven't been using Azath much during your trial—wanted to 
check in and see if there's a blocker I can help with.

Common issues and quick fixes:

❌ "Installation was tricky"
✅ Let's hop on a quick call: [Book 15 min →]

❌ "Not sure how to integrate with our workflow"
✅ Check out our [CI/CD integration guides]

❌ "Too many false positives"
✅ Try our [AI-powered detection] — reduces FPs by 80%

❌ "Not a priority right now"
✅ No problem! Want me to extend your trial? Just reply.

What would be most helpful?

{{Your Name}}
```

---

## Touch 5: Day 21 - Expansion Features

### Subject Line

```
Unlock the full power of Azath Enterprise
```

### Email Body

```
Hi {{First Name}},

With 9 days left in your trial, now's the perfect time to explore the 
Enterprise features that make Azath truly powerful for teams like {{Company}}.

🏢 ENTERPRISE FEATURES DEEP DIVE:

1️⃣ CI/CD Integration
   Block secrets before they reach production
   → [Set up GitHub Actions]
   → [Set up GitLab CI]
   → [Set up Jenkins]

2️⃣ Compliance Reports
   Generate SOC2 and ISO 27001 documentation
   → [View compliance dashboard]
   → [Download sample report]

3️⃣ Policy Management
   Enforce organization-wide security rules
   → [Create your first policy]
   → [Policy templates]

4️⃣ Audit Logs
   Complete trail for security reviews
   → [View audit logs]

💬 QUESTIONS ABOUT ENTERPRISE?

I'm here to help with:
• Pricing and packaging
• Security reviews
• Implementation planning
• Team training

[Schedule a call →] or just reply to this email.

{{Your Name}}
```

---

## Touch 6: Day 28 - Conversion Push

### Subject Line Options

```
Your Azath trial ends in 2 days
```

### Email Body

```
Hi {{First Name}},

Your Azath Enterprise trial ends in 2 days. I wanted to reach out and 
see what you think so far.

🤔 DECISION TIME:

Based on your usage ({{Scan Count}} scans, {{Secret Count}} secrets caught), 
I'd love to understand:

• Has Azath caught any secrets that would have caused issues?
• How's the team adoption going?
• Any blockers to moving forward?

💰 IF PRICE IS A CONCERN:

We can be flexible. Options include:
• Annual billing (2 months free)
• Phased rollout (start with core team)
• Volume discounts

🗓️ NEED MORE TIME?

Happy to extend your trial—just reply and let me know what you need.

Want to chat before your trial ends? [Grab time here →]

{{Your Name}}
```

---

## Touch 7: Day 30 - Trial End

### Variant A: Convert to Paid

```
Subject: Welcome to Azath Enterprise! 🎉

Hi {{First Name}},

Thanks for choosing Azath Enterprise! Your account is now active.

🎉 WHAT'S NEXT:

✓ Billing: Your first invoice will arrive within 24 hours
✓ Support: You now have priority support (4-hour SLA)
✓ Account: [Access your admin dashboard]

📅 IMPLEMENTATION CHECKLIST:

Week 1: Team onboarding
• [Invite remaining team members]
• [Schedule training session]

Week 2: CI/CD integration
• [Complete pipeline setup]
• [Test in staging environment]

Week 3: Policy configuration
• [Set organization policies]
• [Configure custom patterns]

Week 4: Full production rollout

Need help with any of these steps? Just reply or book time: [Calendar Link]

Welcome to the Azath family! 🏰

{{Your Name}}
```

### Variant B: Trial Ends - No Conversion

```
Subject: Your Azath trial has ended

Hi {{First Name}},

Your Azath Enterprise trial has ended. I hope you found it valuable during 
your evaluation.

A few options moving forward:

1️⃣ CONVERT TO PAID
   If you're ready to move forward: [Upgrade now →]
   Need an invoice or different terms? Just reply.

2️⃣ EXTEND YOUR TRIAL
   Need more time to evaluate? Happy to extend—just let me know.

3️⃣ DOWNGRADE TO PRO
   Not ready for Enterprise? Our Pro tier ($10/user) might be a better fit.
   [Learn about Pro →]

4️⃣ STAY IN TOUCH
   Not the right time? No problem. I'll add you to our quarterly newsletter 
   with security insights and product updates.

What would work best for {{Company}}?

{{Your Name}}
```

### Variant C: Win-Back (2 weeks after trial end)

```
Subject: One more try? Azath for {{Company}}

Hi {{First Name}},

It's been a couple of weeks since your Azath trial ended. Wanted to check 
in one more time.

If secret detection has become a priority again—or if circumstances have 
changed—I'd love to get you back up and running.

Special offer for returning trial users:
• 20% off your first year
• Extended 60-day trial
• Free implementation support

Interested? Just reply and I'll get you set up.

If not, no worries—I'll stop following up. Wishing you and {{Company}} the best.

{{Your Name}}
```

---

## Trial Engagement Scoring

Score trial users based on behavior:

| Activity | Points |
|----------|--------|
| Installed CLI | +10 |
| Ran first scan | +20 |
| Scans > 10 | +30 |
| Invited team member | +25 |
| Set up CI/CD | +40 |
| Viewed compliance dashboard | +30 |
| No activity 7+ days | -20 |
| No activity 14+ days | -40 |

**Score Interpretation:**
- 100+: Power user → Expansion opportunity
- 50-99: Engaged → Conversion likely
- 20-49: Moderate → Nurture needed
- <20: At risk → Intervention required

---

## Metrics to Track

| Metric | Target | Action |
|--------|--------|--------|
| Activation rate (first scan) | >70% | Improve onboarding |
| Team invite rate | >50% | Incentivize sharing |
| Trial-to-paid conversion | >45% | Review pricing |
| Time to first scan | <24h | Simplify setup |
| Support ticket volume | <10% | Improve docs |

---

## Automation Rules

```
ON trial signup:
  → Send Touch 1 (Welcome)
  → Create trial record in CRM
  → Set up usage tracking
  → Alert assigned CSM

IF no first scan after 48h:
  → Trigger "Activation Help" email
  → Create task for CSM to reach out

IF scans > 10 and users = 1:
  → Send team expansion email
  → Offer team onboarding call

IF trial 50% complete:
  → Send Touch 4 (Mid-trial)
  → Generate usage report

IF trial 90% complete and score > 50:
  → Alert AE for conversion push
  → Prepare proposal

IF trial expires with score < 20:
  → Send "Trial Ended" email
  → Move to nurture sequence
  → Schedule win-back in 30 days
```
