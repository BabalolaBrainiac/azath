'use client'

import { motion } from 'framer-motion'
import { useState } from 'react'

export function TerminalDemo() {
    const [showAiMode, setShowAiMode] = useState(false)

    return (
        <motion.div
            initial={{ opacity: 0, y: 40 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true }}
            transition={{ duration: 0.8 }}
            className="relative w-full max-w-4xl mx-auto"
        >
            {/* Mode Toggle */}
            <div className="flex justify-center mb-4">
                <div className="inline-flex border border-border bg-black">
                    <button
                        onClick={() => setShowAiMode(false)}
                        className={`px-4 py-2 text-xs font-mono uppercase tracking-wider transition-all
                            ${!showAiMode ? 'bg-primary text-black' : 'text-gray-400 hover:text-white'}`}
                    >
                        Standard Scan
                    </button>
                    <button
                        onClick={() => setShowAiMode(true)}
                        className={`px-4 py-2 text-xs font-mono uppercase tracking-wider transition-all
                            ${showAiMode ? 'bg-primary text-black' : 'text-gray-400 hover:text-white'}`}
                    >
                        AI-Powered Scan (-ai)
                    </button>
                </div>
            </div>

            {/* Terminal */}
            <div className="aspect-video bg-black border-2 border-border shadow-[10px_10px_0px_0px_rgba(0,0,0,1)] overflow-hidden">
                {/* Terminal Header */}
                <div className="flex items-center justify-between px-4 py-2 border-b-2 border-border bg-muted">
                    <div className="font-mono text-xs uppercase tracking-widest text-gray-400">
                        {showAiMode ? '// AZATH_AI_NEURAL_CORE' : '// AZATH_EXEC_SHELL'}
                    </div>
                    <div className="flex gap-2">
                        <div className="w-3 h-3 border border-gray-600 bg-transparent" />
                        <div className="w-3 h-3 border border-gray-600 bg-transparent" />
                        <div className="w-3 h-3 border border-gray-600 bg-primary" />
                    </div>
                </div>

                {/* Content */}
                <div className="p-8 font-mono text-left text-sm relative h-[calc(100%-40px)]">
                    {/* Scanline effect */}
                    <div className="absolute inset-0 bg-[linear-gradient(rgba(18,16,16,0)_50%,rgba(0,0,0,0.25)_50%),linear-gradient(90deg,rgba(255,0,0,0.06),rgba(0,255,0,0.02),rgba(0,0,255,0.06))] z-10 pointer-events-none bg-[length:100%_2px,3px_100%]" />

                    {!showAiMode ? (
                        // Standard Mode
                        <>
                            <div className="text-gray-300">
                                <span className="text-secondary">$</span> git commit -m "add config"
                            </div>

                            <motion.div
                                initial={{ opacity: 0 }}
                                whileInView={{ opacity: 1 }}
                                viewport={{ once: true }}
                                transition={{ delay: 0.5 }}
                                className="mt-4 border-l-2 border-primary pl-4"
                            >
                                <div className="text-primary font-bold mb-2">🏰 AZATH PROTOCOL INITIATED...</div>
                                <div className="text-gray-400">Target: Staged Files</div>
                                <div className="text-gray-400 text-xs">Scanning... [||||||||||||||||||] 100%</div>
                            </motion.div>

                            <motion.div
                                initial={{ opacity: 0 }}
                                whileInView={{ opacity: 1 }}
                                viewport={{ once: true }}
                                transition={{ delay: 1.5 }}
                                className="mt-6"
                            >
                                <div className="bg-primary/20 p-4 border border-primary text-primary">
                                    <div className="font-bold flex items-center gap-2 mb-2">
                                        <span>🚨 CRITICAL CONTAINMENT BREACH</span>
                                    </div>
                                    <div className="grid grid-cols-[120px_1fr] gap-2 text-xs">
                                        <span className="opacity-70">FILE:</span>
                                        <span>config.ts</span>
                                        <span className="opacity-70">TYPE:</span>
                                        <span>Stripe API Key</span>
                                        <span className="opacity-70">PATTERN:</span>
                                        <span>sk_live_51M...</span>
                                    </div>
                                </div>
                                <div className="mt-4 text-red-500 font-bold bg-black inline-block px-2">
                                    ❌ COMMIT BLOCKED. SECRETS SECURED.
                                </div>
                            </motion.div>
                        </>
                    ) : (
                        // AI Mode
                        <>
                            <div className="text-gray-300">
                                <span className="text-secondary">$</span> azath scan <span className="text-primary font-bold">-ai</span>
                            </div>

                            <motion.div
                                initial={{ opacity: 0 }}
                                whileInView={{ opacity: 1 }}
                                viewport={{ once: true }}
                                transition={{ delay: 0.3 }}
                                className="mt-4 border-l-2 border-primary pl-4"
                            >
                                <div className="text-primary font-bold mb-2 flex items-center gap-2">
                                    <span className="animate-pulse">◈</span> 
                                    NEURAL CONTAINMENT ACTIVE
                                    <span className="animate-pulse">◈</span>
                                </div>
                                <div className="text-gray-400">Model: azath-semantic-v2</div>
                                <div className="text-gray-400 text-xs">Initializing semantic analysis engine...</div>
                            </motion.div>

                            <motion.div
                                initial={{ opacity: 0 }}
                                whileInView={{ opacity: 1 }}
                                viewport={{ once: true }}
                                transition={{ delay: 1 }}
                                className="mt-4 text-xs text-gray-500"
                            >
                                <div className="mb-1">→ Analyzing variable entropy... <span className="text-green-400">COMPLETE</span></div>
                                <div className="mb-1">→ Detecting semantic patterns... <span className="text-green-400">COMPLETE</span></div>
                                <div className="mb-1">→ Evaluating context clues... <span className="text-green-400">COMPLETE</span></div>
                            </motion.div>

                            <motion.div
                                initial={{ opacity: 0 }}
                                whileInView={{ opacity: 1 }}
                                viewport={{ once: true }}
                                transition={{ delay: 2 }}
                                className="mt-4"
                            >
                                <div className="bg-gradient-to-r from-primary/20 to-transparent p-4 border-l-2 border-primary">
                                    <div className="font-bold text-primary mb-2 flex items-center gap-2">
                                        <span>🧠 AI DETECTION: HIGH ENTROPY ASSIGNMENT</span>
                                    </div>
                                    <div className="grid grid-cols-[120px_1fr] gap-2 text-xs text-gray-300">
                                        <span className="opacity-70">FILE:</span>
                                        <span>auth.js:42</span>
                                        <span className="opacity-70">CONTEXT:</span>
                                        <span>api_key = &quot;sk_live_...&quot;</span>
                                        <span className="opacity-70">CONFIDENCE:</span>
                                        <span className="text-primary">98.7% (Semantic Analysis)</span>
                                        <span className="opacity-70">REASONING:</span>
                                        <span>Variable name &quot;api_key&quot; + high entropy string + Stripe prefix pattern</span>
                                    </div>
                                </div>
                                
                                <div className="mt-4 bg-gradient-to-r from-orange-500/20 to-transparent p-4 border-l-2 border-orange-500">
                                    <div className="font-bold text-orange-400 mb-2 flex items-center gap-2">
                                        <span>⚠️ AI SUSPICIOUS: CONTEXTUAL RISK</span>
                                    </div>
                                    <div className="grid grid-cols-[120px_1fr] gap-2 text-xs text-gray-300">
                                        <span className="opacity-70">FILE:</span>
                                        <span>utils/helper.ts:18</span>
                                        <span className="opacity-70">CONTEXT:</span>
                                        <span>password = process.env.PASS</span>
                                        <span className="opacity-70">CONFIDENCE:</span>
                                        <span className="text-orange-400">72% (Context Analysis)</span>
                                        <span className="opacity-70">REASONING:</span>
                                        <span>Variable named &quot;password&quot; - verify env var usage pattern</span>
                                    </div>
                                </div>

                                <div className="mt-4 text-primary font-bold bg-black/50 inline-block px-2 border border-primary/50">
                                    ✓ AI SCAN COMPLETE. 1 CRITICAL, 1 WARNING. REVIEW REQUIRED.
                                </div>
                            </motion.div>
                        </>
                    )}
                </div>
            </div>

            {/* Feature Badge */}
            <div className="text-center mt-4">
                <span className="text-xs font-mono text-gray-500">
                    {showAiMode 
                        ? "◈ AI-POWERED SEMANTIC ANALYSIS ◈"
                        : "🏰 STANDARD REGEX PATTERN MATCHING 🏰"
                    }
                </span>
            </div>
        </motion.div>
    )
}
