export default function DocsPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Getting Started</h1>
            <p className="text-lg text-gray-300 font-mono">
                Azath is an AI-powered secret scanner designed to block credentials before they enter your commit history.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Quick Start</h2>
            <p>Install the binary using our install script (macOS/Linux):</p>

            <div className="bg-black border border-border p-4 rounded-none my-4">
                <code className="text-primary font-mono text-sm">curl -sSL https://azath.sh/install.sh | sh</code>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">First Scan</h2>
            <p>Navigate to your project directory and run:</p>

            <div className="bg-black border border-border p-4 rounded-none my-4">
                <code className="text-primary font-mono text-sm">azath scan</code>
            </div>

            <p className="mt-4">
                This will scan all staged files by default. To scan the entire repository history, use:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4">
                <code className="text-primary font-mono text-sm">azath scan --all</code>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">AI-Powered Scanning</h2>
            <p>
                Azath includes <strong>AI semantic detection</strong> that understands context, variable entropy, and intent 
                to catch secrets that regex patterns might miss.
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# Enable AI-powered semantic analysis
azath scan -ai

# AI deep scan of entire repository
azath scan-all --ai`}</pre>
            </div>

            <div className="bg-gradient-to-r from-primary/10 to-transparent border-l-2 border-primary p-4 my-6">
                <h3 className="font-bold mb-2">◈ Neural Containment Protocol</h3>
                <p className="text-sm text-gray-300">
                    The AI mode analyzes variable names, entropy, and semantic context to detect novel secret formats 
                    and reduce false positives. Perfect for CI/CD pipelines and deep security audits.
                </p>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Next Steps</h2>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 my-6">
                <a href="/docs/installation" className="block bg-black border border-border p-4 hover:border-primary transition-colors group">
                    <h3 className="text-primary font-bold mb-2 group-hover:text-white">Installation</h3>
                    <p className="text-sm text-gray-400">Detailed install options and requirements</p>
                </a>
                <a href="/docs/config" className="block bg-black border border-border p-4 hover:border-primary transition-colors group">
                    <h3 className="text-primary font-bold mb-2 group-hover:text-white">Configuration</h3>
                    <p className="text-sm text-gray-400">Customize azath.yaml for your project</p>
                </a>
                <a href="/docs/ai-scan" className="block bg-black border border-border p-4 hover:border-primary transition-colors group">
                    <h3 className="text-primary font-bold mb-2 group-hover:text-white">AI Scanning</h3>
                    <p className="text-sm text-gray-400">Deep semantic analysis and neural detection</p>
                </a>
                <a href="/docs/pre-commit" className="block bg-black border border-border p-4 hover:border-primary transition-colors group">
                    <h3 className="text-primary font-bold mb-2 group-hover:text-white">Pre-commit</h3>
                    <p className="text-sm text-gray-400">Block secrets before they reach git</p>
                </a>
            </div>
        </div>
    )
}
