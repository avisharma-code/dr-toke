// apps/web/lib/config.ts
// Feature flags driven by SITE_TIER env var.
// Add new features here, gate them in components.

export const TIER = (process.env.SITE_TIER ?? "clearnet") as "clearnet" | "onion"

export const FEATURES = {
  // Clearnet only
  affiliateLinks:   TIER === "clearnet",
  analytics:        TIER === "clearnet",

  // Onion only
  auth:             TIER === "onion",
  reviews:          TIER === "onion",
  forum:            TIER === "onion",
  priceTracker:     TIER === "onion",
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
