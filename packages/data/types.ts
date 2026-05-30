// packages/data/types.ts
// Ground truth type definitions. All data files must satisfy these.

export type BrandCategory =
  | "oils"
  | "edibles"
  | "topicals"
  | "nutrition"
  | "vijaya"
  | "skincare"
  | "seeds"
  | "beverages"
  | "pet"

export type ProductType =
  | "cbd-oil"
  | "hemp-seed-oil"
  | "capsules"
  | "gummies"
  | "tincture"
  | "topical-balm"
  | "topical-cream"
  | "hemp-seeds"
  | "hemp-protein"
  | "hemp-hearts"
  | "vijaya-extract"
  | "pet-cbd"
  | "beverages"

export type LegalStatus =
  | "legal"
  | "tolerated"
  | "grey"
  | "limited"
  | "illegal"

export interface Brand {
  id: string
  name: string
  fullName: string
  founded: string
  city: string
  state: string
  url: string
  description: string
  categories: BrandCategory[]
  compliance: {
    ayush: boolean
    fssai: boolean
    ayushRegNumber?: string
    fssaiLicense?: string
  }
  products: ProductType[]
  highlight?: string
  affiliateUrl?: string
  coaAvailable: boolean
  lastVerified: string
}

export interface StateInfo {
  name: string
  slug: string
  status: LegalStatus
  bhangShops: string
  detail: string
  exciseUrl?: string
  notes?: string
  featured?: boolean
  lastVerified: string
}

export interface ROAMethod {
  id: string
  method: string
  onset: string
  duration: string
  bioavailability: string
  pros: string[]
  cons: string[]
  bestFor: string[]
  warningNote?: string
}

export interface EduCard {
  id: string
  icon: string
  title: string
  body: string
  ctaLabel: string
  externalUrl?: string
}

export interface Aggregator {
  name: string
  url: string
  description: string
  brandCount?: string
  productCount?: string
}
