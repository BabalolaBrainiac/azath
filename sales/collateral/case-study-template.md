# Azath Case Study Template

Use this template to create consistent, compelling case studies with customers.

---

## Case Study Structure

### Title Format

**[Company Type] reduces secret leaks by [X]% and achieves [Compliance Goal] with Azath**

Example: *"Fintech scale-up reduces secret leaks by 95% and achieves SOC2 Type II in 3 months with Azath"*

---

## Section 1: At-a-Glance

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ CUSTOMER OVERVIEW                                                           │
├─────────────────────────────────────────────────────────────────────────────┤
│ Company:      [Company Name]                                                │
│ Industry:     [SaaS / Fintech / Healthcare / etc.]                          │
│ Size:         [X] employees, [Y] developers                                 │
│ Location:     [City, Country / Remote]                                      │
│ Tech Stack:   [GitHub/GitLab, AWS/GCP, etc.]                               │
├─────────────────────────────────────────────────────────────────────────────┤
│ CHALLENGE                                                                   │
│ • [Primary challenge - secret leakage]                                      │
│ • [Secondary challenge - compliance]                                        │
│ • [Tertiary challenge - developer adoption]                                 │
├─────────────────────────────────────────────────────────────────────────────┤
│ SOLUTION                                                                    │
│ Azath Enterprise: [Key features used]                                       │
├─────────────────────────────────────────────────────────────────────────────┤
│ RESULTS                                                                     │
│ • [Metric 1 - X% reduction in secrets]                                      │
│ • [Metric 2 - Y hours saved per month]                                      │
│ • [Metric 3 - Compliance achievement]                                       │
├─────────────────────────────────────────────────────────────────────────────┤
│ QUOTE                                                                       │
│ "[Customer quote about value]"                                              │
│ — [Name], [Title]                                                           │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Section 2: The Challenge

### Background

[2-3 paragraphs about the company, their business, and their engineering organization]

Example:
> [Company Name] is a [type of company] that [what they do]. Founded in [year], 
> they've grown to [size] and serve [customers]. Their engineering team of [N] 
> developers is distributed across [locations], building [product description].

### The Problem

[Detail the specific challenges they faced with secret detection]

**Prompts for customer interview:**
1. How were you handling secret detection before Azath?
2. What triggered the search for a solution?
3. What was the impact of secret leaks on your team?
4. How did developers feel about existing tools?

**Example content:**
> As [Company] scaled, their manual security reviews couldn't keep up with the 
> pace of development. Developers were increasingly using AI coding assistants, 
> which occasionally suggested hardcoded credentials. The security team was 
> spending [X] hours per week on key rotation after leaks.
>
> [Quote from customer about the pain]
>
> The breaking point came when [specific incident or trigger]. They realized 
> they needed an automated solution that could:
> - Catch secrets before they reached git
> - Integrate with their existing CI/CD pipeline
> - Provide audit trails for their upcoming SOC2 audit
> - Be adopted by developers without friction

---

## Section 3: The Solution

### Evaluation Process

[How they found and evaluated Azath]

**Prompts:**
1. What solutions did you evaluate?
2. Why did you choose Azath over alternatives?
3. What was the evaluation process like?

**Example content:**
> [Company] evaluated [GitGuardian, GitHub Advanced Security, TruffleHog] before 
> selecting Azath. Key differentiators included:
> - [Specific feature that mattered]
> - [Price/ value proposition]
> - [Ease of implementation]

### Implementation

[How the rollout happened]

**Prompts:**
1. How long did implementation take?
2. What was the onboarding process like?
3. How did developers respond?

**Example content:**
> Implementation took [X days/weeks], starting with a pilot team of [N] developers 
> before rolling out company-wide. The pre-commit hook setup was [feedback on ease], 
> and the [CI/CD integration] was configured in [timeframe].
>
> [Quote about implementation experience]
>
> Key aspects of their Azath deployment:
> - **[Feature 1]**: How they used it
> - **[Feature 2]**: How they used it
> - **[Feature 3]**: How they used it

---

## Section 4: The Results

### Quantitative Results

