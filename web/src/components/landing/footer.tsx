import Link from 'next/link'
import { Github, Twitter } from 'lucide-react'

export function Footer() {
    return (
        <footer className="py-12 border-t border-border bg-black">
            <div className="container px-4 mx-auto max-w-6xl flex flex-col md:flex-row justify-between items-center gap-6 font-mono text-sm">

                <div className="flex flex-col items-center md:items-start gap-1">
                    <span className="font-bold uppercase tracking-widest text-foreground">Azath Protocol</span>
                    <span className="text-gray-600 text-xs">v0.4.0 (STABLE)</span>
                </div>

                <div className="flex gap-8 text-xs text-gray-500 uppercase tracking-wider">
                    <Link href="/docs" className="hover:text-primary transition-colors">Docs</Link>
                    <Link href="/pricing" className="hover:text-primary transition-colors">Pricing</Link>
                    <Link href="/legal/privacy" className="hover:text-primary transition-colors">Privacy</Link>
                    <Link href="/legal/terms" className="hover:text-primary transition-colors">Terms</Link>
                </div>

                <div className="text-gray-500 uppercase text-xs">
                    © {new Date().getFullYear()} Azath. All rights reserved.
                </div>

                <div className="flex items-center gap-6">
                    <Link href="https://github.com/BabalolaBrainiac/azath" className="text-gray-500 hover:text-primary transition-colors uppercase tracking-wider flex items-center gap-2">
                        <Github className="w-4 h-4" />
                        <span>GitHub</span>
                    </Link>
                    <Link href="#" className="text-gray-500 hover:text-primary transition-colors uppercase tracking-wider flex items-center gap-2">
                        <Twitter className="w-4 h-4" />
                        <span>Twitter</span>
                    </Link>
                </div>
            </div>
        </footer>
    )
}
