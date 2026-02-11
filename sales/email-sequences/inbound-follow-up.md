# Inbound Follow-Up Sequence (3-Touch)

## Overview

**Target:** Inbound demo requests, content downloads, trial signups  
**Goal:** Book qualified demo or drive trial activation  
**Duration:** 7 days  
**Expected Conversion:** 60-70% to demo  

---

## Touch 1: Day 0 - Immediate Response

### Trigger
- Demo request form submission
- Pricing page visit + email capture
- Content download (high-intent)

### Subject Line

```
Thanks for your interest in Azath Enterprise
```

### Email Body

```
Hi {{First Name}},

Thanks for reaching out about Azath Enterprise! I'm {{Your Name}}, and I help 
teams like {{Company}} implement secret detection at scale.

I noticed you [downloaded X / requested a demo / visited our pricing page]—
would love to understand what prompted your interest.

A few quick questions to make sure I point you in the right direction:

1. How many developers are on your team?
2. What are you using for secret detection today?
3. Are you working toward any compliance requirements (SOC2, ISO, etc.)?

[Book a 30-minute demo here] — I have availability [Day 1], [Day 2], or [Day 3].

Or if you prefer, just reply to this email with your answers and I'll send 
over relevant resources.

Talk soon,
{{Your Name}}
{{Title}}
Azath
📞 {{Phone}} | 📧 {{Email}}
```

### Notes
- Respond within 5 minutes (ideally)
- Ask qualifying questions
- Provide immediate booking option
- Alternative for email-only preference

---

## Touch 2: Day 2 - The Resource

### Condition
- No response to Day 0 email
- No meeting booked

### Subject Line Options

```
Re: Resources for {{Company}}
```

### Email Body

```
Hi {{First Name}},

Quick follow-up on my note from Monday.

While you're deciding on next steps, I thought you might find these resources 
helpful based on what we typically see from {{Industry}} companies:

📄 [SOC2 Secret Management Checklist]
   — What auditors look for and how to prepare

📊 [ROI Calculator: Secret Detection]
   — Build a business case for your team

📖 [Case Study: Similar Company]
   — How they reduced secret leaks by 95%

All three are no-email-gate—just click and download.

Still interested in a conversation? Grab a time here: [Calendar Link]

Or if these resources answer your questions, just reply "all set" and I'll 
close the loop.

{{Your Name}}
```

### Notes
- Assume helpfulness, not pushiness
- Give value before asking
- Easy opt-out

---

## Touch 3: Day 7 - The Final Call

### Condition
- No response to previous emails
- No meeting booked

### Subject Line Options

```
Should I close your file, {{First Name}}?
```

### Email Body

```
Hi {{First Name}},

I haven't heard back, so I'll assume secret detection isn't a top priority 
for {{Company}} right now—or you've found what you need elsewhere.

No worries either way. Just reply with one of these and I'll take the 
appropriate action:

• "Interested" — I'll follow up with my calendar
• "6 months" — I'll check back later
• "Never" — I'll close your file and stop reaching out

If I don't hear from you, I'll assume "6 months" and follow up then.

Either way, wishing you and {{Company}} the best.

{{Your Name}}

P.S. - If you do want to chat later, just email or call me directly. 
No need to fill out forms again.
```

### Notes
- Final attempt with clear options
- Gives control back to prospect
- Professional exit if no response

---

## Meeting Booked Confirmation

### Trigger
- Prospect books via calendar link

### Subject Line

```
Confirmed: Azath demo on {{Date}} at {{Time}}
```

### Email Body

```
Hi {{First Name}},

You're all set for our demo on {{Date}} at {{Time}} {{Timezone}}.

📅 Calendar invite attached
🔗 Zoom link: {{Zoom Link}}
⏱️ Duration: 30 minutes

To make the most of our time, I'd love to know:

1. What's your biggest challenge with secret detection today?
2. Are you evaluating any other solutions?
3. Who else should join this call? (Happy to reschedule if key stakeholders 
   aren't available)

Also, if you have any specific questions or want me to focus on particular 
features, just reply and let me know.

Looking forward to it!

{{Your Name}}
{{Title}}
Azath
```

### Notes
- Confirm details clearly
- Set agenda expectations
- Gather intel for demo prep

---

## Meeting Reminder (Day Of)

### Trigger
- 1 hour before scheduled demo

### Subject Line

```
Reminder: Azath demo at {{Time}}
```

### Email Body (Short)

```
Hi {{First Name}},

Quick reminder: Our Azath demo is in 1 hour ({{Time}} {{Timezone}}).

Zoom: {{Zoom Link}}

See you soon!

{{Your Name}}
```

---

## No-Show Follow-Up

### Trigger
- Prospect doesn't attend scheduled demo

### Subject Line

```
Sorry we missed you
```

### Email Body

```
Hi {{First Name}},

Sorry we missed you for our demo today. No worries—things come up.

Want to reschedule? Here are some options:
[Calendar Link]

Or if you prefer, just reply with a few times that work for you and I'll 
send over an invite.

If you've decided to go in a different direction, just let me know and 
I'll close the loop.

Thanks,
{{Your Name}}
```

### Notes
- Assume positive intent
- Easy rescheduling
- Graceful exit option

---

## Fast-Track Variant (High-Intent)

### Use When
- Multiple page visits
- Pricing page + demo request
- Enterprise company (500+ employees)

### Touch 1 (Immediate)

```
Subject: Calling you now about Azath Enterprise

Hi {{First Name}},

Saw your demo request come in—thanks for your interest in Azath Enterprise!

Given {{Company}}'s size and the fact that you're evaluating solutions now, 
I wanted to reach out personally.

I tried calling you at {{Phone}} but got voicemail. 

Are you free for a quick 5-minute call right now? I can answer immediate 
questions and get you scheduled for a full demo with the right team members.

Or grab a time here: [Calendar Link]

{{Your Name}}
{{Phone}}
```

### Touch 2 (2 hours later - if no response)

```
Subject: Re: {{First Name}} - Azath Enterprise

Hi {{First Name}},

Following up on my earlier note.

For companies like {{Company}}, I typically recommend our Enterprise 
Consultation (45 minutes) rather than a standard demo. It covers:

• Technical deep-dive with our solutions engineer
• Custom ROI analysis for your team size
• Security questionnaire review
• Implementation timeline planning

Available this week:
• [Day 1] at [Time]
• [Day 2] at [Time]
• [Day 3] at [Time]

Just reply with your preference or book directly: [Calendar Link]

{{Your Name}}
```

---

## Metrics to Track

| Metric | Target | Action if Below |
|--------|--------|-----------------|
| Response rate (24h) | >80% | Review response time |
| Meeting booking rate | >60% | Simplify CTA |
| Meeting show rate | >85% | Add reminders |
| Demo to qualified opp | >75% | Improve qualification |

---

## Automation Rules

```
ON demo request form submission:
  → Send Touch 1 immediately
  → Create CRM opportunity
  → Alert assigned AE (Slack + email)
  → Add to "Inbound - Active" list

IF no response after 48 hours:
  → Send Touch 2
  → Update lead score (-10)

IF no response after 7 days:
  → Send Touch 3
  → Move to nurture sequence
  → Update status to "Nurture"

IF meeting booked:
  → Send confirmation
  → Create calendar hold
  → Send reminder (1h before)
  → Prepare demo environment

IF no-show:
  → Send no-show follow-up
  → Create task for AE to call
  → Reschedule or disqualify
```
