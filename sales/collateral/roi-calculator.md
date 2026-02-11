# Azath ROI Calculator

## Spreadsheet Formula Reference

Use this calculator to build business cases with prospects. Available as Google Sheets template or Excel file.

---

## Input Variables

### Company Profile

| Variable | Description | Example |
|----------|-------------|---------|
| `DEV_COUNT` | Number of developers | 50 |
| `AVG_SALARY` | Average developer salary | $150,000 |
| `HOURLY_RATE` | Calculated: `AVG_SALARY / 2080` | $72.12 |
| `SECRET_LEAKS_PER_YEAR` | Estimated incidents per year | 3 |
| `HOURS_PER_REMEDIATION` | Hours to rotate keys after leak | 20 |
| `BREACH_COST` | Average breach cost per incident | $50,000 |
| `COMPLIANCE_AUDIT_COST` | Annual compliance preparation | $25,000 |

---

## Cost Calculations

### Current State Costs

#### 1. Secret Leak Remediation

```
ANNUAL_REMEDIATION_COST = SECRET_LEAKS_PER_YEAR 
                          × HOURS_PER_REMEDIATION 
                          × HOURLY_RATE

Example: 3 × 20 × $72.12 = $4,327/year
```

#### 2. Breach Risk Cost

```
EXPECTED_BREACH_COST = SECRET_LEAKS_PER_YEAR 
                       × BREACH_COST 
                       × BREACH_PROBABILITY

Where BREACH_PROBABILITY = 20% (industry average)

Example: 3 × $50,000 × 0.20 = $30,000/year
```

#### 3. Compliance Preparation

```
COMPLIANCE_COST = COMPLIANCE_AUDIT_COST

Example: $25,000/year
```

#### 4. False Positive Overhead

```
FALSE_POSITIVE_COST = DEV_COUNT 
                      × HOURS_PER_WEEK_ON_FALSE_POSITIVES 
                      × 52 
                      × HOURLY_RATE

Where HOURS_PER_WEEK_ON_FALSE_POSITIVES = 0.5 (30 min/week)

Example: 50 × 0.5 × 52 × $72.12 = $93,756/year
```

### Total Current Cost

```
TOTAL_CURRENT_COST = ANNUAL_REMEDIATION_COST 
                     + EXPECTED_BREACH_COST 
                     + COMPLIANCE_COST 
                     + FALSE_POSITIVE_COST

Example: $4,327 + $30,000 + $25,000 + $93,756 = $153,083/year
```

---

## Azath Investment

### Azath Enterprise Cost

```
BASE_FEE = $500/month × 12 = $6,000/year

PER_SEAT_FEE = MAX(0, DEV_COUNT - 10) × $29/month × 12

Example (50 devs): MAX(0, 50 - 10) × $29 × 12 = 40 × $348 = $13,920/year

ANNUAL_DISCOUNT = IF(PAY_ANNUALLY, 0.17, 0)

AZATH_COST = (BASE_FEE + PER_SEAT_FEE) × (1 - ANNUAL_DISCOUNT)

Example (annual): ($6,000 + $13,920) × 0.83 = $16,534/year
```

### Implementation Cost

```
IMPLEMENTATION_HOURS = 16  (2 days of engineering time)
IMPLEMENTATION_COST = IMPLEMENTATION_HOURS × HOURLY_RATE

Example: 16 × $72.12 = $1,154 (one-time)
```

### Total Year 1 Investment

```
TOTAL_Y1_INVESTMENT = AZATH_COST + IMPLEMENTATION_COST

Example: $16,534 + $1,154 = $17,688
```

---

## Savings Calculations

### With Azath Implementation

| Risk Area | Reduction | Calculation |
|-----------|-----------|-------------|
| Secret leaks | 90% | `ANNUAL_REMEDIATION_COST × 0.9` |
| Breach probability | 80% | `EXPECTED_BREACH_COST × 0.8` |
| Compliance prep | 70% | `COMPLIANCE_COST × 0.7` |
| False positives | 80% | `FALSE_POSITIVE_COST × 0.8` |

```
TOTAL_SAVINGS = (ANNUAL_REMEDIATION_COST × 0.9)
                + (EXPECTED_BREACH_COST × 0.8)
                + (COMPLIANCE_COST × 0.7)
                + (FALSE_POSITIVE_COST × 0.8)

Example: $3,894 + $24,000 + $17,500 + $75,005 = $120,399/year
```

---

## ROI Summary

### Year 1

```
NET_BENEFIT_Y1 = TOTAL_SAVINGS - TOTAL_Y1_INVESTMENT

Example: $120,399 - $17,688 = $102,711

ROI_Y1 = (NET_BENEFIT_Y1 / TOTAL_Y1_INVESTMENT) × 100

Example: ($102,711 / $17,688) × 100 = 581%

PAYBACK_PERIOD_MONTHS = (TOTAL_Y1_INVESTMENT / TOTAL_SAVINGS) × 12

Example: ($17,688 / $120,399) × 12 = 1.8 months
```

### Year 2+ (Ongoing)

```
NET_BENEFIT_Y2 = TOTAL_SAVINGS - AZATH_COST

Example: $120,399 - $16,534 = $103,865

ROI_Y2 = (NET_BENEFIT_Y2 / AZATH_COST) × 100

Example: ($103,865 / $16,534) × 100 = 628%
```

