# Azath Sales Metrics & KPIs

## Executive Summary

This document defines the key performance indicators (KPIs) for Azath sales, including pipeline stages, conversion rates, targets, and reporting cadence.

---

## Revenue Targets

### Annual Goals

| Metric | Year 1 | Year 2 | Year 3 |
|--------|--------|--------|--------|
| ARR | $267k | $507k | $1.01M |
| New ARR | $267k | $240k | $503k |
| Expansion ARR | - | $50k | $100k |
| Customers | 15 | 35 | 75 |
| Average Contract Value (ACV) | $18k | $14k | $13k |

### Quarterly Breakdown (Year 1)

| Quarter | New ARR | Customers | ACV |
|---------|---------|-----------|-----|
| Q1 | $30k | 2 | $15k |
| Q2 | $60k | 4 | $15k |
| Q3 | $85k | 5 | $17k |
| Q4 | $92k | 4 | $23k |

---

## Pipeline Architecture

### Sales Stages

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        AZATH SALES PIPELINE                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  LEAD ──► MQL ──► SQL ──► OPP ──► DEMO ──► TRIAL ──► PROPOSAL ──► CLOSED  │
│    │       │       │       │       │        │         │           │        │
│    │       │       │       │       │        │         │           │        │
│    ▼       ▼       ▼       ▼       ▼        ▼         ▼           ▼        │
│  10%      25%     40%     50%     65%      75%       85%         100%      │
│                                                                             │
│  SDR       SDR     AE      AE     AE       AE         AE          AE       │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Stage Definitions

| Stage | Definition | Exit Criteria | Probability |
|-------|------------|---------------|-------------|
| **Lead** | Any inbound or outbound contact | ICP fit confirmed | 10% |
| **MQL** | Marketing Qualified Lead | Engagement scored | 25% |
| **SQL** | Sales Qualified Lead | BANT confirmed | 40% |
| **Opportunity** | Active sales engagement | Pain identified, champion identified | 50% |
| **Demo** | Demo completed | Technical win confirmed | 65% |
| **Trial** | Active product trial | Trial activated | 75% |
| **Proposal** | Proposal sent | Business case approved | 85% |
| **Closed Won** | Contract signed | - | 100% |
| **Closed Lost** | Decision made against | - | 0% |

---

## Conversion Metrics

### Funnel Conversion Rates

| Transition | Target | Measurement |
|------------|--------|-------------|
| Lead → MQL | 30% | Lead scoring |
| MQL → SQL | 40% | SDR qualification |
| SQL → Opportunity | 60% | AE acceptance |
| Opportunity → Demo | 80% | Demo scheduled |
| Demo → Trial | 50% | Trial started |
| Trial → Proposal | 60% | Proposal sent |
| Proposal → Closed Won | 40% | Contract signed |

### Overall Funnel Math

```
100 Leads
  → 30 MQLs (30%)
    → 12 SQLs (40%)
      → 7 Opportunities (60%)
        → 6 Demos (80%)
          → 3 Trials (50%)
            → 2 Proposals (60%)
              → 1 Closed Won (40%)

Overall Lead → Close Rate: 1%
```

### Benchmark Comparison

| Metric | Azath Target | SaaS Average | Top Quartile |
|--------|--------------|--------------|--------------|
| Lead → MQL | 30% | 25% | 35% |
| MQL → SQL | 40% | 30% | 45% |
| SQL → Close | 10% | 8% | 15% |
| Demo → Close | 25% | 20% | 30% |
| Win Rate | 40% | 25% | 45% |

---

## Activity Metrics

### Sales Development (SDR)

| Activity | Daily | Weekly | Monthly |
|----------|-------|--------|---------|
| Calls made | 30 | 150 | 600 |
| Emails sent | 50 | 250 | 1,000 |
| LinkedIn connects | 10 | 50 | 200 |
| Meetings booked | 1 | 5 | 20 |
| SQLs created | - | 3 | 12 |

### Account Executive (AE)

| Activity | Daily | Weekly | Monthly |
|----------|-------|--------|---------|
| Demos completed | 1 | 5 | 20 |
| Discovery calls | 1 | 5 | 20 |
| Proposals sent | - | 2 | 8 |
| Deals closed | - | 1 | 3-4 |
| Pipeline reviews | - | 1 | 4 |

### Sales Manager

