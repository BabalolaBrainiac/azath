export default function InstallationPage() {
    return (
        <div className="space-y-6">
            <h1 className="text-4xl font-bold font-serif uppercase">Installation</h1>
            <p className="text-lg text-gray-300 font-mono mb-10">
                Multiple ways to summon Azath into your environment.
            </p>

            <div className="p-6 border border-primary/20 bg-primary/5 mb-8">
                <h3 className="font-bold text-primary mb-2">PREREQUISITE</h3>
                <p className="text-sm">Go 1.21+ is required if building from source.</p>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">Via Homebrew (macOS)</h2>
            <div className="bg-black border border-border p-4 rounded-none my-4">
                <code className="text-primary font-mono text-sm">brew install azath</code>
            </div>

            <h2 className="text-2xl font-bold font-serif mt-10 mb-4">From Source</h2>
            <div className="bg-black border border-border p-4 rounded-none my-4">
                <code className="text-primary font-mono text-sm">go install github.com/BabalolaBrainiac/azath/cmd/azath@latest</code>
            </div>
        </div>
    )
}
