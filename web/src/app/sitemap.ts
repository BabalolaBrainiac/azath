// Frontend migration — branch: feat/web-cloudflare-migration
// STATUS: Ready. Extend URL list when new pages are added before the PR merges.
import type { MetadataRoute } from "next";

export default function sitemap(): MetadataRoute.Sitemap {
  return [
    { url: "https://azath.sh", lastModified: new Date(), changeFrequency: "weekly", priority: 1 },
    { url: "https://azath.sh/pricing", lastModified: new Date(), changeFrequency: "monthly", priority: 0.8 },
    { url: "https://azath.sh/docs", lastModified: new Date(), changeFrequency: "weekly", priority: 0.9 },
    { url: "https://azath.sh/docs/installation", lastModified: new Date(), changeFrequency: "monthly", priority: 0.7 },
    { url: "https://azath.sh/docs/config", lastModified: new Date(), changeFrequency: "monthly", priority: 0.7 },
    { url: "https://azath.sh/docs/patterns", lastModified: new Date(), changeFrequency: "monthly", priority: 0.7 },
    { url: "https://azath.sh/docs/exclusions", lastModified: new Date(), changeFrequency: "monthly", priority: 0.6 },
    { url: "https://azath.sh/docs/ai-scan", lastModified: new Date(), changeFrequency: "monthly", priority: 0.7 },
    { url: "https://azath.sh/docs/pre-commit", lastModified: new Date(), changeFrequency: "monthly", priority: 0.7 },
    { url: "https://azath.sh/docs/ci-cd", lastModified: new Date(), changeFrequency: "monthly", priority: 0.6 },
    { url: "https://azath.sh/legal/privacy", lastModified: new Date(), changeFrequency: "yearly", priority: 0.3 },
    { url: "https://azath.sh/legal/terms", lastModified: new Date(), changeFrequency: "yearly", priority: 0.3 },
  ];
}
