# Azath Pricing Strategy

## Executive Summary

This document outlines the optimized pricing strategy for Azath to reach $267k ARR and scale to $1M ARR. The recommended approach shifts from pure per-seat pricing to a hybrid model with base platform fees, improving revenue predictability and capturing more value from larger deployments.

---

## Current Pricing Analysis

### Existing Tiers

| Tier | Price | Target | Value Proposition |
|------|-------|--------|-------------------|
| **Core** | Free | Individual developers | Viral adoption, community growth |
| **Pro** | $10/user/month | Power users, small teams | Advanced features, AI detection |
| **Enterprise** | $49/user/month | Teams, organizations | CI/CD, compliance, SSO |

### Current Revenue Model Issues

1. **Low deal sizes**: $49/user caps expansion revenue
2. **Unpredictable revenue**: Pure usage-based makes forecasting difficult
3. **Discount pressure**: Large customers expect volume breaks
4. **Feature-value mismatch**: Compliance features worth more than per-seat price suggests

---

## Pricing Model Options

### Option A: Pure Per-Seat (Current)

```
Enterprise: $49/user/month
Pro: $10/user/month
```

**Pros:**
- Simple to understand
- Scales with customer growth
- Low barrier to entry

**Cons:**
- Revenue unpredictable
- Undervalues platform features
- Hard to justify for small teams
- Discount requests at scale

**Projected ARR:**
- 250 Enterprise seats × $49 = $12,250 MRR
- 1,000 Pro seats × $10 = $10,000 MRR
- **Total: $22,250 MRR ($267k ARR)**

---

### Option B: Base Platform Fee + Per-Seat (RECOMMENDED)

```
Enterprise: $500/month base + $29/user/month
Pro: $10/user/month (unchanged)
```

**Base Fee Includes:**
- Platform infrastructure
- SSO/SAML configuration
- Audit log storage (90 days)
- Compliance report generation
- Policy management console
- Admin dashboard
- Priority support (business hours)

**Per-Seat Includes:**
- Individual CI/CD integrations
- Personal scanning quotas
- Cloud dashboard access
- AI detection features

**Pros:**
- Predictable base revenue
- Better value capture for compliance features
- Encourages wider deployment
- Easier to forecast

**Cons:**
- Higher initial price point
- Requires sales involvement
- May slow small team adoption

**Projected ARR (Conservative):**
- 50 Enterprise customers × $500 base = $25,000 MRR
- 250 Enterprise seats × $29 = $7,250 MRR
- 1,000 Pro seats × $10 = $10,000 MRR
- **Total: $42,250 MRR ($507k ARR)**

**Projected ARR (Target):**
- 100 Enterprise customers × $500 base = $50,000 MRR
- 500 Enterprise seats × $29 = $14,500 MRR
- 2,000 Pro seats × $10 = $20,000 MRR
- **Total: $84,500 MRR ($1.01M ARR)**

---

### Option C: Usage-Based

```
Per-scan pricing: $0.10/scan
Storage: $0.50/GB/month
Overages: Varies by tier
```

**Pros:**
- Aligns with actual usage
- No shelfware concerns
- Appeals to variable workloads

**Cons:**
- Complex billing
- Customer uncertainty
- Difficult to forecast
- Misaligned incentives (discourage scanning)

**Verdict:** Not recommended for primary model. Consider as optional add-on for high-volume scenarios.

---

## Recommended Pricing Framework

### Enterprise Tier: Hybrid Model

| Component | Price | Notes |
|-----------|-------|-------|
| **Base Platform Fee** | $500/month | Minimum commitment, includes first 10 users |
| **Per-Seat Fee** | $29/user/month | Users 11+, unlimited scans |
| **Annual Discount** | 17% (2 months free) | Pay annually: $4,950 base + $290/user |
| **Self-Hosted** | +$200/month | On-premise deployment surcharge |

### Volume Tiers

| Tier | Annual Commitment | Discount |
|------|-------------------|----------|
| Standard | <$10k/year | None |
| Growth | $10k-$50k/year | 10% |
| Scale | $50k-$100k/year | 15% |
| Strategic | >$100k/year | Custom pricing |

### Pro Tier: Unchanged

| Tier | Price | Notes |
|------|-------|-------|
| **Pro Monthly** | $10/user/month | Monthly commitment |
| **Pro Annual** | $100/user/year | 2 months free |

---

