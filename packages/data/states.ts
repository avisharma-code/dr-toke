// packages/data/states.ts
import type { StateInfo } from "./types"

export const STATES: StateInfo[] = [
  {
    name: "Delhi NCR",
    slug: "delhi-ncr",
    status: "legal",
    bhangShops: "Limited",
    detail:
      "Bhang licensed under Delhi Excise. Government-authorized shops in older neighborhoods near major temples. Year-round availability. Hemp wellness products sold separately via Ayush brand stockists.",
    exciseUrl: "https://excise.delhi.gov.in",
    featured: true,
    lastVerified: "2025-05-01",
  },
  {
    name: "Uttar Pradesh",
    slug: "uttar-pradesh",
    status: "legal",
    bhangShops: "100+",
    detail:
      "Government bhang shops across Varanasi, Lucknow, Allahabad, and all major pilgrimage towns. Highest density of legal bhang retail in India. Excise-licensed vendors source from government godowns only.",
    exciseUrl: "https://excise.up.gov.in",
    lastVerified: "2025-05-01",
  },
  {
    name: "Rajasthan",
    slug: "rajasthan",
    status: "legal",
    bhangShops: "80+",
    detail:
      "Widely available in Jaipur, Jaisalmer, Pushkar, and Jodhpur. Government-licensed bhang lassi shops integrated with tourism culture. Holi season sees peak availability and consumption.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Madhya Pradesh",
    slug: "madhya-pradesh",
    status: "legal",
    bhangShops: "50+",
    detail:
      "Legal under government regulation. Licensed bhang shops in multiple cities. Also the state that approved BOHECO's Ayush registration — most advanced state for hemp Ayush licensing.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Uttarakhand",
    slug: "uttarakhand",
    status: "legal",
    bhangShops: "Pilot",
    detail:
      "First state to license industrial hemp cultivation commercially (2017). Below 0.3% THC threshold. Most progressive state for hemp innovation — multiple brands grow and manufacture here. Growing wellness retail.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Odisha",
    slug: "odisha",
    status: "legal",
    bhangShops: "30+",
    detail:
      "Long tradition of legal cannabis consumption including bhang. Government-regulated shops across multiple cities. State excise licenses both production and sale.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Himachal Pradesh",
    slug: "himachal-pradesh",
    status: "tolerated",
    bhangShops: "Traditional",
    detail:
      "Traditional consumption tolerated in mountain communities with deep cultural heritage. Hemp cultivation being explored for industrial and medicinal use. Not formally regulated like UP or Rajasthan.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Maharashtra",
    slug: "maharashtra",
    status: "grey",
    bhangShops: "0",
    detail:
      "Hemp CBD products in regulatory grey zone. No licensed bhang retail. Industrial hemp import allowed. CBD wellness brands operate via Ayush framework. NDPS enforcement varies significantly by district.",
    notes: "Several major brands (BOHECO, Cannazo, Cure By Design, Indie Extracts) are headquartered here despite the grey zone.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Karnataka",
    slug: "karnataka",
    status: "grey",
    bhangShops: "0",
    detail:
      "Growing wellness retail presence in Bengaluru via Ayush-registered brands. No bhang licensing. Enforcement inconsistent. Multiple hemp brands headquartered in Bengaluru.",
    lastVerified: "2025-05-01",
  },
  {
    name: "Punjab",
    slug: "punjab",
    status: "limited",
    bhangShops: "Festival only",
    detail:
      "Bhang thandai sold in some licensed stores during Holi and Maha Shivaratri only. Not available year-round. Stricter NDPS enforcement outside festival periods.",
    lastVerified: "2025-05-01",
  },
]
