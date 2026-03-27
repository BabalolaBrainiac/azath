export default function TermsPage() {
    return (
        <div className="container mx-auto px-4 py-32 max-w-4xl">
            <h1 className="text-4xl font-bold font-serif uppercase mb-8">Terms of Service</h1>
            <div className="prose prose-invert max-w-none font-mono text-gray-400">
                <p>Last updated: {new Date().toLocaleDateString()}</p>

                <h3>1. License</h3>
                <p>
                    Azath is open-source software licensed under MIT. You are free to use, modify, and distribute it in accordance with the license terms.
                </p>

                <h3>2. Disclaimer</h3>
                <p>
                    THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND.
                </p>
            </div>
        </div>
    )
}
