export default function AiScanPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">AI-Powered Scanning</h1>
            <p className="text-lg text-gray-300 font-mono">
                The <code className="text-primary">-ai</code> flag enables neural semantic analysis for detecting secrets 
                that traditional regex patterns miss.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Why AI Semantic Detection?</h2>
            <p>
                Traditional regex patterns can only detect known secret formats. The AI-powered scanner understands 
                <strong>context</strong>, <strong>variable semantics</strong>, and <strong>entropy patterns</strong> to catch:
            </p>
            <ul className="list-disc list-inside space-y-2 ml-4 my-4">
                <li>Novel secret formats not in pattern databases</li>
                <li>Obfuscated or encoded credentials</li>
                <li>Context-dependent false positives</li>
                <li>Semantic patterns (variable names indicating secrets)</li>
            </ul>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Using the -ai Flag</h2>
            <p>
                Add <code className="text-primary">-ai</code> or <code className="text-primary">--ai</code> to any scan command:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# AI-powered scan of staged files
azath scan -ai

# AI deep scan of entire repository
azath scan-all --ai

# AI check specific files
azath check -ai src/config.js src/auth.ts`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">What AI Detection Analyzes</h2>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 my-6">
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Variable Entropy</h3>
                    <p className="text-sm text-gray-400">
                        Measures randomness in string values. High entropy + context clues = likely secret.
                    </p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Semantic Context</h3>
                    <p className="text-sm text-gray-400">
                        Understands that <code>password = &quot;...&quot;</code> or <code>api_key = &quot;...&quot;</code> 
                        are suspicious regardless of value format.
                    </p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Assignment Patterns</h3>
                    <p className="text-sm text-gray-400">
                        Detects hardcoded values assigned to variables with secret-indicating names.
                    </p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">False Positive Filtering</h3>
                    <p className="text-sm text-gray-400">
                        AI context awareness reduces false positives from test data and documentation.
                    </p>
                </div>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">AI Detection Confidence Levels</h2>
            <table className="w-full border-collapse my-4">
                <thead>
                    <tr className="border-b border-border">
                        <th className="text-left py-2 px-4">Level</th>
                        <th className="text-left py-2 px-4">Confidence</th>
                        <th className="text-left py-2 px-4">Action</th>
                    </tr>
                </thead>
                <tbody className="text-sm">
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-red-400 font-bold">CRITICAL</td>
                        <td className="py-2 px-4">95%+</td>
                        <td className="py-2 px-4">Blocked commit - definite secret detected</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-orange-400 font-bold">HIGH</td>
                        <td className="py-2 px-4">85-94%</td>
                        <td className="py-2 px-4">Blocked commit - likely secret</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-yellow-400 font-bold">MEDIUM</td>
                        <td className="py-2 px-4">70-84%</td>
                        <td className="py-2 px-4">Warning - suspicious pattern, review recommended</td>
                    </tr>
                    <tr>
                        <td className="py-2 px-4 text-blue-400 font-bold">INFO</td>
                        <td className="py-2 px-4">50-69%</td>
                        <td className="py-2 px-4">Noted for review, does not block commit</td>
                    </tr>
                </tbody>
            </table>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Example Output</h2>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`$ azath scan -ai

◈ NEURAL CONTAINMENT ACTIVE ◈
Model: azath-semantic-v2

→ Analyzing variable entropy... COMPLETE
→ Detecting semantic patterns... COMPLETE
→ Evaluating context clues... COMPLETE

🧠 AI DETECTION: HIGH ENTROPY ASSIGNMENT
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FILE:       auth.js:42
  CONTEXT:    api_key = "sk_live_51M..."
  CONFIDENCE: 98.7% (Semantic Analysis)
  REASONING:  Variable name "api_key" + high entropy 
              string + Stripe prefix pattern

⚠️ AI SUSPICIOUS: CONTEXTUAL RISK
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  FILE:       utils/helper.ts:18
  CONTEXT:    password = process.env.PASS
  CONFIDENCE: 72% (Context Analysis)
  REASONING:  Variable named "password" - verify env var 
              usage pattern

✓ AI SCAN COMPLETE. 1 CRITICAL, 1 WARNING.`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Combining with Other Flags</h2>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# AI scan with strict mode
azath scan -ai --strict

# AI scan with custom config
azath scan-all -ai --config ./custom-azath.yml

# AI scan with JSON output for CI
azath scan -ai --format json`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Performance Considerations</h2>
            <table className="w-full border-collapse my-4">
                <thead>
                    <tr className="border-b border-border">
                        <th className="text-left py-2 px-4">Scan Type</th>
                        <th className="text-left py-2 px-4">Typical Speed</th>
                        <th className="text-left py-2 px-4">Best For</th>
                    </tr>
                </thead>
                <tbody className="text-sm">
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4">Standard</td>
                        <td className="py-2 px-4">&lt; 10ms</td>
                        <td className="py-2 px-4">Pre-commit hooks, fast CI</td>
                    </tr>
                    <tr>
                        <td className="py-2 px-4">AI-Powered</td>
                        <td className="py-2 px-4">50-200ms</td>
                        <td className="py-2 px-4">Deep scans, novel detection</td>
                    </tr>
                </tbody>
            </table>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Configuration</h2>
            <p>
                Configure AI behavior in your <code className="text-primary">azath.yaml</code>:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`# azath.yaml
ai:
  # Enable AI by default for all scans
  enabled: false
  
  # Confidence threshold for blocking (0-100)
  block_threshold: 85
  
  # Enable semantic analysis
  semantic_analysis: true
  
  # Enable entropy detection
  entropy_detection: true
  
  # Custom semantic patterns
  semantic_patterns:
    - variable: "internal_token"
      confidence_boost: 20
    - variable: "staging_key"
      confidence_boost: 10`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Best Practices</h2>
            <ul className="list-disc list-inside space-y-2 ml-4">
                <li><strong>Use standard mode</strong> for pre-commit hooks (speed)</li>
                <li><strong>Use AI mode</strong> for CI/CD pipelines and deep audits</li>
                <li><strong>Review MEDIUM/INFO</strong> detections to tune your allowlist</li>
                <li><strong>Combine both</strong>: Standard for commit, AI for PR checks</li>
            </ul>
        </div>
    )
}
