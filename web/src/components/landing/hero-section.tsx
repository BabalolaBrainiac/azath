'use client'

import { motion } from 'framer-motion'
import { CopyCommand } from '@/components/ui/copy-command'
import { TerminalDemo } from './terminal-demo'
import { ArrowDown } from 'lucide-react'

export function HeroSection() {
    return (
        <section className="relative min-h-screen flex flex-col justify-center items-center overflow-hidden pt-20 pb-20 border-b border-border">

            {/* Brutalist Grid Overlay */}
            <div className="absolute inset-0 z-0 pointer-events-none">
                <div className="w-full h-full border-x border-white/5 max-w-6xl mx-auto" />
            </div>

            <div className="container px-4 z-10 flex flex-col items-center text-center relative max-w-6xl">

                {/* Top Label */}
                <motion.div
                    initial={{ opacity: 0, y: -20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.5 }}
                    className="mb-8 font-mono text-xs tracking-[0.2em] text-primary uppercase border border-primary/30 px-4 py-2 bg-primary/5"
                >
          // Sysit: Containment Protocol v1.0
                </motion.div>

                {/* Headline */}
                <motion.h1
                    initial={{ opacity: 0, scale: 0.95 }}
                    animate={{ opacity: 1, scale: 1 }}
                    transition={{ duration: 0.5, delay: 0.1 }}
                    className="text-5xl md:text-8xl font-bold tracking-tight mb-8 uppercase max-w-4xl relative"
                >
                    The House of Chains
                    <span className="block text-transparent bg-clip-text bg-gradient-to-b from-white to-white/40 mt-2">
                        For Your Secrets
                    </span>

                    {/* Decorative corners */}
                    <div className="absolute -top-4 -left-4 w-8 h-8 border-t-2 border-l-2 border-primary/50" />
                    <div className="absolute -bottom-4 -right-4 w-8 h-8 border-b-2 border-r-2 border-primary/50" />
                </motion.h1>

                {/* Subhead */}
                <motion.p
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    transition={{ duration: 0.5, delay: 0.2 }}
                    className="max-w-2xl text-lg md:text-xl text-gray-400 mb-12 font-mono leading-relaxed border-l-2 border-primary/20 pl-6 text-left md:text-center md:border-l-0 md:pl-0"
                >
                    <span className="text-primary">{`> `}</span>
                    AI-powered containment for the modern stack.<br className="hidden md:block" />
                    Identify 100+ patterns. Trap hardcoded credentials. Block leaks instantly.
                </motion.p>

                {/* CTA */}
                <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.5, delay: 0.3 }}
                    className="flex flex-col items-center gap-8 w-full max-w-md"
                >
                    <CopyCommand command="curl -sSL https://azath.sh/install.sh | sh" />

                    <div className="flex items-center gap-8 text-xs font-mono text-gray-500 uppercase tracking-widest">
                        <span>[ Darwin / Linux / Win64 ]</span>
                        <span>[ MIT LICENSE ]</span>
                    </div>
                </motion.div>

                {/* Terminal Demo */}
                <div className="mt-24 w-full">
                    <TerminalDemo />
                </div>

            </div>

            {/* Scroll Indicator */}
            <motion.div
                animate={{ y: [0, 10, 0] }}
                transition={{ duration: 2, repeat: Infinity }}
                className="absolute bottom-8 left-1/2 -translate-x-1/2 text-primary/50"
            >
                <ArrowDown className="w-6 h-6" />
            </motion.div>
        </section>
    )
}
