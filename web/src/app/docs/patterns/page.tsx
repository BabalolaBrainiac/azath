export default function PatternsPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Custom Patterns</h1>
            <p className="text-lg text-gray-300 font-mono">
                Azath detects 100+ types of secrets out of the box. Define your own custom patterns for organization-specific secrets.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Pattern Categories</h2>
            <p>Built-in patterns cover 12 major categories:</p>
            
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 my-6">
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">AI/ML</h3>
                    <p className="text-sm text-gray-400">OpenAI, Anthropic, Google AI, Hugging Face</p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Cloud Providers</h3>
                    <p className="text-sm text-gray-400">AWS, Azure, GCP credentials</p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Authentication</h3>
                    <p className="text-sm text-gray-400">JWT, OAuth, Bearer tokens</p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Payments</h3>
                    <p className="text-sm text-gray-400">Stripe, PayPal, Square</p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Communication</h3>
                    <p className="text-sm text-gray-400">Twilio, SendGrid, Slack</p>
                </div>
                <div className="bg-black border border-border p-4">
                    <h3 className="text-primary font-bold mb-2">Databases</h3>
                    <p className="text-sm text-gray-400">PostgreSQL, MySQL, MongoDB, Redis</p>
                </div>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">AI Semantic Detection</h2>
            <p>
                Beyond regex patterns, Azath offers <strong>AI-powered semantic detection</strong> with the <code className="text-primary">-ai</code> flag. 
                The AI understands context, variable entropy, and intent to catch secrets that traditional patterns miss.
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# Enable AI semantic detection
azath scan -ai

# AI deep scan
azath scan-all --ai`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">What AI Detection Catches</h3>
            <ul className="list-disc list-inside space-y-2 ml-4">
                <li>Novel secret formats not in pattern databases</li>
                <li>Obfuscated or encoded credentials</li>
                <li>Semantic patterns: variables like <code>password</code>, <code>api_key</code> assigned hardcoded values</li>
                <li>High entropy strings in suspicious contexts</li>
                <li>Context-aware false positive reduction</li>
            </ul>

            <div className="bg-gradient-to-r from-primary/10 to-transparent border-l-2 border-primary p-4 my-6">
                <p className="text-sm">
                    <strong>Pro Tip:</strong> Use standard regex mode for fast pre-commit hooks, 
                    and AI mode for CI/CD pipelines and deep audits. See <a href="/docs/ai-scan" className="text-primary hover:underline">AI-Powered Scan</a> for details.
                </p>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Defining Custom Patterns</h2>
            <p>
                Add custom patterns to your <code className="text-primary">azath.yaml</code>:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`custom_patterns:
  - name: "Internal API Key"
    regex: "company_[a-zA-Z0-9]{32}"
    description: "Internal company API key detected"
    severity: "high"
    
  - name: "Legacy Token"
    regex: "legacy_[a-f0-9]{40}"
    description: "Legacy authentication token"
    severity: "critical"`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Severity Levels</h2>
            <table className="w-full border-collapse my-4">
                <thead>
                    <tr className="border-b border-border">
                        <th className="text-left py-2 px-4">Level</th>
                        <th className="text-left py-2 px-4">Description</th>
                        <th className="text-left py-2 px-4">Action</th>
                    </tr>
                </thead>
                <tbody className="text-sm">
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-red-400 font-bold">Critical</td>
                        <td className="py-2 px-4">Production secrets, private keys</td>
                        <td className="py-2 px-4">Immediate rotation</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-orange-400 font-bold">High</td>
                        <td className="py-2 px-4">API keys, tokens, credentials</td>
                        <td className="py-2 px-4">Rotate within 24h</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 text-yellow-400 font-bold">Medium</td>
                        <td className="py-2 px-4">Config files, internal references</td>
                        <td className="py-2 px-4">Review and fix</td>
                    </tr>
                    <tr>
                        <td className="py-2 px-4 text-gray-400 font-bold">Low</td>
                        <td className="py-2 px-4">Internal IPs, test credentials</td>
                        <td className="py-2 px-4">Optional review</td>
                    </tr>
                </tbody>
            </table>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Pattern Guidelines</h2>
            <ul className="list-disc list-inside space-y-2 ml-4">
                <li><strong>Be specific</strong> — Avoid overly broad patterns</li>
                <li><strong>Test thoroughly</strong> — Check for false positives</li>
                <li><strong>Document clearly</strong> — Explain what the pattern detects</li>
                <li><strong>Use anchors</strong> — <code className="text-primary">^</code> and <code className="text-primary">$</code> to match full strings</li>
                <li><strong>Escape properly</strong> — Double backslashes in YAML</li>
            </ul>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Managing Patterns</h2>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# List all active patterns
azath patterns list

# Check pattern version
azath patterns version

# Update patterns
azath patterns update`}</pre>
            </div>
        </div>
    )
}
