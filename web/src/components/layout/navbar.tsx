'use client'

import Link from 'next/link'
import { usePathname } from 'next/navigation'
import { motion } from 'framer-motion'
import { cn } from '@/lib/utils'
import { Github, Menu, X } from 'lucide-react'
import { useState } from 'react'

const links = [
    { href: '/docs', label: 'Documentation' },
    { href: '/pricing', label: 'Pricing' },
]

export function Navbar() {
    const pathname = usePathname()
    const [isOpen, setIsOpen] = useState(false)

    return (
        <nav className="fixed top-0 left-0 right-0 z-50 bg-background/80 backdrop-blur-md border-b border-border">
            <div className="container mx-auto px-4 h-16 flex items-center justify-between max-w-6xl">
                <Link href="/" className="font-bold text-xl tracking-tighter uppercase flex items-center gap-2">
                    <div className="w-3 h-3 bg-primary" />
                    Azath
                </Link>

                {/* Desktop Nav */}
                <div className="hidden md:flex items-center gap-8">
                    {links.map(link => (
                        <Link
                            key={link.href}
                            href={link.href}
                            className={cn(
                                "text-sm font-mono uppercase tracking-wider hover:text-primary transition-colors",
                                pathname.startsWith(link.href) ? "text-primary" : "text-gray-400"
                            )}
                        >
                            {link.label}
                        </Link>
                    ))}

                    <div className="h-4 w-px bg-border mx-2" />

                    <Link href="https://github.com/BabalolaBrainiac/azath" className="text-gray-400 hover:text-white transition-colors">
                        <Github className="w-5 h-5" />
                    </Link>
                </div>

                {/* Mobile Toggle */}
                <button onClick={() => setIsOpen(!isOpen)} className="md:hidden text-white">
                    {isOpen ? <X /> : <Menu />}
                </button>
            </div>

            {/* Mobile Menu */}
            {isOpen && (
                <motion.div
                    initial={{ opacity: 0, y: -20 }}
                    animate={{ opacity: 1, y: 0 }}
                    className="md:hidden absolute top-16 left-0 right-0 bg-background border-b border-border p-4 flex flex-col gap-4"
                >
                    {links.map(link => (
                        <Link
                            key={link.href}
                            href={link.href}
                            onClick={() => setIsOpen(false)}
                            className={cn(
                                "text-sm font-mono uppercase tracking-wider py-2 border-b border-white/5",
                                pathname.startsWith(link.href) ? "text-primary" : "text-gray-400"
                            )}
                        >
                            {link.label}
                        </Link>
                    ))}
                    <Link href="https://github.com/BabalolaBrainiac/azath" className="text-gray-400 hover:text-white transition-colors flex items-center gap-2 py-2">
                        <Github className="w-5 h-5" />
                        GitHub
                    </Link>
                </motion.div>
            )}
        </nav>
    )
}