| Activity | Weekly | Monthly |
|----------|--------|---------|
| 1:1s with reps | 4 | 16 |
| Pipeline reviews | 4 | 16 |
| Forecast calls | 1 | 4 |
| Deal coaching | 2 | 8 |
| Hiring interviews | - | 4 |

---

## Performance Metrics

### Individual Rep Metrics

#### SDR Scorecard

| Metric | Target | Weight |
|--------|--------|--------|
| SQLs created | 12/month | 30% |
| Meetings booked | 20/month | 25% |
| Activity volume | 100% of goal | 20% |
| Response rates | >20% | 15% |
| Data quality | >95% accurate | 10% |

#### AE Scorecard

| Metric | Target | Weight |
|--------|--------|--------|
| Quota attainment | 100% | 40% |
| Win rate | >35% | 20% |
| Average deal size | >$15k | 15% |
| Sales cycle | <45 days | 15% |
| Forecast accuracy | >80% | 10% |

### Compensation Metrics

| Role | Base | Variable | OTE |
|------|------|----------|-----|
| SDR | $60k | $30k | $90k |
| AE (Mid-Market) | $80k | $80k | $160k |
| AE (Enterprise) | $100k | $100k | $200k |
| Sales Manager | $120k | $80k | $200k |
| VP Sales | $150k | $150k | $300k |

### Quota Planning

| Role | Annual Quota | Monthly Quota |
|------|--------------|---------------|
| SDR | 144 SQLs | 12 SQLs |
| AE (Mid-Market) | $480k ARR | $40k ARR |
| AE (Enterprise) | $800k ARR | $67k ARR |

---

## Financial Metrics

### Customer Acquisition Cost (CAC)

| Component | Target | Calculation |
|-----------|--------|-------------|
| **Blended CAC** | <$12k | Total sales + marketing / new customers |
| **Paid CAC** | <$20k | Paid acquisition costs / new customers |
| **Organic CAC** | <$5k | Organic costs / new customers |

### CAC Payback Period

| Metric | Target | Calculation |
|--------|--------|-------------|
| Months to recover CAC | <12 months | CAC / Monthly gross margin |
| CAC Ratio | <1.0 | New ARR / Sales & Marketing spend |

### Lifetime Value (LTV)

| Metric | Target | Calculation |
|--------|--------|-------------|
| Gross LTV | $54k | ARPU × Gross Margin × Lifetime |
| LTV:CAC Ratio | >3:1 | LTV / CAC |

### Unit Economics

| Metric | Year 1 | Year 2 | Year 3 |
|--------|--------|--------|--------|
| ARPU (Annual) | $18k | $14k | $13k |
| Gross Margin | 85% | 85% | 85% |
| Logo Churn | 10% | 8% | 7% |
| Net Revenue Retention | 100% | 110% | 115% |
| LTV | $54k | $51k | $50k |
| CAC | $12k | $10k | $9k |
| LTV:CAC | 4.5:1 | 5.1:1 | 5.6:1 |

---

## Pipeline Metrics

### Pipeline Coverage

| Metric | Target | Calculation |
|--------|--------|-------------|
| Pipeline coverage ratio | 3:1 | Pipeline value / Quota |
| Weighted pipeline | 2:1 | Weighted pipeline / Quota |
| Pipeline by stage | See below | - |

### Stage Distribution

| Stage | % of Pipeline | Value (at $40k/month quota) |
|-------|---------------|------------------------------|
| Opportunity | 50% | $240k |
| Demo | 25% | $120k |
| Trial | 15% | $72k |
| Proposal | 10% | $48k |
| **Total** | **100%** | **$480k** |

### Pipeline Velocity

| Metric | Target | Calculation |
|--------|--------|-------------|
| Sales cycle length | <45 days | Opp created → Closed won |
| Time to first demo | <7 days | Lead → Demo scheduled |
| Trial duration | 30 days | Trial start → Close |
| Proposal to close | <14 days | Proposal sent → Closed |

### Pipeline Hygiene

| Metric | Target | Action if Below |
|--------|--------|-----------------|
| Data completeness | >95% | Enforce CRM fields |
| Stage accuracy | >90% | Pipeline reviews |
| Close date accuracy | >80% | Forecast training |
| Opportunity age (avg) | <60 days | Stale opp cleanup |

---

## Customer Success Metrics

### Retention Metrics

