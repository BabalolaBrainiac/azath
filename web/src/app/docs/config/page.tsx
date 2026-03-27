export default function ConfigPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Configuration</h1>
            <p className="text-lg text-gray-300 font-mono">
                Customize Azath behavior using the <code className="text-primary">azath.yaml</code> file.
            </p>

            <hr className="border-border my-8" />

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Default Configuration</h2>
            <p>
                Azath looks for a configuration file in the following order:
            </p>
            <ul className="list-disc list-inside space-y-2 ml-4 mb-6">
                <li>Current directory: <code className="text-primary">./azath.yaml</code></li>
                <li>Home directory: <code className="text-primary">~/.config/azath/azath.yaml</code></li>
            </ul>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Example azath.yaml</h2>

            <div className="bg-black border border-border p-4 rounded-none my-4 font-mono text-sm overflow-x-auto">
                <pre>{`version: 1.0.0

exclude:
  - "dist/**"
  - "**/*.lock"
  - "tests/fixtures/**"

patterns:
  - name: "Internal API Key"
    regex: "INT_[A-Z0-9]{16}"
    entropy: 4.5

output:
  format: "table" # json, table, simple
  report_file: "azath-report.json"
`}</pre>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Exclusions</h2>
            <p>
                Azath respects <code className="text-primary">.gitignore</code> by default. You can add additional global exclusions in the config file.
            </p>
        </div>
    )
}
