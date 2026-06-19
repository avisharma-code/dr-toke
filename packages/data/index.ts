// packages/data/index.ts
//
// NOTE: STATES, ROA_METHODS and AGGREGATORS used to live here as frozen TS
// tables. They now come from the Go API (/api/states, /api/roa,
// /api/aggregators), which keeps them honest via link-health checks, staleness
// flags and live-derived counts. See apps/web/lib/reference.ts and
// apps/api/internal/api/reference.go. Only the survey form definition (which is
// coupled to the backend survey table columns, not stale-able reference data)
// stays here.
export * from "./types"
export * from "./brands"

export const SURVEY_STEPS = [
  {
    key: "extractType" as const,
    question: "What type of extract interests you most?",
    options: [
      "Full Spectrum (all cannabinoids + terpenes, trace THC)",
      "Broad Spectrum (CBD + terpenes, zero THC)",
      "CBD Isolate (pure CBD, nothing else)",
      "High-THC Vijaya (prescription Ayush formulation)",
    ],
  },
  {
    key: "useCase" as const,
    question: "Primary use case?",
    options: [
      "Pain management (chronic/acute)",
      "Sleep & insomnia",
      "Anxiety & stress relief",
      "General wellness",
      "Skin conditions",
      "Fitness & recovery",
    ],
  },
  {
    key: "priceRange" as const,
    question: "Budget for a 30ml bottle?",
    options: [
      "Under ₹500",
      "₹500 – ₹1,500",
      "₹1,500 – ₹3,000",
      "₹3,000+ (premium)",
    ],
  },
  {
    key: "carrierOil" as const,
    question: "Preferred carrier oil?",
    options: [
      "Hemp seed oil",
      "MCT / Coconut oil",
      "Sesame oil (traditional Ayurvedic)",
      "Olive oil",
      "No preference",
    ],
  },
] as const

export type SurveyKey = typeof SURVEY_STEPS[number]["key"]
