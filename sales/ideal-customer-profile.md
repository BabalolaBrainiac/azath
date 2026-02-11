# Azath Ideal Customer Profile (ICP)

## Executive Summary

This document defines the Ideal Customer Profile for Azath Enterprise. Use this profile to prioritize leads, craft messaging, and focus sales and marketing efforts on prospects most likely to convert, expand, and become advocates.

---

## Tier 1: Primary ICP - Mid-Market Tech Companies

### Firmographics

| Attribute | Criteria | Rationale |
|-----------|----------|-----------|
| **Company Size** | 50-500 employees | Large enough for compliance needs, small enough for agile decisions |
| **Engineering Team** | 20-200 developers | Sufficient scale for CI/CD value, manageable implementation |
| **Revenue** | $5M-$100M ARR | Budget authority for developer tools |
| **Funding** | Series A-D or profitable | Stable budget, growth mindset |
| **Industry** | SaaS, Fintech, Healthtech, DevTools | High sensitivity to secrets leakage |
| **Tech Stack** | Git, CI/CD (GitHub/GitLab), Cloud-native | Aligns with Azath integrations |

### Psychographics

- **Culture:** Security-conscious but developer-friendly
- **Mindset:** "Shift-left" security advocates
- **Innovation:** Early adopters of AI coding assistants
- **Values:** Developer productivity + security

### Key Pain Points

1. **AI-Assisted Development Risks**
   - Developers using Copilot, Claude, Cursor
   - AI suggesting hardcoded credentials
   - No visibility into what AI is committing

2. **Compliance Pressure**
   - SOC2 Type II audit requirements
   - Customer security questionnaires
   - Need for audit trails and reporting

3. **Secret Sprawl**
   - Credentials in git history
   - Environment variables in Docker images
   - Shared secrets across teams

4. **Slow Security Reviews**
   - Security team bottleneck
   - Manual code review catching secrets
   - Delayed releases

### Buying Triggers

| Trigger | Indicator | Outreach Timing |
|---------|-----------|-----------------|
| SOC2 audit scheduled | Job posting for compliance | 3-6 months before |
| New CISO hired | LinkedIn announcement | First 90 days |
| Security incident | News, blog posts | Immediately |
| Series B/C funding | Press release | 1-3 months after |
| GitHub Advanced Security purchase | Job requirements | Parallel evaluation |
| AI coding assistant rollout | Engineering blog | During rollout |

### Decision-Making Unit (DMU)

| Role | Influence | Priority | Pain Point |
|------|-----------|----------|------------|
| **CTO / VP Engineering** | Primary decision maker | 🔥 Critical | Developer productivity, security posture |
| **CISO / Head of Security** | Strong influencer | 🔥 Critical | Compliance, risk reduction |
| **Engineering Manager** | User champion | High | Team efficiency, incident prevention |
| **Senior Developers** | End users | Medium | Workflow integration |
| **DevOps Lead** | Technical evaluator | High | CI/CD integration |
| **Procurement** | Final approver | Medium | Budget, contract terms |

### Budget Authority

- **Champion:** Director of Engineering or Security
- **Budget Holder:** VP Engineering or CISO
- **Typical Budget:** $10k-$50k annually for security tooling
- **Approval Threshold:** Usually < $25k can be approved by VP

---

## Tier 2: Secondary ICP - Agencies & Consultancies

### Firmographics

| Attribute | Criteria |
|-----------|----------|
| **Type** | Digital agencies, dev shops, consultancies |
| **Size** | 25-200 employees |
| **Clients** | Enterprise or regulated industry clients |
| **Services** | Custom software development, digital transformation |

### Unique Pain Points

1. **Client Compliance Requirements**
   - Must meet client security standards
   - Client audits of vendor security
   - Proof of secret scanning in deliverables

2. **Code Handoff Risks**
   - Multiple client codebases
   - Risk of cross-contaminating secrets
   - Client secrets in test environments

3. **Reputation Risk**
   - Single leak affects multiple clients
   - Contract liability for security incidents

### Buying Triggers

- New enterprise client with strict security requirements
- Client security questionnaire identifying gaps
- Competitive pressure from agencies with better security posture

---

## Tier 3: Tertiary ICP - Regulated Industries

### Firmographics

| Attribute | Criteria |
|-----------|----------|
| **Industries** | Fintech, Healthcare, Insurance, Government |
| **Size** | 100-1000 employees |
| **Compliance** | SOC2, ISO 27001, HIPAA, PCI-DSS |
| **Data Sensitivity** | PII, PHI, financial data |

### Unique Pain Points

1. **Audit Requirements**
   - Annual compliance audits
   - Evidence of security controls
   - Audit trail documentation

2. **Breach Consequences**
   - Regulatory fines
   - Reputation damage
   - Customer notification requirements

3. **Vendor Management**
   - Security reviews for all tools
   - Data residency requirements
   - Self-hosted preferences

### Buying Triggers

