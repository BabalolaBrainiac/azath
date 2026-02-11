# 📧 Onboarding Email Sequence (5 Emails)

## Email 1: Welcome (Immediate)
See `welcome.md`

---

## Email 2: Day 2 - Getting Started

### Subject Lines
1. "Quick wins with Azath 🚀"
2. "Your first scan is just 10 seconds away"
3. "Tip: Set up pre-commit hooks"

### Body
```
Subject: Quick wins with Azath 🚀

Hi {{name}},

How's your first day with Azath going?

Here are 3 quick wins to get the most out of it:

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🏆 QUICK WIN #1: Protect Your Most Important Repo

Pick the project where leaked secrets would hurt most.

Run this:
   cd your-important-project
   azath init        # Set up pre-commit hooks
   azath scan-all    # See what's already there

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🏆 QUICK WIN #2: Try Real-time Watching

In your project directory:
   azath watch

Now edit a file with a fake secret. Watch Azath catch it instantly.

Press Ctrl+C to stop watching.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🏆 QUICK WIN #3: Customize for Your Stack

Create `.azath.yml` in your project root:

   ignore:
     - "**/node_modules/**"
     - "**/*.log"
   
   allowlist:
     - "test-api-key"

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

**What's Next?**

Tomorrow we'll dive into the AI integration with Claude.

Questions? Just reply to this email.

— The Azath Team

P.S. Found Azath useful? A GitHub star helps others discover us:
https://github.com/azathsh/azath ⭐
```

---

## Email 3: Day 4 - AI Integration

### Subject Lines
1. "Use Claude to scan your code 🤖"
2. "The future of security: AI-assisted scanning"
3. "Tip: MCP integration setup"

### Body
```
Subject: Use Claude to scan your code 🤖

Hi {{name}},

One of Azath's coolest features is the Claude integration.

With MCP (Model Context Protocol), Claude can scan your code directly. 
No copy-paste, no context switching.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🤖 HOW TO SET UP

1. Open Claude Desktop settings
2. Add to your config:

   {
     "mcpServers": {
       "azath": {
         "command": "azath",
         "args": ["mcp"]
       }
     }
   }

3. Restart Claude Desktop

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

💬 WHAT YOU CAN DO

Just ask Claude:
• "Scan this project for secrets"
• "Check config/database.yml"
• "Are there any API keys in the codebase?"

Claude will use Azath to scan and report findings directly in your 
conversation.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🎯 WHY THIS MATTERS

AI coding assistants can accidentally:
• Suggest hardcoded credentials
• Auto-complete sensitive patterns
• Commit .env files

With Azath + Claude, your AI pair programmer can now help with security too.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

**Tomorrow**: Learn about custom patterns and advanced configuration.

— The Azath Team
```

---

## Email 4: Day 6 - Advanced Features

### Subject Lines
1. "Power user tips for Azath ⚡"
2. "Custom patterns & advanced config"
3. "Level up your secret scanning"

### Body
```
Subject: Power user tips for Azath ⚡

Hi {{name}},

Ready to become an Azath power user?

Here are advanced features that'll save you time:

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🔧 CUSTOM PATTERNS

Detect secrets specific to your organization:

# .azath.yml
custom_patterns:
  - name: "Company API Key"
    regex: "corp_[a-zA-Z0-9]{32}"
    severity: "critical"
  
  - name: "Internal Token"
    regex: "internal_[a-zA-Z0-9]{20}"
    severity: "high"

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🎯 REDUCING FALSE POSITIVES

Add known-safe patterns to your allowlist:

# .azath.yml
allowlist:
  - "example-api-key"
  - "test-secret-123"
  - "YOUR_API_KEY_HERE"

Use semantic hints to reduce noise:

# .azath.yml
semantic_detection:
  enabled: true
  confidence_threshold: 0.8

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

⚡ PERFORMANCE TUNING

For large repositories:

# Limit scan depth
azath scan-all --depth 3

# Exclude large directories
azath scan-all --exclude "vendor,node_modules"

# Use low-resource mode
azath watch --low-resource

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

📊 UNDERSTANDING OUTPUT

Azath uses severity levels:

☠️ Critical - Passwords, private keys, production secrets
⚔️ High - API keys, tokens, connection strings  
🔱 Medium - Config files, environment variables
📜 Low - Other potential secrets

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

**What's Next?**

Tomorrow we'll share community tips and tricks.

— The Azath Team
```

---

## Email 5: Day 8 - Community & Next Steps

### Subject Lines
1. "You're now part of the Azath community 🏰"
2. "What's next on your security journey?"
3. "Thanks for being an early user"

### Body
```
Subject: You're now part of the Azath community 🏰

Hi {{name}},

You've been using Azath for a week now—how's it going?

We'd love to hear about your experience. Hit reply and tell us:
• What do you like most?
• What could be better?
• Any secrets caught? (Don't share the actual secrets! 😄)

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🌟 JOIN THE COMMUNITY

Discord: [link]
- Get help from other users
- Share tips and tricks  
- Influence the roadmap
- Show off your setup

GitHub: https://github.com/azathsh/azath
- Report bugs
- Request features
- Contribute code
- Star the repo (thanks!)

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

📈 WHAT'S COMING

Here's what's on our roadmap:

🚧 IDE Plugins (VS Code, JetBrains)
🚧 Team Dashboard
🚧 More AI Integrations
🚧 CI/CD Templates
🚧 Windows Support

Follow our progress: https://github.com/azathsh/azath/projects/1

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

💎 UPGRADE TO PRO

Getting value from Azath? PRO adds:

✅ AI-enhanced detection (80% fewer false positives)
✅ Cloud dashboard and history
✅ PDF/document scanning
✅ Priority support

Try free for 14 days:
https://azath.sh/upgrade

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

**Thank You**

Thanks for being an early Azath user. You're helping us build something 
special.

If Azath has saved you from a leaked secret, we'd love to hear about it. 
These stories keep us going!

Here's to safer code,

— The Azath Team

P.S. Know someone who needs Azath? Forward this email or share:
https://azath.sh
```

---

## Sequence Timing

| Email | Day | Trigger | Goal |
|-------|-----|---------|------|
| Welcome | 0 | Install detected | Activation |
| Quick Wins | 2 | +2 days after install | First scan |
| AI Integration | 4 | +4 days after install | Feature discovery |
| Advanced Tips | 6 | +6 days after install | Power usage |
| Community | 8 | +8 days after install | Retention/Upgrade |

## Success Metrics

| Metric | Target |
|--------|--------|
| Open rate | 50%+ |
| Click rate | 15%+ |
| Reply rate | 5%+ |
| Conversion to active user | 40%+ |