## Pricing Scenarios

### Scenario 1: Small Dev Team (15 developers)

**Current Model:**
- 15 × $49 = $735/month = $8,820/year

**Recommended Model:**
- Base: $500/month
- Additional 5 users: 5 × $29 = $145/month
- Total: $645/month = $7,740/year (annual: $6,423)

**Result:** 12% lower cost, but predictable base revenue for Azath

---

### Scenario 2: Mid-Size Company (50 developers)

**Current Model:**
- 50 × $49 = $2,450/month = $29,400/year

**Recommended Model:**
- Base: $500/month (includes 10 users)
- Additional 40 users: 40 × $29 = $1,160/month
- Total: $1,660/month = $19,920/year
- Volume discount (Growth tier): 10% = $17,928/year

**Result:** 39% lower per-seat cost, but $500/month guaranteed base

---

### Scenario 3: Large Enterprise (200 developers)

**Current Model:**
- 200 × $49 = $9,800/month = $117,600/year

**Recommended Model:**
- Base: $500/month (includes 10 users)
- Additional 190 users: 190 × $29 = $5,510/month
- Total: $6,010/month = $72,120/year
- Volume discount (Scale tier): 15% = $61,302/year

**Result:** 48% cost reduction, but Strategic tier opens custom pricing conversation

---

## Packaging Strategy

### Enterprise Package: "Secure"

**Includes:**
- All Pro features
- CI/CD integration (GitHub, GitLab, CircleCI, Jenkins)
- Organization-wide policies
- Audit logs (90-day retention)
- Compliance reports (SOC2, ISO templates)
- SSO/SAML authentication
- Secret remediation workflows
- Admin dashboard
- Priority email support (4-hour SLA)

**Add-ons:**
- Self-hosted deployment: +$200/month
- Extended audit retention (1 year): +$100/month
- 24/7 phone support: +$500/month
- Custom compliance reports: Custom pricing

---

### Pro Package: "Professional"

**Includes:**
- All Core features
- AI-powered detection
- Custom patterns
- Cloud dashboard
- History tracking
- Document scanning (PDF, Word, Excel)
- Slack integration
- Priority email support (24-hour SLA)

---

## Discount Authority Matrix

| Discount Level | Approval | Use Case |
|----------------|----------|----------|
| 0-10% | Account Executive | Standard competitive situation |
| 10-20% | Sales Manager | Multi-year commitment, case study |
| 20-30% | VP Sales | Strategic logo, major reference |
| 30%+ | CEO | Market expansion, competitive displacement |

---

## Implementation Roadmap

### Phase 1: Soft Launch (Month 1-2)
- Update pricing page with new model
- grandfather existing customers
- A/B test with 20% of inbound leads

### Phase 2: Full Rollout (Month 3-4)
- All new Enterprise customers on new model
- Sales team trained on value-based selling
- ROI calculator updated

### Phase 3: Optimization (Month 5-6)
- Analyze conversion rates by segment
- Adjust base/per-seat ratio if needed
- Introduce usage-based add-ons for high-volume customers

---

## Key Metrics to Track

| Metric | Target | Measurement |
|--------|--------|-------------|
| Average Contract Value (ACV) | $15k/year | Post-implementation |
| Sales cycle length | <45 days | From demo to close |
| Win rate | >30% | Against competitors |
| Expansion revenue | 20% annually | Existing customer growth |
| Logo churn | <10% annually | Customer retention |
| Net Revenue Retention | >110% | Including expansion |

---

## Competitive Pricing Comparison

| Vendor | Model | Price Range |
|--------|-------|-------------|
| **Azath (Recommended)** | Base + per-seat | $6k-$60k/year |
| GitGuardian | Per-seat | $40-$80/user/month |
| TruffleHog | Open source + Enterprise | Custom pricing |
| GitHub Secret Scanning | Included in GitHub Advanced Security | $21/user/month |
| Snyk | Usage-based | Custom pricing |

**Positioning:** Premium to open source, competitive with GitGuardian, less expensive than full Snyk platform.

---

## Conclusion

The recommended hybrid pricing model (Base: $500/month + $29/user) provides:

1. **Predictable revenue** through platform fees
2. **Growth alignment** through per-seat component
3. **Value capture** for high-margin compliance features
4. **Scalability** to $1M+ ARR

This model positions Azath as an enterprise solution while remaining accessible to growing teams.
