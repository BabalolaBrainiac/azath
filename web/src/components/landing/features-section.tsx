'use client'

import { motion } from 'framer-motion'
import { Brain, Lock, Zap, GitBranch, MessageSquare, ShieldAlert } from 'lucide-react'

const features = [
    {
        icon: Brain,
        title: "AI Semantic Detection",
        description: "Azath doesn't just Regex. It understands context, variable entropy, and intent.",
        doorLabel: "ANCIENT ARCHIVE"
    },
    {
        icon: Zap,
        title: "10ms Scan Time",
        description: "Built in Go. Concurrency native. Your pre-commit hooks will never lag.",
        doorLabel: "STORM KEEP"
    },
    {
        icon: GitBranch,
        title: "Vibecoding Safe",
        description: "Code fast, break nothing. The containment field catches what you miss.",
        doorLabel: "WARREN OF HOLD"
    },
    {
        icon: MessageSquare,
        title: "MCP Integration",
        description: "Native protocol support. Chat with your codebase without leaking its secrets.",
        doorLabel: "AZATH HOUSE"
    },
    {
        icon: ShieldAlert,
        title: "Malazan Containment",
        description: "Ancient architecture for modern leaks. Traps keys before they hit the remote.",
        doorLabel: "T\'LAN IMPRINT"
    },
    {
        icon: Lock,
        title: "Zero-Config",
        description: "100+ preset patterns. AWS, Stripe, OpenAI, Slack—covered out of the box.",
        doorLabel: "K\'CHAIN LIBRARY"
    }
]

export function FeaturesSection() {
    return (
        <section className="py-32 bg-background border-t border-b border-border">
            <div className="container px-4 mx-auto max-w-6xl">
                {/* Section Header */}
                <div className="mb-20 border-l-4 border-primary pl-6">
                    <h2 className="text-4xl md:text-5xl font-bold uppercase mb-4">
                        Constructed for <br />
                        <span className="text-primary">Extreme Stability</span>
                    </h2>
                    <p className="font-mono text-gray-500 uppercase tracking-widest text-sm">
                    // SYSTEM_CAPABILITIES_MANIFEST
                    </p>
                </div>

                {/* Epic Fantasy Doors Grid */}
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                    {features.map((feature, index) => (
                        <motion.div
                            key={index}
                            initial={{ opacity: 0, y: 20 }}
                            whileInView={{ opacity: 1, y: 0 }}
                            viewport={{ once: true }}
                            transition={{ duration: 0.5, delay: index * 0.1 }}
                            className="group relative"
                        >
                            {/* Door Container */}
                            <div className="relative h-[320px] border-2 border-border bg-black overflow-hidden
                                transition-all duration-500 ease-out
                                group-hover:border-primary/50 group-hover:shadow-[0_0_30px_rgba(255,255,255,0.05)]">
                                
                                {/* Door Frame/Arch decorative top */}
                                <div className="absolute top-0 left-0 right-0 h-2 bg-gradient-to-b from-border/50 to-transparent 
                                    transition-all duration-500 group-hover:from-primary/30" />
                                
                                {/* Left door panel - slides open on hover */}
                                <div className="absolute inset-y-0 left-0 w-1/2 bg-gradient-to-r from-border/20 to-transparent
                                    transform origin-left transition-transform duration-700 ease-out
                                    group-hover:-skew-y-2 group-hover:opacity-0" />
                                
                                {/* Right door panel - slides open on hover */}
                                <div className="absolute inset-y-0 right-0 w-1/2 bg-gradient-to-l from-border/20 to-transparent
                                    transform origin-right transition-transform duration-700 ease-out
                                    group-hover:skew-y-2 group-hover:opacity-0" />

                                {/* Glowing light from within - appears on hover */}
                                <div className="absolute inset-0 bg-gradient-to-t from-primary/20 via-primary/5 to-transparent
                                    opacity-0 group-hover:opacity-100 transition-opacity duration-500" />

                                {/* Runes/border decoration that lights up */}
                                <div className="absolute inset-3 border border-border/30 
                                    group-hover:border-primary/40 transition-colors duration-500" />

                                {/* Corner decorations */}
                                <div className="absolute top-3 left-3 w-4 h-4 border-t border-l border-border
                                    group-hover:border-primary transition-colors duration-500" />
                                <div className="absolute top-3 right-3 w-4 h-4 border-t border-r border-border
                                    group-hover:border-primary transition-colors duration-500" />
                                <div className="absolute bottom-3 left-3 w-4 h-4 border-b border-l border-border
                                    group-hover:border-primary transition-colors duration-500" />
                                <div className="absolute bottom-3 right-3 w-4 h-4 border-b border-r border-border
                                    group-hover:border-primary transition-colors duration-500" />

                                {/* Content */}
                                <div className="relative z-10 h-full flex flex-col justify-between p-8">
                                    {/* Top: Door Label (shows normally, fades on hover) */}
                                    <div className="transition-all duration-500 group-hover:opacity-0 group-hover:-translate-y-2">
                                        <span className="text-[10px] font-mono text-border tracking-[0.3em] uppercase">
                                            {feature.doorLabel}
                                        </span>
                                    </div>

                                    {/* Middle: Icon and Title */}
                                    <div className="flex-1 flex flex-col justify-center">
                                        {/* Icon Container - transforms on hover */}
                                        <div className="w-14 h-14 border-2 border-border flex items-center justify-center mb-6
                                            bg-black transition-all duration-500 ease-out
                                            group-hover:border-primary group-hover:shadow-[0_0_20px_rgba(255,255,255,0.1)]
                                            group-hover:scale-110 group-hover:-translate-y-1">
                                            <feature.icon className="w-6 h-6 text-gray-400 
                                                transition-all duration-500 group-hover:text-primary group-hover:scale-110" />
                                        </div>

                                        {/* Title - Glows on hover */}
                                        <h3 className="text-xl font-bold mb-3 font-serif tracking-wide
                                            transition-all duration-500
                                            group-hover:text-white group-hover:drop-shadow-[0_0_8px_rgba(255,255,255,0.3)]">
                                            {feature.title}
                                        </h3>

                                        {/* Description - Highlights on hover */}
                                        <p className="text-gray-500 font-mono text-sm leading-relaxed
                                            transition-all duration-500
                                            group-hover:text-gray-300 group-hover:translate-y-[-2px]">
                                            {feature.description}
                                        </p>
                                    </div>

                                    {/* Bottom: Number with animation */}
                                    <div className="text-right">
                                        <span className="text-xs font-mono text-border 
                                            transition-all duration-500
                                            group-hover:text-primary group-hover:drop-shadow-[0_0_5px_rgba(255,255,255,0.5)]">
                                            0{index + 1}
                                        </span>
                                    </div>
                                </div>

                                {/* Bottom "threshold" glow */}
                                <div className="absolute bottom-0 left-0 right-0 h-1 bg-gradient-to-t from-border to-transparent
                                    group-hover:from-primary/50 transition-all duration-500" />
                            </div>
                        </motion.div>
                    ))}
                </div>
            </div>
        </section>
    )
}
