# 📊 Growth Tracking & Analytics

## Overview

**Purpose**: Track Phase 1 growth metrics, attribute conversions, and optimize marketing efforts.  
**Tools**: Mix of free and paid tools for comprehensive tracking.  
**Reporting**: Weekly dashboards, monthly deep-dives.

---

## Key Metrics to Track

### North Star Metric
```
Weekly Active Users (WAU)
Definition: Unique users who ran at least one scan in the past 7 days
Target: 100 WAU by end of Phase 1
```

### Primary Metrics

| Metric | Definition | Target (30 days) | Tool |
|--------|------------|------------------|------|
| GitHub Stars | Total stargazers | 1,000 | GitHub API |
| CLI Installs | Total installations | 500 | Install script + Go metrics |
| Weekly Active Users | Users with 1+ scan/week | 100 | Telemetry (opt-in) |
| Discord Members | Total community members | 50 | Discord bot |
| Blog Mentions | External mentions | 10 | Google Alerts + manual |

### Secondary Metrics

| Metric | Definition | Target | Tool |
|--------|------------|--------|------|
| Scan Volume | Total scans run | 5,000 | Telemetry |
| Secrets Detected | Total secrets found | 500 | Telemetry |
| Retention (D7) | % active day 7 | 30% | Telemetry |
| Retention (D30) | % active day 30 | 15% | Telemetry |
| NPS Score | User satisfaction | 50+ | In-app survey |

### Channel Metrics

| Channel | Metric | Target | Tracking |
|---------|--------|--------|----------|
| Show HN | Upvotes | 300+ | HN API |
| Show HN | Comments | 80+ | HN API |
| Reddit | Total upvotes | 1,500+ | Manual |
| Reddit | Traffic | 30% of total | UTM |
| Product Hunt | Upvotes | 500+ | PH dashboard |
| Product Hunt | Ranking | Top 3 DevTools | PH dashboard |
| Twitter | Impressions | 100K+ | Twitter Analytics |
| Twitter | Engagement rate | 5%+ | Twitter Analytics |
| LinkedIn | Impressions | 20K+ | LinkedIn Analytics |

---

## Attribution Strategy

### UTM Parameters

Use consistent UTM parameters for all external links:

```
https://azath.sh/?utm_source=SOURCE&utm_medium=MEDIUM&utm_campaign=CAMPAIGN&utm_content=CONTENT
```

**Sources**:
- `github` - GitHub README, releases
- `twitter` - Twitter/X posts
- `linkedin` - LinkedIn posts
- `hackernews` - Hacker News
- `reddit` - Reddit posts
- `producthunt` - Product Hunt
- `newsletter` - Email campaigns
- `blog` - Blog posts
- `direct` - Direct traffic

**Mediums**:
- `social` - Social media posts
- `organic` - Organic search
- `email` - Email campaigns
- `referral` - Referral links
- `paid` - Paid ads (if any)

**Campaigns**:
- `phase1_launch` - Overall launch campaign
- `show_hn` - Show HN launch
- `reddit_week` - Reddit campaign
- `product_hunt` - Product Hunt launch
- `onboarding` - Onboarding emails

**Content** (examples):
- `hero_button` - Main CTA
- `github_star` - GitHub star button
- `install_script` - Install command
- `blog_post_1` - Specific content

### Example URLs

```
# Show HN post
https://azath.sh/?utm_source=hackernews&utm_medium=social&utm_campaign=show_hn&utm_content=post_link

# Reddit r/devops
https://azath.sh/?utm_source=reddit&utm_medium=social&utm_campaign=reddit_week&utm_content=devops_post

# Product Hunt
https://azath.sh/?utm_source=producthunt&utm_medium=social&utm_campaign=product_hunt&utm_content=listing

# Welcome email
https://azath.sh/?utm_source=newsletter&utm_medium=email&utm_campaign=onboarding&utm_content=welcome_cta
```

### Referral Tracking

Add referral parameter for virality tracking:

```
https://azath.sh/?ref=USERNAME
```

Track which users refer others and reward top referrers.

