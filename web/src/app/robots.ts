// Frontend migration — branch: feat/web-cloudflare-migration
// STATUS: Ready. No changes needed — ships as-is with the frontend migration PR.
import type { MetadataRoute } from "next";

export default function robots(): MetadataRoute.Robots {
  return {
    rules: {
      userAgent: "*",
      allow: "/",
      disallow: ["/api/", "/_next/", "/static/"],
    },
    sitemap: "https://azath.sh/sitemap.xml",
  };
}
