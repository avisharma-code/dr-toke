// packages/data/index.ts
export * from "./types"
export * from "./brands"
export * from "./states"
export * from "./roa"

export const AGGREGATORS = [
  {
    name: "ItsHemp",
    url: "https://itshemp.in",
    description: "3500+ products, 80+ brands. India's largest hemp and cannabis marketplace.",
    brandCount: "80+",
    productCount: "3500+",
  },
  {
    name: "CBD Store India",
    url: "https://cbdstore.in",
    description: "Medical cannabis focus. Prescription-based product sales. Wide brand selection including Cannabryl, Magiccann, Cannazo.",
  },
  {
    name: "CannaMeds India",
    url: "https://cannameds.in",
    description: "Medical cannabis products with doctor consultation services integrated.",
  },
] as const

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