---

## Tools to Use

### Free Tier

| Tool | Purpose | Cost |
|------|---------|------|
| GitHub API | Stars, forks, traffic | Free |
| Google Analytics 4 | Website analytics | Free |
| Google Search Console | SEO tracking | Free |
| Discord bot | Community metrics | Free |
| Twitter Analytics | Social metrics | Free |
| LinkedIn Analytics | Professional network | Free |
| UTM.io | UTM management | Free tier |
| Bitly | Link shortening + clicks | Free tier |

### Paid (When Needed)

| Tool | Purpose | Cost |
|------|---------|------|
| Amplitude | Product analytics | Free tier → $0-2K/mo |
| Mixpanel | Funnel analysis | Free tier → $0-2K/mo |
| Segment | Data pipeline | Free tier → $120+/mo |
| Hotjar | Heatmaps, recordings | Free tier → $39+/mo |
| PostHog | Open source analytics | Self-hosted free |

### Recommended Stack (Phase 1)

**Free Stack** (sufficient for Phase 1):
1. GitHub API for repo metrics
2. Google Analytics 4 for website
3. Discord bot for community
4. Native platform analytics (Twitter, LinkedIn)
5. UTM parameters for attribution
6. Simple dashboard (Notion/Google Sheets)

**Upgrade When**:
- >1,000 weekly active users
- Need funnel analysis
- Multiple touchpoint attribution
- A/B testing at scale

---

## Reporting Dashboard

### Weekly Dashboard (Every Monday)

```
# AZATH WEEKLY METRICS REPORT
Week: [Date Range]

## NORTH STAR
Weekly Active Users: [X] (▲/▼ Y%)

## GROWTH METRICS
GitHub Stars: [X] (▲/▼ Y%)
CLI Installs: [X] (▲/▼ Y%)
Discord Members: [X] (▲/▼ Y%)

## ENGAGEMENT METRICS
Total Scans: [X]
Secrets Detected: [X]
D7 Retention: [X]%
NPS: [X]

## TOP CHANNELS
1. [Channel]: [X]% of traffic
2. [Channel]: [X]% of traffic
3. [Channel]: [X]% of traffic

## HIGHLIGHTS
- [Key win]
- [Key win]

## CONCERNS
- [Issue to watch]

## NEXT WEEK FOCUS
- [Action item]
```

### Monthly Deep Dive

```
# AZATH MONTHLY ANALYTICS REPORT
Month: [Month]

## EXECUTIVE SUMMARY
[2-3 paragraphs on key insights]

## GROWTH FUNNEL
[Visual funnel from impression → install → active → retained]

## COHORT ANALYSIS
[Retention by install week]

## CHANNEL PERFORMANCE
[Detailed breakdown of each channel]

## FEATURE ADOPTION
[Which features are used most]

## QUALITATIVE FEEDBACK
[Themes from user feedback]

## GOALS FOR NEXT MONTH
[Specific, measurable goals]
```

---

## Event Tracking

### Key Events to Track

| Event | Trigger | Properties |
|-------|---------|------------|
| install | Install script runs | os, source, version |
| scan_initiated | User starts scan | scan_type, directory_size |
| scan_completed | Scan finishes | duration, files_scanned, secrets_found |
| secret_found | Secret detected | pattern_type, severity |
| hook_installed | Pre-commit hook installed | repo_type |
| watch_started | File watching started | config |
| watch_alert | Real-time alert triggered | file_type, pattern |
| mcp_connected | MCP server connected | client |
| upgrade_viewed | PRO pricing page viewed | source |
| trial_started | PRO trial started | referrer |
| trial_converted | Trial → paid | days_to_convert |
| trial_cancelled | Trial cancelled | reason |

### Implementation

**Option 1: Google Analytics 4**
```javascript
// Example: Track scan completion
gtag('event', 'scan_completed', {
  'duration_ms': 78,
  'files_scanned': 100,
  'secrets_found': 2,
  'scan_type': 'deep'
});
```

