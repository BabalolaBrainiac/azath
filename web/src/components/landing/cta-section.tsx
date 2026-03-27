'use client'

import { motion } from 'framer-motion'
import { CopyCommand } from '@/components/ui/copy-command'

export function CTASection() {
    return (
        <section className="py-32 relative overflow-hidden flex flex-col items-center text-center bg-muted">
            {/* Striped Background */}
            <div className="absolute inset-0 opacity-10"
                style={{ backgroundImage: 'repeating-linear-gradient(45deg, #000 25%, transparent 25%, transparent 50%, #000 50%, #000 75%, transparent 75%, transparent 100%)', backgroundSize: '10px 10px' }}
            />

            <div className="container px-4 z-10">
                <div className="max-w-4xl mx-auto border-2 border-border bg-background p-12 shadow-[12px_12px_0px_0px_rgba(51,51,51,1)]">
                    <h2 className="text-3xl md:text-5xl font-bold mb-6 tracking-tight uppercase">
                        Initialize Containment
                    </h2>
                    <p className="text-lg text-gray-400 mb-10 font-mono">
                        System ready. One command to secure your workflow.
                    </p>

                    <div className="flex justify-center w-full">
                        <CopyCommand command="curl -sSL https://azath.sh/install.sh | sh" className="max-w-md" />
                    </div>
                </div>
            </div>
        </section>
    )
}