- Audit findings requiring remediation
- New regulatory requirements
- Board-level security mandate
- Breach at competitor

---

## Tier 4: Niche ICP - Open Source Companies

### Firmographics

| Attribute | Criteria |
|-----------|----------|
| **Type** | Commercial open source, developer tools |
| **Model** | Open core, managed service, or SaaS |
| **Community** | Active GitHub presence |
| **Values** | Open source philosophy, community trust |

### Unique Pain Points

1. **Public Code Risk**
   - Open source repositories
   - Higher exposure of secrets
   - Community contributors with varying security awareness

2. **Trust Imperative**
   - Community trust is core asset
   - Security incident damages brand
   - Need to demonstrate security leadership

3. **Contributor Management**
   - External contributors
   - No control over development environments
   - Need automated prevention

---

## ICP Scoring Matrix

Score prospects 1-5 on each criterion. Total score determines priority:

| Criterion | Weight | Score |
|-----------|--------|-------|
| Engineering team size (20-200) | 15% | ___/5 |
| CI/CD maturity (GitHub/GitLab) | 15% | ___/5 |
| Compliance requirements | 20% | ___/5 |
| AI tool adoption | 15% | ___/5 |
| Recent funding/security hire | 15% | ___/5 |
| Budget fit ($10k-$50k) | 20% | ___/5 |
| **Total Score** | 100% | ___/25 |

### Priority Buckets

| Score | Priority | Action |
|-------|----------|--------|
| 20-25 | 🔥 Tier 1 | Immediate outreach, AE assignment |
| 15-19 | High | Nurture sequence, SDR follow-up |
| 10-14 | Medium | Marketing nurture, re-evaluate quarterly |
| <10 | Low | Automated nurture only |

---

## Anti-ICP (Who NOT to Sell To)

Avoid these profiles to reduce churn and support burden:

| Profile | Why to Avoid | Red Flags |
|---------|--------------|-----------|
| **Solo developers** | No budget, support burden | Single-person company |
| **Non-tech companies** | No CI/CD, low secret risk | IT outsourced, no developers |
| **Enterprise dinosaurs** | 12+ month sales cycle | Requires RFP, procurement-heavy |
| **Price-only buyers** | High churn, low expansion | "Just need basic scanning" |
| **No compliance needs** | Can't justify Enterprise tier | "We're too small for SOC2" |
| **Mercurial VCS** | No git integration | SVN, Perforce only |

---

## ICP-Based Messaging

### For CTOs (Primary Decision Maker)

> "Azath prevents secrets from reaching production without slowing down your developers. With AI-assisted coding on the rise, you need automated protection that works at machine speed."

**Key Messages:**
- Developer productivity + security
- AI-ready protection
- Compliance without friction
- 90% reduction in security incidents

### For CISOs (Strong Influencer)

> "Azath provides the audit trails, compliance reports, and policy enforcement you need for SOC2, while actually getting adopted by developers."

**Key Messages:**
- Complete audit trail
- SOC2/ISO compliance reports
- Organization-wide policy enforcement
- Shift-left security

### For Engineering Managers (User Champion)

> "Azath catches secrets before they hit git, so your team never has to rotate production keys or explain a breach to customers."

**Key Messages:**
- Prevents embarrassing incidents
- No workflow disruption
- Works with existing git hooks
- Fast scanning (<100ms)

---

## ICP Data Sources

### Lead Discovery

| Source | Best For | Tool |
|--------|----------|------|
| GitHub | Open source companies, tech stack | GitHub Search |
| LinkedIn Sales Navigator | Funding news, new hires | LinkedIn SN |
| Crunchbase | Funding rounds, company size | Crunchbase Pro |
| StackShare | Technology adoption | StackShare |
| Job Boards | CI/CD adoption, compliance needs | LinkedIn Jobs |
| Conference Attendees | Active buyers, budget | Conference lists |

### Intent Signals

| Signal | Source | Priority |
|--------|--------|----------|
| Pricing page visit + return | Website analytics | 🔥 Hot |
| Demo request | Website form | 🔥 Hot |
| Competitor evaluation | G2/Capterra reviews | 🔥 Hot |
| Compliance job posting | LinkedIn Jobs | Warm |
| GitHub security scanning topic | GitHub | Warm |
| Open source contributor | GitHub | Nurture |

---

## ICP Review Schedule

- **Monthly:** Review closed-won/lost against ICP, refine scoring
- **Quarterly:** Analyze expansion/churn by ICP tier, adjust priorities
- **Annually:** Full ICP refresh based on market changes

---

## Success Metrics by ICP

| Metric | Tier 1 Target | Tier 2 Target | Tier 3 Target |
|--------|---------------|---------------|---------------|
| Conversion rate (demo to close) | 35% | 25% | 30% |
| Average contract value | $18k | $12k | $25k |
| Sales cycle length | 30 days | 45 days | 60 days |
| Annual expansion rate | 25% | 15% | 20% |
| Logo churn rate | <8% | <12% | <10% |