**Option 2: Amplitude**
```javascript
amplitude.track('Scan Completed', {
  duration_ms: 78,
  files_scanned: 100,
  secrets_found: 2
});
```

**Option 3: Custom (Privacy-First)**
```bash
# Send to your own endpoint
curl -X POST https://analytics.azath.sh/event \
  -H "Content-Type: application/json" \
  -d '{
    "event": "scan_completed",
    "properties": {
      "duration_ms": 78,
      "files_scanned": 100
    }
  }'
```

### Privacy Considerations

- **Opt-in only**: Make analytics opt-in, not opt-out
- **No PII**: Never collect personally identifiable information
- **No code content**: Never send file contents or secrets
- **Transparency**: Publish what you collect and why
- **GDPR/CCPA compliant**: Respect data privacy laws

---

## A/B Testing Framework

### What to Test

| Element | Variants | Hypothesis |
|---------|----------|------------|
| Headline | "Beautiful" vs "Fast" vs "AI-ready" | Which resonates most? |
| CTA | "Install Now" vs "Get Started" vs "Try Free" | Which converts better? |
| Pricing display | Monthly vs Annual default | Which generates more revenue? |
| Email subject | Various options | Which gets opened? |

### Simple A/B Test Process

1. **Define hypothesis**: "Headline A will convert 20% better than Headline B"
2. **Split traffic**: 50/50 split
3. **Run test**: Minimum 100 conversions per variant
4. **Analyze**: Statistical significance (p < 0.05)
5. **Implement**: Winner becomes default
6. **Document**: Record learnings

### Tools

- **Free**: Google Optimize (sunsetting), custom implementation
- **Paid**: Optimizely, VWO, Convert
- **Simple**: Just rotate variants weekly and compare

---

## Data Collection Implementation

### Option 1: Minimal (Recommended for Phase 1)

Collect only essential metrics via:
- GitHub API (public data)
- Website analytics (aggregated)
- Manual tracking (spreadsheets)

**Pros**: Zero privacy concerns, simple, fast  
**Cons**: Limited product insights

### Option 2: Moderate

Add anonymized product analytics:
- Scan counts (not contents)
- Feature usage
- Retention metrics

**Pros**: Good insights, still privacy-respecting  
**Cons**: Requires opt-in consent

### Option 3: Comprehensive

Full product analytics with user journeys:
- Funnel analysis
- Cohort retention
- Feature adoption

**Pros**: Deep insights, optimization opportunities  
**Cons**: Complex, privacy concerns, expensive

**Recommendation**: Start with Option 1, move to Option 2 when you have 500+ active users.

---

## Reporting Schedule

| Report | Frequency | Audience | Tool |
|--------|-----------|----------|------|
| Weekly metrics | Monday AM | Core team | Notion/Sheet |
| Channel performance | Weekly | Marketing | Sheet/Dashboard |
| Monthly deep dive | 1st of month | All stakeholders | PDF/Slides |
| Launch post-mortem | After each launch | Core team | Document |
| Quarterly review | End of quarter | Investors/Advisors | Slides |

---

## Success Criteria

### Phase 1 Success (30 days)
- [ ] 1,000 GitHub stars
- [ ] 500 CLI installs
- [ ] 100 weekly active users
- [ ] 50 Discord members
- [ ] 10 blog mentions

### Phase 1 Stretch Goals
- [ ] 2,000 GitHub stars
- [ ] 1,000 CLI installs
- [ ] 250 weekly active users
- [ ] 100 Discord members
- [ ] Product Hunt #1

---

## Action Items

### Week 1 (Before Launch)
- [ ] Set up Google Analytics 4
- [ ] Create UTM parameter guide
- [ ] Set up GitHub API tracking
- [ ] Create reporting dashboard template
- [ ] Define event tracking plan

### Week 2-4 (During Launch)
- [ ] Daily metric checks
- [ ] Channel attribution tracking
- [ ] Weekly team reports
- [ ] Adjust based on data

### Post-Launch
- [ ] Monthly deep dives
- [ ] Cohort analysis
- [ ] Feature adoption tracking
- [ ] Iterate on metrics
