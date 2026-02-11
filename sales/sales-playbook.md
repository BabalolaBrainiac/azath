# Azath Sales Playbook

## Executive Summary

This playbook provides a complete framework for selling Azath Enterprise. From lead sourcing to closing, use these plays to consistently move deals from first touch to signed contract.

---

## Sales Process Overview

```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│   PROSPECT  │ → │   CONNECT   │ → │   DISCOVER  │ → │    DEMO     │ → │    CLOSE    │
│             │   │             │   │             │   │             │   │             │
│  Lead Gen   │   │  Outreach   │   │   Qualify   │   │   Prove     │   │   Convert   │
│  Sourcing   │   │  Response   │   │   Value     │   │   Value     │   │   & Expand  │
└─────────────┘   └─────────────┘   └─────────────┘   └─────────────┘   └─────────────┘
      │                 │                 │                 │                 │
   50 leads         20 meetings        15 qualified       10 demos         3-4 deals
   sourced          booked             opportunities      delivered        closed
```

**Target Conversion Rates:**
- Lead → Meeting: 40%
- Meeting → Qualified Opp: 75%
- Qualified → Demo: 90%
- Demo → Closed: 30-40%

---

## 1. Lead Sourcing

### Where to Find Prospects

#### High-Intent Sources (Priority 1)

| Source | Method | Volume | Quality |
|--------|--------|--------|---------|
| **Website Demo Requests** | Inbound form | Low | 🔥 Hot |
| **Pricing Page Visitors** | Retargeting + chat | Medium | 🔥 Hot |
| **GitHub Security Discussions** | Social selling | Low | Warm |
| **Security Conference Attendees** | Event capture | Medium | Warm |

#### Active Prospecting Sources (Priority 2)

| Source | Method | Tool |
|--------|--------|------|
| **LinkedIn** | New CISO/CTO job alerts | Sales Navigator |
| **Crunchbase** | Recent Series A/B funding | Crunchbase Pro |
| **Job Boards** | Compliance/security job postings | LinkedIn Jobs |
| **G2/Capterra** | GitGuardian/Snyk reviewers | Review monitoring |

#### Passive Nurture Sources (Priority 3)

| Source | Content Offer | Channel |
|--------|---------------|---------|
| **GitHub Community** | "Secrets Detection Guide" | Sponsored posts |
| **Dev.to/Hashnode** | "SOC2 Compliance Checklist" | Organic + ads |
| **Newsletter Sponsorships** | Webinar invites | TLDR, Pointer |
| **Open Source Users** | Enterprise upgrade emails | Email nurture |

### Weekly Prospecting Routine

**Monday: Research & Prioritize (2 hours)**
- Review weekend funding announcements
- Check new job postings (compliance, security)
- Score and prioritize existing leads

**Tuesday-Thursday: Outreach (3 hours/day)**
- 20 personalized LinkedIn connections
- 10 personalized emails
- 5 warm call follow-ups

**Friday: Follow-up & Nurture (2 hours)**
- Review email sequence performance
- Update CRM notes
- Schedule next week's demos

---

## 2. Outreach Templates

### Cold Email Sequence

#### Email 1: The Hook (Day 1)

```
Subject: {{Company}} + secret detection for AI-assisted teams

Hi {{First Name}},

I noticed {{Company}} is hiring for [security/compliance role]. With more 
developers using AI coding assistants like Copilot, secret leakage is becoming 
a bigger risk—AI doesn't know not to commit credentials.

Azath catches secrets before they reach git, with specific patterns for 
AI-generated code. Companies like [Similar Company] reduced security incidents 
by 90% in their first quarter.

Worth a brief conversation?

{{Your Name}}
Azath | Enterprise Sales
```

#### Email 2: The Value Prop (Day 4)

```
Subject: How {{Company}} can prevent the next secret leak

{{First Name}},

Quick question: How is {{Company}} handling secret detection with your current 
setup?

Most teams we talk to are either:
• Using open-source tools that don't scale
• Paying 3x with GitGuardian for features they don't need
• Relying on GitHub's post-commit scanning (too late)

Azath gives you pre-commit prevention at half the price, with enterprise 
features like SSO and compliance reporting.

Open to a 15-minute call to see if it's a fit?

{{Your Name}}
P.S. - Here's how [Similar Company] passed their SOC2 audit using Azath: [link]
```

#### Email 3: The Breakup (Day 8)

```
Subject: Should I close your file?

{{First Name}},

I haven't heard back, so I'll assume secret detection isn't a priority for 
{{Company}} right now.

If that's the case, I'll stop following up. But if you're dealing with:
• SOC2 compliance requirements
• AI-generated code risks
• Secrets in git history

...I'm happy to jump on a quick call.

Just reply "interested" and I'll send over my calendar.

{{Your Name}}
```

### LinkedIn Connection Templates

#### For CTOs/VPE

