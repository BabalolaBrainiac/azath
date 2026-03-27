'use client'

import { motion } from 'framer-motion'
import { Check } from 'lucide-react'
import Link from 'next/link'

const tiers = [
    {
        name: 'Initiate',
        price: '$0',
        description: 'For personal projects and open source.',
        features: [
            'Unlimited local scans',
            'Pre-commit hooks',
            'Basic pattern matching',
            'Community support'
        ]
    },
    {
        name: 'Adept',
        price: '$19',
        period: '/mo',
        description: 'For professional developers and small teams.',
        features: [
            'Everything in Initiate',
            'CI/CD Integration',
            'Custom regex patterns',
            'Priority email support',
            'Team dashboard'
        ],
        highlight: true
    },
    {
        name: 'High House',
        price: 'Custom',
        description: 'For enterprise-grade security and compliance.',
        features: [
            'Everything in Adept',
            'SSO / SAML',
            'Audit logs',
            'Dedicated success manager',
            'On-premise deployment'
        ]
    }
]

export default function PricingPage() {
    return (
        <div className="pt-32 pb-20 container mx-auto px-4 max-w-6xl">
            <div className="text-center mb-20">
                <h1 className="text-4xl md:text-6xl font-bold uppercase mb-6 tracking-tight">
                    Secure Your <span className="text-primary">Legacy</span>
                </h1>
                <p className="text-xl text-gray-400 max-w-2xl mx-auto font-mono">
                    Choose the containment level that fits your scale.
                </p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-8 items-start">
                {tiers.map((tier, index) => (
                    <motion.div
                        key={tier.name}
                        initial={{ opacity: 0, y: 20 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ delay: index * 0.1 }}
                        className={`relative p-8 border-2 ${tier.highlight ? 'border-primary bg-primary/5 shadow-[8px_8px_0px_0px_rgba(255,51,0,0.2)]' : 'border-border bg-black'} flex flex-col h-full hover:border-primary transition-colors duration-300`}
                    >
                        {tier.highlight && (
                            <div className="absolute top-0 right-0 bg-primary text-black text-xs font-bold uppercase px-3 py-1 font-mono transform translate-x-[2px] -translate-y-[2px]">
                                Recommended
                            </div>
                        )}

                        <h3 className="text-2xl font-bold mb-2 font-serif uppercase">{tier.name}</h3>
                        <div className="mb-6 flex items-baseline gap-1">
                            <span className="text-4xl font-mono font-bold">{tier.price}</span>
                            {tier.period && <span className="text-gray-500 font-mono text-sm">{tier.period}</span>}
                        </div>
                        <p className="text-gray-400 mb-8 font-mono text-sm h-10">{tier.description}</p>

                        <ul className="space-y-4 mb-8 flex-1">
                            {tier.features.map(feature => (
                                <li key={feature} className="flex items-start gap-3 text-sm">
                                    <Check className="w-4 h-4 text-primary shrink-0 mt-0.5" />
                                    <span className="text-gray-300">{feature}</span>
                                </li>
                            ))}
                        </ul>

                        <Link
                            href="#"
                            className={`block w-full py-3 text-center font-mono uppercase tracking-wider text-sm border-2 transition-all duration-200 hover:translate-x-[-2px] hover:translate-y-[-2px] hover:shadow-[4px_4px_0px_0px_rgba(255,255,255,1)] ${tier.highlight ? 'bg-primary border-primary text-black hover:bg-primary hover:text-black hover:shadow-[4px_4px_0px_0px_rgba(255,51,0,1)]' : 'border-border text-white hover:border-white hover:bg-white hover:text-black'}`}
                        >
                            Select Plan
                        </Link>
                    </motion.div>
                ))}
            </div>

            <div className="mt-20 border-t border-border pt-10 text-center">
                <p className="text-gray-500 font-mono text-sm">
                    Open Source is free forever. Commercial licenses required for teams &gt; 3 users.
                </p>
            </div>
        </div>
    )
}