| Metric | Before Azath | After Azath | Improvement |
|--------|--------------|-------------|-------------|
| Secret leaks per quarter | X | Y | Z% reduction |
| Hours spent on remediation | X | Y | Z hours saved |
| Time to detect secrets | X hours | Y minutes | Zx faster |
| False positive rate | X% | Y% | Z% reduction |
| Compliance audit prep time | X weeks | Y weeks | Z weeks saved |

### Qualitative Results

[The impact on the team and business]

**Prompts:**
1. How has Azath changed your security posture?
2. What do developers say about it?
3. How has it affected your compliance efforts?
4. What would you tell someone considering Azath?

**Example content:**
> Since implementing Azath, [Company] has seen [specific improvements]. The security 
> team now [how their job changed], and developers [how they feel about it].
>
> [Detailed quote about results]
>
> For their SOC2 audit, Azath provided [specific compliance benefit], which 
> [outcome for the audit].

---

## Section 5: Key Takeaways

### Lessons Learned

[Advice for other companies]

**Prompt:**
What advice would you give to other companies considering Azath?

**Example content:**
> [Customer]'s experience offers several lessons for other organizations:
>
> 1. **[Lesson 1]**: Explanation
> 2. **[Lesson 2]**: Explanation
> 3. **[Lesson 3]**: Explanation

### Future Plans

[How they plan to expand Azath usage]

**Example content:**
> Looking ahead, [Company] plans to [future usage], including [specific plans]. 
> They're also excited about [upcoming Azath features].

---

## Section 6: About Azath

```
ABOUT AZATH

Azath is a developer-first secret detection platform that prevents API keys, 
tokens, and credentials from reaching production. With AI-powered detection, 
native MCP integration, and enterprise-grade compliance features, Azath is 
the only scanner built for AI-assisted development teams.

Learn more at azath.sh
```

---

## Interview Question Bank

### Discovery Questions
1. Tell me about your company and engineering team.
2. What does your development workflow look like?
3. What security tools were you using before Azath?

### Problem Questions
4. What challenges were you facing with secret detection?
5. Can you describe a specific incident that motivated the search?
6. How were developers handling security before?
7. What compliance requirements did you have?

### Solution Questions
8. How did you discover Azath?
9. What other solutions did you evaluate?
10. Why did you choose Azath?
11. What features were most important?

### Implementation Questions
12. Walk me through the implementation process.
13. How long did it take to get fully deployed?
14. How did developers react to the tool?
15. What was the learning curve like?

### Results Questions
16. What specific results have you seen?
17. How has this affected your security team's workload?
18. What impact has it had on compliance?
19. Have you quantified time or cost savings?
20. What do developers say about it now?

### Recommendation Questions
21. What would you tell someone considering Azath?
22. What advice would you give for implementation?
23. How do you see your usage evolving?

---

## Case Study Approval Process

1. **Draft** - Write case study based on interview notes
2. **Internal Review** - Sales and marketing review
3. **Customer Review** - Send to customer for accuracy check
4. **Legal Review** - If required by customer
5. **Approval** - Get written approval from customer
6. **Publish** - Post to website and use in sales

---

## Case Study Formats

### Full Version (2-3 pages)
- Complete all sections above
- Include quotes and metrics
- Design for PDF and web

### Executive Summary (1 page)
- At-a-Glance section only
- One key quote
- Design for email attachment

### One-Slide Version
- Title + company logo
- 3 key metrics
- One quote
- Design for presentations

### Social Media Version
- One key metric
- Short quote
- Link to full case study

---

## Case Study Promotion Checklist

- [ ] Published on website
- [ ] Shared on LinkedIn (company + personal)
- [ ] Tweet thread
- [ ] Included in sales deck
- [ ] Added to email signatures
- [ ] Sent to relevant prospects
- [ ] Submitted for industry awards
- [ ] Pitched to tech publications
- [ ] Used in paid social ads
- [ ] Added to nurture sequences

---

## Sample Case Studies to Produce

| Company Type | Industry | Key Angle | Priority |
|--------------|----------|-----------|----------|
| Series B SaaS | Fintech | SOC2 compliance | 🔥 High |
| Digital Agency | Services | Multi-client security | High |
| Healthcare | Healthtech | HIPAA compliance | High |
| Open Source | DevTools | Community trust | Medium |
| E-commerce | Retail | PCI compliance | Medium |