```
Hi {{First Name}},

I help engineering leaders at fast-growing companies secure their development 
pipelines without slowing down developers.

Noticed {{Company}}'s growth—congrats! Would love to connect and share how 
other {{Industry}} companies are handling secret detection in the age of AI 
assistants.

{{Your Name}}
```

#### For CISOs

```
Hi {{First Name}},

Saw you're leading security at {{Company}}. I'm working with similar 
{{Industry}} companies on their SOC2 secret management controls.

Would love to connect and exchange ideas on developer-friendly security tools.

{{Your Name}}
```

---

## 3. Discovery Questions

### Initial Qualification Call (15 minutes)

**Goal:** Qualify ICP fit, identify pain, secure demo

#### Opening

> "Thanks for taking the time. Before I show you Azath, I'd love to understand your current setup and what brought you to our site. Can you tell me a bit about your team and what you're using for secret detection today?"

#### Qualification Questions

**BANT Framework:**

| Category | Questions |
|----------|-----------|
| **Budget** | "What's your typical budget range for security tooling?"<br>"How do you usually evaluate ROI on these tools?" |
| **Authority** | "Who else would be involved in this decision?"<br>"What's your typical procurement process?" |
| **Need** | "How are you handling secret detection today?"<br>"Have you had any secret leakage incidents?"<br>"What prompted you to look at solutions now?" |
| **Timeline** | "Is there a specific deadline driving this?"<br>"When are you looking to have something in place?" |

#### Pain Discovery Questions

**Current State:**
- "Walk me through what happens when a developer accidentally commits a secret."
- "How much time does your team spend rotating keys after a leak?"
- "Are you using any AI coding assistants like Copilot or Cursor?"

**Compliance Needs:**
- "Are you working toward any compliance certifications—SOC2, ISO 27001?"
- "How do you currently document secret scanning for auditors?"
- "What's your biggest challenge in security reviews?"

**Desired State:**
- "What would an ideal secret detection workflow look like for your team?"
- "If you could wave a wand and fix one security issue, what would it be?"

### Scoring the Opportunity

Score each answer 1-5:

| Question | 1 (Low) | 5 (High) |
|----------|---------|----------|
| Budget authority | No budget | $20k+ approved |
| Timeline urgency | No timeline | Audit in 30 days |
| Pain severity | Minor inconvenience | Recent breach |
| Champion strength | Individual contributor | VP sponsor |
| Technical fit | GitLab only | Multi-platform |

**Minimum score to proceed:** 15/25

---

## 4. Demo Script

### 30-Minute Demo Flow

See detailed demo script in `demo-script.md`. High-level flow:

1. **Agenda & Context** (2 min)
2. **The Problem** (3 min)
3. **Live Demo** (20 min)
   - Pre-commit hook setup
   - Secret detection in action
   - AI-powered false positive reduction
   - Compliance dashboard
4. **ROI & Pricing** (3 min)
5. **Next Steps** (2 min)

---

## 5. Objection Handling

### Common Objections & Responses

| Objection | Response |
|-----------|----------|
| **"We're already using GitGuardian"** | "Great! What would make you consider an alternative? Many teams we talk to find GitGuardian overpriced for their needs—we offer comparable protection at half the cost." |
| **"We have GitHub Secret Scanning"** | "GitHub catches secrets after they're committed. Azath stops them on the developer's machine before they ever leave. You need both for defense in depth." |
| **"Too expensive"** | "Let's look at the cost of a secret leak. [Reference customer] spent 40 hours rotating keys after their last incident—that's $4k in engineering time. Azath pays for itself after preventing one leak." |
| **"Not a priority right now"** | "Totally understand. Is there a specific timeline when this might become a priority? [Event: audit, funding, incident]" |
| **"Need to check with my team"** | "Of course. Who else should be involved in this decision? I'm happy to do a team demo or send materials specific to their concerns." |
| **"We're a small team"** | "Azath scales with you. Start with Pro at $10/user and upgrade to Enterprise when you need compliance features." |
| **"Security team handles this"** | "Perfect—they should definitely be involved. What's their biggest challenge with developer security? Azath is built to make their job easier without slowing down developers." |

---

## 6. Proposal Template

### Proposal Structure

