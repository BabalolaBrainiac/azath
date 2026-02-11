---
description: Step-by-step tutorial for securing a Next.js application with Azath secret scanning.
keywords: nextjs security, next.js secret scanner, react security tutorial, secure nextjs app
---

# Tutorial: Secure a Next.js App

Learn how to protect your Next.js application from secret leaks using Azath.

## What You'll Build

A secure Next.js application with:
- Environment variable management
- Pre-commit secret scanning
- CI/CD integration
- Production-safe configuration

## Prerequisites

- Node.js 18+ installed
- A Next.js project (or create one)
- Git installed

## Step 1: Create a Next.js Project

If you don't have a project:

```bash
npx create-next-app@latest my-secure-app
cd my-secure-app
```

## Step 2: Install Azath

```bash
curl -sSL https://azath.sh/install.sh | sh
```

Verify installation:

```bash
azath version
```

## Step 3: Initialize Git and Azath

```bash
# Initialize git
git init

# Initialize Azath
azath init
```

## Step 4: Set Up Environment Variables

### Create Environment Files

```bash
# Create environment files
touch .env.local
.env.production
touch .env.example
```

### Configure .env.local (Development)

```bash
# .env.local - Never commit this!
DATABASE_URL=postgresql://user:password@localhost:5432/mydb
NEXT_PUBLIC_API_URL=http://localhost:3000/api
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...
JWT_SECRET=your-jwt-secret-here
```

### Create .env.example (Safe Template)

```bash
# .env.example - Safe to commit
DATABASE_URL=postgresql://user:password@localhost:5432/mydb
NEXT_PUBLIC_API_URL=http://localhost:3000/api
STRIPE_SECRET_KEY=sk_test_your_key_here
STRIPE_PUBLISHABLE_KEY=pk_test_your_key_here
JWT_SECRET=your-jwt-secret-here
```

### Add to .gitignore

```gitignore
# Environment files
.env
.env.local
.env.*.local
.env.development
.env.production

# But keep example
!.env.example
```

## Step 5: Configure Azath

Create `.azath.yml`:

```yaml
# Azath configuration for Next.js

ignore:
  # Next.js build output
  - ".next/**"
  - "out/**"
  - ".vercel/**"
  
  # Dependencies
  - "node_modules/**"
  
  # Test files
  - "**/*.test.{js,ts,jsx,tsx}"
  - "**/__tests__/**"
  - "**/e2e/**"
  - "**/cypress/**"
  - "**/playwright/**"
  
  # TypeScript
  - "*.tsbuildinfo"

# Allow test/example keys
allowlist:
  - "pk_test_"
  - "sk_test_"
  - "NEXT_PUBLIC_"
```

## Step 6: Create Secure API Routes

### pages/api/auth.js (or app/api/auth/route.js)

```javascript
// ❌ BAD: Hardcoded secret
const JWT_SECRET = "my-secret-key-123";

// ✅ GOOD: Environment variable
const JWT_SECRET = process.env.JWT_SECRET;

export default function handler(req, res) {
  // Use JWT_SECRET for token operations
  const token = jwt.sign(payload, JWT_SECRET);
  // ...
}
```

## Step 7: Test Your Setup

### Create a Test Secret (Intentional)

Create `test-secret.js`:

```javascript
// test-secret.js - This will be detected!
const apiKey = "sk_live_EXAMPLE_KEY_1234567890";
```

### Stage and Try to Commit

```bash
git add test-secret.js
git commit -m "Add test file"
```

Azath should block the commit:

```
🔍 Scanning 1 staged file(s)...

🚨 Secrets Detected:

📄 test-secret.js
────────────────────────────────────────────────────────────
  Stripe API Key           sk_l...xyz:2

❌ 1 secret(s) detected! Commit blocked.
```

### Clean Up

```bash
# Remove the test file
rm test-secret.js
git reset HEAD test-secret.js
```

## Step 8: Access Environment Variables

### Server-Side (Secure)

```javascript
// pages/api/payment.js
export default async function handler(req, res) {
  // ✅ Server-side: Can access all env vars
  const stripe = new Stripe(process.env.STRIPE_SECRET_KEY);
  
  // Process payment...
}
```

### Client-Side (Public Only)

```javascript
// components/PaymentForm.js
export default function PaymentForm() {
  // ✅ Public env vars only
  const stripePromise = loadStripe(process.env.NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY);
  
  // ❌ DON'T do this on client-side
  // const stripe = new Stripe(process.env.STRIPE_SECRET_KEY);
  
  return <form>...</form>;
}
```

## Step 9: Add CI/CD Protection

### GitHub Actions

Create `.github/workflows/security.yml`:

```yaml
name: Security

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  secret-scan:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Install Azath
        uses: azathsh/azath-action@v1
      
      - name: Scan for secrets
        run: azath scan-all --strict
```

## Step 10: Add npm Scripts

Update `package.json`:

```json
{
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "scan": "azath scan-all",
    "scan:watch": "azath watch --config-only"
  }
}
```

## Step 11: Production Deployment

### Vercel

1. Add environment variables in Vercel dashboard
2. Never commit `.env.production`
3. Use preview deployments with separate env vars

### Self-Hosted

```bash
# Set environment variables on server
export DATABASE_URL="postgresql://..."
export STRIPE_SECRET_KEY="sk_live_..."

# Start app
npm start
```

## Step 12: Team Onboarding

Add to `CONTRIBUTING.md`:

```markdown
## Security

We use Azath to prevent secrets from being committed.

### Setup

```bash
# After cloning
cd my-secure-app
azath init
```

### Environment Variables

1. Copy `.env.example` to `.env.local`
2. Fill in your actual values
3. Never commit `.env.local`

### Before Committing

```bash
# Manually scan
npm run scan

# Or let the pre-commit hook handle it
```
```

## Common Issues

### "Cannot find module" for env vars

Ensure env vars are set:

```bash
# Check if set
echo $DATABASE_URL

# Load from file
export $(cat .env.local | xargs)
```

### Next.js Build Fails

Some env vars are required at build time:

```yaml
# .github/workflows/build.yml
- name: Build
  env:
    NEXT_PUBLIC_API_URL: ${{ vars.NEXT_PUBLIC_API_URL }}
  run: npm run build
```

## Summary

Your Next.js app now has:

- ✅ Pre-commit secret scanning
- ✅ Environment variable management
- ✅ CI/CD protection
- ✅ Team-ready documentation

## Next Steps

- [Set up monitoring](https://nextjs.org/docs/app/building-your-application/optimizing)
- [Configure Pro/Enterprise features](../configuration.md)
- [Add more security headers](https://nextjs.org/docs/app/api-reference/next-config-js/headers)

---

*Happy secure coding! 🏰*