| Metric | Target | Calculation |
|--------|--------|-------------|
| Logo retention | >90% | Customers retained / Start of period |
| Gross revenue retention | >90% | Revenue retained / Start of period |
| Net revenue retention | >110% | (Revenue + Expansion - Churn) / Start |

### Expansion Metrics

| Metric | Target | Calculation |
|--------|--------|-------------|
| Expansion ARR | 20% of ARR | New revenue from existing customers |
| Upsell rate | 30% | Customers who upgrade |
| Cross-sell rate | 15% | Customers who buy add-ons |

### Health Scoring

| Factor | Weight | Green | Yellow | Red |
|--------|--------|-------|--------|-----|
| Product usage | 30% | Active daily | Weekly | Monthly+ |
| Feature adoption | 25% | >80% | 50-80% | <50% |
| Support tickets | 20% | <2/month | 2-5/month | >5/month |
| NPS score | 15% | >50 | 30-50 | <30 |
| Engagement | 10% | High | Medium | Low |

---

## Reporting Cadence

### Daily

| Report | Owner | Audience |
|--------|-------|----------|
| Activity dashboard | SDR Manager | SDRs |
| Pipeline changes | AE | Self |
| Support escalations | CS | Sales |

### Weekly

| Report | Owner | Audience |
|--------|-------|----------|
| Pipeline review | AE | Sales Manager |
| Forecast call | VP Sales | CEO, Finance |
| Win/loss analysis | Sales Manager | Team |
| Activity review | SDR Manager | SDRs |

### Monthly

| Report | Owner | Audience |
|--------|-------|----------|
| Board sales update | VP Sales | Board |
| Compensation statements | Finance | Reps |
| Pipeline snapshot | Sales Ops | Leadership |
| Territory review | VP Sales | AEs |

### Quarterly

| Report | Owner | Audience |
|--------|-------|----------|
| QBR (Quarterly Business Review) | VP Sales | Board, CEO |
| Territory planning | VP Sales | Sales team |
| Quota setting | VP Sales + Finance | Reps |
| Strategy review | VP Sales | Leadership |

---

## Dashboards

### Sales Leadership Dashboard

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ THIS MONTH                                                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│ ARR: $___k (vs $___k goal)  [████████░░] 80%                               │
│ New Customers: _ (vs _ goal) [████████░░] 80%                               │
│ Pipeline: $___k (___x coverage)                                            │
│ Closed Won: $___k | Closed Lost: $___k                                     │
│ Win Rate: __%                                                               │
├─────────────────────────────────────────────────────────────────────────────┤
│ THIS QUARTER                                                                │
├─────────────────────────────────────────────────────────────────────────────┤
│ ARR: $___k (vs $___k goal)  [████░░░░░░] 40%                               │
│ Forecast: $___k (__% confidence)                                           │
│ Pipeline Created: $___k                                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│ TEAM PERFORMANCE                                                            │
├─────────────────────────────────────────────────────────────────────────────┤
│ Rep 1: ___% to quota | Rep 2: ___% to quota | Rep 3: ___% to quota         │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Individual Rep Dashboard

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ YOUR PERFORMANCE - [MONTH]                                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│ QUOTA: $___k        CLOSED: $___k        PIPELINE: $___k                   │
│ [████████████████░░░░░░░░] 65% to goal                                      │
├─────────────────────────────────────────────────────────────────────────────┤
│ ACTIVITY                                                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│ Calls: __/30 | Emails: __/50 | Demos: __/5 | Proposals: __/2               │
├─────────────────────────────────────────────────────────────────────────────┤
│ PIPELINE                                                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│ Opportunity ($___k) | Demo ($___k) | Trial ($___k) | Proposal ($___k)       │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Metrics Review Checklist

### Weekly Review

- [ ] Pipeline coverage vs. quota
- [ ] Stage progression rates
- [ ] Activity vs. targets
- [ ] Stale opportunity review
- [ ] Forecast accuracy check

### Monthly Review

- [ ] Quota attainment by rep
- [ ] Win/loss ratio
- [ ] Average deal size trend
- [ ] Sales cycle length
- [ ] CAC calculation
- [ ] Pipeline source analysis

### Quarterly Review

- [ ] LTV:CAC ratio
- [ ] Net revenue retention
- [ ] Territory performance
- [ ] Compensation plan effectiveness
- [ ] Quota plan for next quarter
- [ ] Hiring plan vs. targets