```
AZATH ENTERPRISE PROPOSAL
Prepared for: {{Company Name}}
Date: {{Date}}
Valid until: {{Date + 30 days}}

═══════════════════════════════════════════════════════════════

1. EXECUTIVE SUMMARY

Azath Enterprise will provide {{Company}} with comprehensive 
secret detection and compliance capabilities across your 
development pipeline.

Recommended Solution: Azath Enterprise
Annual Investment: ${{Amount}}/year

2. UNDERSTOOD REQUIREMENTS

Based on our conversations, your key requirements are:
• {{Requirement 1}}
• {{Requirement 2}}
• {{Requirement 3}}

3. PROPOSED SOLUTION

Azath Enterprise includes:
• Unlimited secret scanning (pre-commit + CI/CD)
• Organization-wide policy management
• Audit logs and compliance reporting
• SSO/SAML authentication
• Priority support (4-hour SLA)
• {{Custom items}}

4. INVESTMENT SUMMARY

Base Platform Fee:        $500/month ($6,000/year)
Per-Seat License ({{N}}): $29/month  (${{Amount}}/year)
────────────────────────────────────────────────────────
Total Annual Investment:              ${{Total}}/year

Volume Discount ({{%}}):              -${{Discount}}
────────────────────────────────────────────────────────
Net Annual Investment:                ${{Net}}/year

Payment Terms: Net 30, annual upfront

5. IMPLEMENTATION TIMELINE

Week 1: Contract signing and SSO setup
Week 2: CI/CD integration deployment
Week 3: Policy configuration and team training
Week 4: Full production rollout

6. SUCCESS METRICS

We expect to achieve:
• 100% developer adoption within 30 days
• 90% reduction in secret leakage incidents
• SOC2 audit readiness for secret management

7. NEXT STEPS

1. Review and approve proposal
2. Sign agreement
3. Schedule kickoff call
4. Begin implementation

═══════════════════════════════════════════════════════════════

Questions? Contact:
{{Your Name}}
{{Title}}
{{Email}} | {{Phone}}
```

---

## 7. Negotiation Tactics

### Pricing Negotiation

**Principles:**
1. Never discount without getting something in return
2. Lead with value, not price
3. Have a "walk away" number

**Trade-off Matrix:**

| You Give | You Get |
|----------|---------|
| 10% discount | Annual payment (vs. monthly) |
| 15% discount | Case study rights |
| 20% discount | 2-year commitment |
| 25% discount | All of the above + logo rights |

**Discount Approval Levels:**

| Discount | Approval |
|----------|----------|
| 0-10% | AE discretion |
| 10-15% | Sales Manager |
| 15-25% | VP Sales |
| 25%+ | CEO |

### Handling Procurement

**Common Procurement Requests:**

1. **Security Questionnaire**
   - Response: "We have a completed security questionnaire available. Let me send it over."
   - Fallback: Schedule security review call

2. **Legal Review**
   - Standard MSA: 1-2 weeks
   - Customer paper: 2-4 weeks
   - Fallback: Use standard terms with amendments

3. **Procurement Discount**
   - Response: "Our pricing is already competitive. We can offer [trade-off] for a [discount]."
   - Never: Give discount just because they asked

---

## 8. Closing Techniques

### Trial Close Questions

- "If we can get this implemented by {{date}}, would you be ready to move forward?"
- "What would need to happen for us to get a signed agreement this week?"
- "On a scale of 1-10, how confident are you that Azath is the right solution?"

### Closing Tactics

#### The Assumptive Close

> "Great! I'll send over the agreement today. Once you sign, we can schedule the implementation kickoff for next week. Does Tuesday work for you?"

#### The Alternative Close

> "Would you prefer to start with the annual plan for the discount, or should we go monthly for flexibility?"

#### The Urgency Close

> "To hit your SOC2 audit timeline, we need to get started by {{date}}. Can we get the agreement signed this week?"

### Final Objection Handling

**"I need to think about it"**
> "Of course. What specific concerns do you need to think through? I'm happy to address them now or get you whatever information you need."

**"I need to run this by my boss"**
> "Makes sense. What questions do you think they'll have? I can put together a one-pager specifically for them."

**"Send me more information"**
> "Absolutely. What specific information would be most helpful? I want to make sure I send exactly what you need."

---

## 9. Post-Close Actions

### First 48 Hours

- [ ] Send welcome email with next steps
- [ ] Introduce Customer Success Manager
- [ ] Schedule kickoff call within 5 business days
- [ ] Send technical implementation guide
- [ ] Add to customer Slack channel (if applicable)

### First 30 Days

- [ ] Weekly check-in calls
- [ ] Track adoption metrics
- [ ] Address any blockers
- [ ] Document early wins
- [ ] Request case study participation

---

## Sales Tools & Resources

### Quick Links

| Resource | Location |
|----------|----------|
| One-pager | `sales/collateral/one-pager.md` |
| ROI Calculator | `sales/collateral/roi-calculator.md` |
| Security Questionnaire | `sales/security-questionnaire.md` |
| Case Studies | `sales/collateral/case-study-template.md` |
| Demo Script | `sales/demo-script.md` |
| Email Sequences | `sales/email-sequences/` |

### CRM Fields to Track

- Lead source
- ICP score
- Discovery notes (pain, budget, timeline)
- Competitor evaluation
- Technical requirements
- Decision makers
- Next steps
- Estimated close date
- Deal probability

---

## Key Metrics Dashboard

Track these weekly:

| Metric | Target | Your Number |
|--------|--------|-------------|
| New opportunities created | 10/week | |
| Demos completed | 5/week | |
| Proposals sent | 3/week | |
| Deals closed | 1/week | |
| Win rate | 35% | |
| Average deal size | $15k | |
| Sales cycle length | 30 days | |
| Pipeline coverage | 3x quota | |
