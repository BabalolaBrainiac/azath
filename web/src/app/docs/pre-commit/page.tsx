export default function PreCommitPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Pre-commit Hooks</h1>
            <p className="text-lg text-gray-300 font-mono">
                Use Azath with the pre-commit framework for managing git hooks across multiple languages and tools.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Why Use Pre-commit Framework?</h2>
            <p>
                While Azath&apos;s built-in <code className="text-primary">azath init</code> is sufficient for most projects, 
                the pre-commit framework offers:
            </p>
            <ul className="list-disc list-inside space-y-2 ml-4 my-4">
                <li>Multi-language hook support</li>
                <li>Automatic hook updates</li>
                <li>Consistent configuration across team</li>
                <li>Integration with other tools (linters, formatters)</li>
            </ul>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Installation</h2>
            
            <h3 className="text-xl font-bold font-serif mt-6 mb-3">1. Install Pre-commit</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`pip install pre-commit
# or
brew install pre-commit`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">2. Create Configuration</h3>
            <p>
                Add Azath to your <code className="text-primary">.pre-commit-config.yaml</code>:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">3. Install Hooks</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`pre-commit install`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Available Hooks</h2>
            <table className="w-full border-collapse my-4">
                <thead>
                    <tr className="border-b border-border">
                        <th className="text-left py-2 px-4">Hook ID</th>
                        <th className="text-left py-2 px-4">Description</th>
                    </tr>
                </thead>
                <tbody className="text-sm">
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 font-mono text-primary">azath-scan</td>
                        <td className="py-2 px-4">Scan staged files (pre-commit)</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4 font-mono text-primary">azath-scan-all</td>
                        <td className="py-2 px-4">Deep scan entire repo</td>
                    </tr>
                    <tr>
                        <td className="py-2 px-4 font-mono text-primary">azath-check</td>
                        <td className="py-2 px-4">Check specific files</td>
                    </tr>
                </tbody>
            </table>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Configuration Examples</h2>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">Scan with Arguments</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
        args: ['--strict']`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">Multiple Hooks</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`repos:
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      # Pre-commit scan
      - id: azath-scan
        stages: [commit]
      
      # Pre-push deep scan
      - id: azath-scan-all
        stages: [push]
        args: ['--summary']`}</pre>
            </div>

            <h3 className="text-xl font-bold font-serif mt-6 mb-3">Complete Example</h3>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`repos:
  # General hooks
  - repo: https://github.com/pre-commit/pre-commit-hooks
    rev: v4.5.0
    hooks:
      - id: trailing-whitespace
      - id: end-of-file-fixer
      - id: check-yaml
      - id: check-added-large-files

  # Language-specific hooks
  - repo: https://github.com/psf/black
    rev: 23.12.0
    hooks:
      - id: black

  # Azath secret scanning
  - repo: https://github.com/azathsh/azath
    rev: v0.3.0
    hooks:
      - id: azath-scan
        stages: [commit]`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Manual Run</h2>
            <p>
                Test pre-commit hooks without committing:
            </p>
            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm">
                <pre>{`# Run all hooks on all files
pre-commit run --all-files

# Run only Azath
pre-commit run azath-scan

# Run on specific files
pre-commit run azath-scan --files src/config.js`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Comparison</h2>
            <table className="w-full border-collapse my-4">
                <thead>
                    <tr className="border-b border-border">
                        <th className="text-left py-2 px-4">Feature</th>
                        <th className="text-left py-2 px-4">azath init</th>
                        <th className="text-left py-2 px-4">Pre-commit Framework</th>
                    </tr>
                </thead>
                <tbody className="text-sm">
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4">Setup</td>
                        <td className="py-2 px-4">One command</td>
                        <td className="py-2 px-4">Config file + install</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4">Updates</td>
                        <td className="py-2 px-4">Manual</td>
                        <td className="py-2 px-4">Automatic</td>
                    </tr>
                    <tr className="border-b border-border/50">
                        <td className="py-2 px-4">Multi-language</td>
                        <td className="py-2 px-4">No</td>
                        <td className="py-2 px-4">Yes</td>
                    </tr>
                    <tr>
                        <td className="py-2 px-4">Team Consistency</td>
                        <td className="py-2 px-4">Good</td>
                        <td className="py-2 px-4">Excellent</td>
                    </tr>
                </tbody>
            </table>
        </div>
    )
}