---

## 3-Year Projection

```
YEAR 1:
  Investment: $17,688
  Savings: $120,399
  Net Benefit: $102,711

YEAR 2:
  Investment: $16,534
  Savings: $120,399
  Net Benefit: $103,865

YEAR 3:
  Investment: $16,534  
  Savings: $120,399
  Net Benefit: $103,865
  
─────────────────────────────
3-YEAR TOTAL:
  Investment: $50,756
  Savings: $361,197
  Net Benefit: $310,441
  ROI: 612%
```

---

## Scenario Analysis

### Conservative (50% effectiveness)

```
SAVINGS = TOTAL_CURRENT_COST × 0.5 = $76,542
ROI_Y1 = ($76,542 - $17,688) / $17,688 = 333%
```

### Expected (75% effectiveness)

```
SAVINGS = TOTAL_CURRENT_COST × 0.75 = $114,812
ROI_Y1 = ($114,812 - $17,688) / $17,688 = 549%
```

### Optimistic (90% effectiveness)

```
SAVINGS = TOTAL_CURRENT_COST × 0.9 = $137,775
ROI_Y1 = ($137,775 - $17,688) / $17,688 = 679%
```

---

## Intangible Benefits

Not included in calculations but valuable:

| Benefit | Estimated Value |
|---------|-----------------|
| Avoided reputational damage | $100k-$1M+ |
| Developer productivity (no context switching) | $50k-$200k/year |
| Faster compliance audits | $10k-$50k/year |
| Reduced security team toil | $30k-$100k/year |
| Customer trust (security posture) | Immeasurable |

---

## Customer Quote for Business Case

> "We calculated that a single secret leak would cost us approximately 
> $75,000 in engineering time, customer communication, and key rotation. 
> Azath has prevented at least 3 such incidents in our first 6 months—
> that's $225,000 in avoided costs on a $15,000 investment."
> 
> **— VP Engineering, Series B Fintech**

---

## Spreadsheet Template Structure

```
┌────────────────────────────────────────────────────────────────┐
│ AZATH ROI CALCULATOR                                           │
├────────────────────────────────────────────────────────────────┤
│                                                                │
│ INPUTS (Blue cells)                                            │
│ ┌─────────────────┬──────────────────┬─────────────────────┐  │
│ │ Variable        │ Value            │ Notes               │  │
│ ├─────────────────┼──────────────────┼─────────────────────┤  │
│ │ Developer count │ [50]             │ Total team size     │  │
│ │ Avg salary      │ [$150,000]       │ Include benefits    │  │
│ │ Leaks/year      │ [3]              │ Historical average  │  │
│ │ Hours/remediation│ [20]            │ Key rotation, etc   │  │
│ │ Breach cost     │ [$50,000]        │ Include notification│  │
│ │ Compliance cost │ [$25,000]        │ Audit prep time     │  │
│ └─────────────────┴──────────────────┴─────────────────────┘  │
│                                                                │
│ CURRENT COSTS (Auto-calculated)                                │
│ • Remediation:         $4,327                                  │
│ • Breach risk:         $30,000                                 │
│ • Compliance:          $25,000                                 │
│ • False positives:     $93,756                                 │
│ ─────────────────────────────────                              │
│ TOTAL:                 $153,083/year                           │
│                                                                │
│ AZATH INVESTMENT (Auto-calculated)                             │
│ • Platform fee:        $6,000                                  │
│ • Per-seat (40):       $13,920                                 │
│ • Annual discount:     -$3,387                                 │
│ ─────────────────────────────────                              │
│ AZATH TOTAL:           $16,534/year                            │
│                                                                │
│ SAVINGS (Auto-calculated)                                      │
│ • Remediation:         $3,894  (90% reduction)                 │
│ • Breach risk:         $24,000  (80% reduction)                │
│ • Compliance:          $17,500  (70% reduction)                │
│ • False positives:     $75,005  (80% reduction)                │
│ ─────────────────────────────────                              │
│ TOTAL SAVINGS:         $120,399/year                           │
│                                                                │
│ ROI SUMMARY                                                    │
│ • Net Benefit (Y1):    $102,711                                │
│ • ROI (Y1):            581%                                    │
│ • Payback period:      1.8 months                              │
│ • 3-Year NPV:          $310,441                                │
│                                                                │
└────────────────────────────────────────────────────────────────┘
```

---

## Using This Calculator in Sales

1. **Discovery:** Fill in inputs during qualification call
2. **Demo:** Present preliminary ROI based on estimates
3. **Proposal:** Include detailed calculator in business case
4. **Negotiation:** Use conservative scenario to show value even at discount
5. **Close:** Get VP signature on ROI projection as commitment

---

## Google Sheets Formula Quick Reference

```javascript
// Hourly rate
=INPUTS!B2/2080

// Remediation cost  
=INPUTS!B4*INPUTS!B5*B1

// Azath per-seat
=MAX(0,INPUTS!B3-10)*29*12

// Annual discount
=(BASE_FEE+PER_SEAT)*0.17

// Total savings
=SUMPRODUCT(COSTS_RANGE,REDUCTION_RANGE)

// ROI
=(SAVINGS-INVESTMENT)/INVESTMENT

// Payback in months
=(INVESTMENT/SAVINGS)*12
```
