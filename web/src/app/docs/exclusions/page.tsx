export default function ExclusionsPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Exclusions</h1>
            <p className="text-lg text-gray-300 font-mono">
                Configure what files and directories Azath should skip during scanning.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">How Exclusions Work</h2>
            <p>
                Azath respects <code className="text-primary">.gitignore</code> by default. You can add additional 
                exclusions in your <code className="text-primary">azath.yaml</code> config file.
            </p>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Ignore Patterns</h2>
            <p>
                Use glob patterns to exclude files and directories:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`# azath.yaml
exclude:
  # Dependencies
  - "**/node_modules/**"
  - "**/vendor/**"
  - "**/.venv/**"
  
  # Build outputs
  - "**/dist/**"
  - "**/build/**"
  - "**/.next/**"
  
  # Test files
  - "**/test/**"
  - "**/tests/**"
  - "**/*_test.go"
  - "**/*.test.js"
  
  # Test data
  - "**/testdata/**"
  - "**/fixtures/**"
  
  # Documentation
  - "**/docs/examples/**"`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Allowlist</h2>
            <p>
                Mark known safe values to prevent false positives:
            </p>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`# azath.yaml
allowlist:
  # Example keys (exact match)
  - "sk-example-key-for-documentation"
  - "AKIAIOSFODNN7EXAMPLE"
  - "your-api-key-here"
  
  # Regex patterns
  - "^example_[a-z]+$"
  - "^test_key_[0-9]+$"
  - "^placeholder_.*$"`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Common Patterns by Project Type</h2>
            
            <h3 className="text-xl font-bold font-serif mt-6 mb-3">JavaScript/TypeScript</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`exclude:
  - "**/node_modules/**"
  - "**/dist/**"
  - "**/build/**"
  - "**/.next/**"
  - "**/*.min.js"
  - "**/coverage/**"
  - "**/__tests__/**"
  - "**/*.test.{js,ts,jsx,tsx}"`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">Go</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`exclude:
  - "**/vendor/**"
  - "**/testdata/**"
  - "**/*_test.go"
  - "**/mock/**"
  - "**/bin/**"`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">Python</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`exclude:
  - "**/__pycache__/**"
  - "**/.venv/**"
  - "**/venv/**"
  - "**/*.egg-info/**"
  - "**/tests/**"
  - "**/test_*.py"
  - "**/*_test.py"`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Debugging Exclusions</h2>
            <p>
                See what files are being ignored:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`azath scan-all --verbose --show-ignored`}</pre>
            </div>

            <p>
                Test allowlist patterns:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`azath config test-allowlist "your-string-here"`}</pre>
            </div>
        </div>
    )
}
