'use client'

import { useState } from 'react'
import { Check, Copy, Terminal } from 'lucide-react'
import { cn } from '@/lib/utils'
import { motion, AnimatePresence } from 'framer-motion'

interface CopyCommandProps {
    command: string
    className?: string
}

export function CopyCommand({ command, className }: CopyCommandProps) {
    const [copied, setCopied] = useState(false)

    const handleCopy = async () => {
        await navigator.clipboard.writeText(command)
        setCopied(true)
        setTimeout(() => setCopied(false), 2000)
    }

    return (
        <div className={cn(
            "relative group w-full",
            className
        )}>
            <div className="
        flex items-center justify-between
        bg-black
        border-2 border-border
        px-4 py-3
        transition-all duration-200
        hover:border-primary
        hover:translate-x-[-4px] hover:translate-y-[-4px]
        hover:shadow-[4px_4px_0px_0px_rgba(255,51,0,1)]
      ">
                <div className="flex items-center gap-3 overflow-hidden">
                    <Terminal className="w-4 h-4 text-primary shrink-0" />
                    <code className="font-mono text-sm text-gray-300 truncate">
                        {command}
                    </code>
                </div>

                <button
                    onClick={handleCopy}
                    className="ml-4 p-2 text-gray-400 hover:text-white transition-colors"
                    aria-label="Copy command"
                >
                    <AnimatePresence mode='wait' initial={false}>
                        {copied ? (
                            <motion.div
                                key="check"
                                initial={{ scale: 0.5, opacity: 0 }}
                                animate={{ scale: 1, opacity: 1 }}
                                exit={{ scale: 0.5, opacity: 0 }}
                            >
                                <Check className="w-4 h-4 text-primary" />
                            </motion.div>
                        ) : (
                            <motion.div
                                key="copy"
                                initial={{ scale: 0.5, opacity: 0 }}
                                animate={{ scale: 1, opacity: 1 }}
                                exit={{ scale: 0.5, opacity: 0 }}
                            >
                                <div className="text-xs font-mono uppercase tracking-wider hover:text-primary">COPY</div>
                            </motion.div>
                        )}
                    </AnimatePresence>
                </button>
            </div>
        </div>
    )
}
