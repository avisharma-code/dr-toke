import type { NextConfig } from "next";

const SITE_TIER = process.env.SITE_TIER ?? "clearnet";

// The frontend talks to the Go API cross-origin (onion/local dev), so the CSP
// must allow that origin in connect-src — otherwise the browser blocks every
// /api/* fetch (brands, products, etc.). Empty = same-origin only.
const API_ORIGIN = process.env.NEXT_PUBLIC_API_URL ?? "";

const connectSrc = ["'self'", API_ORIGIN].filter(Boolean).join(" ");
// Scraped product images are served from many brand/Shopify CDNs, plus the API
// origin (MinIO-proxied) — allow https sources and the API origin.
const imgSrc = ["'self'", "data:", "blob:", "https:", API_ORIGIN]
  .filter(Boolean)
  .join(" ");

const securityHeaders = [
  { key: "X-DNS-Prefetch-Control", value: "on" },
  {
    key: "Strict-Transport-Security",
    value: "max-age=63072000; includeSubDomains; preload",
  },
  { key: "X-Frame-Options", value: "SAMEORIGIN" },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  {
    key: "Permissions-Policy",
    value: "camera=(), microphone=(), geolocation=()",
  },
  {
    key: "Content-Security-Policy",
    value: [
      "default-src 'self'",
      "script-src 'self' 'unsafe-inline'",
      "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
      "font-src 'self' https://fonts.gstatic.com",
      `img-src ${imgSrc}`,
      `connect-src ${connectSrc}`,
      "frame-ancestors 'none'",
    ].join("; "),
  },
];

const nextConfig: NextConfig = {
  output: "export",
  trailingSlash: true,
  images: { unoptimized: true },

  env: {
    SITE_TIER,
  },

  async headers() {
    return [
      {
        source: "/(.*)",
        headers: securityHeaders,
      },
    ];
  },

  // Resolve workspace packages
  transpilePackages: ["@dr-toke/data", "@dr-toke/ui"],
};

export default nextConfig;
