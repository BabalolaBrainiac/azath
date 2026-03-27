export default function PrivacyPage() {
    return (
        <div className="container mx-auto px-4 py-32 max-w-4xl">
            <h1 className="text-4xl font-bold font-serif uppercase mb-8">Privacy Policy</h1>
            <div className="prose prose-invert max-w-none font-mono text-gray-400">
                <p>Last updated: {new Date().toLocaleDateString()}</p>

                <h3>1. Data Collection</h3>
                <p>
                    Azath CLI runs locally on your machine. We do not collect your source code, secrets, or scan results.
                    Telemetry data (CLI version, OS, scan duration) may be collected to improve the tool, but can be disabled via `azath.yaml`.
                </p>

                <h3>2. Usage</h3>
                <p>
                    We use collected telemetry only for performance monitoring and feature prioritization.
                </p>

                <h3>3. Contact</h3>
                <p>
                    For privacy concerns, pleaes open an issue on our GitHub repository.
                </p>
            </div>
        </div>
    )
}
