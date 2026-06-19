// apps/web/lib/config.ts
// Feature flags driven by SITE_TIER env var.
// Add new features here, gate them in components.

export const TIER = (process.env.SITE_TIER ?? "clearnet") as "clearnet" | "onion"

export const FEATURES = {
  // Community is CLEARNET-first. Pseudonymous, no PII — so it's safe on clearnet.
  // The onion tier only differs in privacy posture (no analytics, no affiliate links).
  auth:             true,
  reviews:          true,
  forum:            true,
  comments:         true,
  priceTracker:     true,

  // Clearnet only
  affiliateLinks:   TIER === "clearnet",
  analytics:        TIER === "clearnet",

  // Onion only
  rawDataDumps:     TIER === "onion",

  // Both tiers
  survey:           true,
  harmReduction:    true,
  legalGuide:       true,
  brandDirectory:   true,
  multiLanguage:    true,
} as const

export const SITE_URL = process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"
export const API_URL  = process.env.NEXT_PUBLIC_API_URL  ?? ""
