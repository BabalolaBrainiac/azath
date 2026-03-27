'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { cn } from '@/lib/utils'

const sidebarLinks = [
    {
        section: 'Introduction',
        items: [
            { href: '/docs', label: 'Getting Started' },
            { href: '/docs/installation', label: 'Installation' },
        ]
    },
    {
        section: 'Configuration',
        items: [
            { href: '/docs/config', label: 'azath.yaml' },
            { href: '/docs/patterns', label: 'Custom Patterns' },
            { href: '/docs/exclusions', label: 'Exclusions' },
        ]
    },
    {
        section: 'AI Features',
        items: [
            { href: '/docs/ai-scan', label: 'AI-Powered Scan' },
        ]
    },
    {
        section: 'Advanced',
        items: [
            { href: '/docs/pre-commit', label: 'Pre-commit Hooks' },
            { href: '/docs/ci-cd', label: 'CI/CD Pipeline' },
        ]
    },
]

export default function DocsLayout({
    children,
}: {
    children: React.ReactNode
}) {
    const pathname = usePathname()

    return (
        <div className="container mx-auto px-4 pt-24 pb-20 max-w-6xl flex flex-col md:flex-row gap-12">
            {/* Sidebar */}
            <aside className="w-full md:w-64 shrink-0">
                <div className="sticky top-24">
                    <h2 className="font-serif text-xl border-b border-border pb-4 mb-6 uppercase">Documentation</h2>
                    <nav className="flex flex-col gap-8">
                        {sidebarLinks.map((section) => (
                            <div key={section.section}>
                                <h3 className={cn(
                                    "text-xs font-mono uppercase mb-3 tracking-widest",
                                    section.section === 'AI Features' ? "text-primary" : "text-gray-500"
                                )}>
                                    {section.section === 'AI Features' && '◈ '}
                                    {section.section}
                                    {section.section === 'AI Features' && ' ◈'}
                                </h3>
                                <ul className="flex flex-col gap-2">
                                    {section.items.map((item) => (
                                        <li key={item.href}>
                                            <Link
                                                href={item.href}
                                                className={cn(
                                                    "text-sm hover:text-primary transition-colors block py-1",
                                                    pathname === item.href ? "text-primary font-bold border-l-2 border-primary pl-3 -ml-[14px]" : "text-gray-400"
                                                )}
                                            >
                                                {item.label}
                                            </Link>
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ))}
                    </nav>
                </div>
            </aside>

            {/* Main Content */}
            <main className="flex-1 min-h-[60vh]">
                <article className="prose prose-invert prose-headings:font-serif prose-headings:uppercase prose-pre:bg-muted prose-pre:border prose-pre:border-border max-w-none">
                    {children}
                </article>
            </main>
        </div>
    )
}
