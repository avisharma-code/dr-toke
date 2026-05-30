# Dr Toke — Claude Code Master Brief

> Read this entire file before writing a single line of code.
> Every decision made here has a reason. Do not deviate without flagging it.

---

## 0. What This Project Is

**Dr Toke** is India's first consumer-facing cannabis editorial and community platform.
It is NOT a dispensary, NOT a brand, NOT a marketplace.
It is the PC Mag / Wirecutter of the Indian legal cannabinoid space.

**Core value proposition:**
- Educate consumers on harm reduction, ROA science, and legal navigation
- Aggregate and verify Ayush-registered and FSSAI-compliant brands
- Build the data infrastructure for a future proprietary hemp oil product
- Foster a pseudonymous community for harm reduction discussion

**Revenue model:**
- Affiliate links to verified brands (clearnet only)
- Display advertising (clearnet only)
- Sponsored brand listings (clearly labelled)
- Future: proprietary product informed by survey data

---

## 1. Non-Negotiable Constraints

These are hard rules. Claude Code must not violate any of them.

### Legal
- [ ] The clearnet site must NEVER facilitate a direct product transaction
- [ ] No user PII (email, phone, name, Aadhaar) ever stored anywhere
- [ ] All affiliate links must open in new tab with `rel="noopener noreferrer"`
- [ ] Legal disclaimer must appear on every page, above the fold on mobile
- [ ] No content that could be construed as encouraging illegal activity under NDPS Act 1985
- [ ] Bhang/cannabis content framed as cultural, Ayurvedic, and harm-reduction only
- [ ] Affiliate relationships must be disclosed per ASCI guidelines

### Security
- [ ] No single point of failure — static frontend must work independently of any backend
- [ ] No user data in clearnet tier — zero auth, zero accounts, zero cookies beyond analytics opt-in
- [ ] API backend exposed ONLY via Tor hidden service, never via clearnet IP
- [ ] All secrets in environment variables, never hardcoded, never committed
- [ ] Content Security Policy headers on all responses
- [ ] No third-party scripts except explicitly approved ones (Google Fonts, Vercel Analytics)
- [ ] HTTPS enforced, HSTS preloaded on clearnet domain
- [ ] Rate limiting on all API endpoints
- [ ] Input sanitization on all user-generated content

### Privacy
- [ ] No tracking pixels
- [ ] No Facebook/Meta anything
- [ ] Google Analytics only if user opts in — implement consent gate
- [ ] Onion tier: zero analytics, zero logging of IP or user agent
- [ ] Survey responses stored as aggregated data only, no session linking

### Architecture
- [ ] Frontend must render fully with JavaScript disabled (SSG)
- [ ] Frontend must be deployable independently of backend
- [ ] Brand data must live in versioned data files, not hardcoded in components
- [ ] All data files must be TypeScript with strict types
- [ ] One codebase, two build targets: `clearnet` and `onion`

---

## 2. Repository Structure

Initialize exactly this structure. No deviations.

```
dr-toke/
├── CLAUDE.md                    ← This file
├── README.md                    ← Public-facing repo description
├── .gitignore
├── .env.example                 ← Template, never commit actual .env
├── package.json                 ← Monorepo root (pnpm workspaces)
├── pnpm-workspace.yaml
├── turbo.json                   ← Turborepo config
│
├── apps/
│   ├── web/                     ← Next.js 15 App Router (both build targets)
│   │   ├── app/
│   │   │   ├── layout.tsx
│   │   │   ├── page.tsx         ← Homepage
│   │   │   ├── brands/
│   │   │   │   └── page.tsx
│   │   │   ├── products/
│   │   │   │   └── page.tsx
│   │   │   ├── states/
│   │   │   │   └── page.tsx
│   │   │   ├── education/
│   │   │   │   └── page.tsx
│   │   │   ├── survey/
│   │   │   │   └── page.tsx
│   │   │   └── about/
│   │   │       └── page.tsx
│   │   ├── components/
│   │   │   ├── layout/
│   │   │   │   ├── Nav.tsx
│   │   │   │   ├── Footer.tsx
│   │   │   │   └── Disclaimer.tsx
│   │   │   ├── brands/
│   │   │   │   ├── BrandCard.tsx
│   │   │   │   ├── BrandGrid.tsx
│   │   │   │   └── BrandFilter.tsx
│   │   │   ├── states/
│   │   │   │   ├── StateCard.tsx
│   │   │   │   └── StateFilter.tsx
│   │   │   ├── education/
│   │   │   │   └── EduCard.tsx
│   │   │   ├── survey/
│   │   │   │   └── SurveyFlow.tsx
│   │   │   └── ui/
│   │   │       ├── Logo.tsx
│   │   │       ├── Tag.tsx
│   │   │       ├── FilterPill.tsx
│   │   │       └── SectionHeader.tsx
│   │   ├── lib/
│   │   │   ├── config.ts        ← TIER flag and feature flags
│   │   │   └── analytics.ts     ← Consent-gated analytics
│   │   ├── public/
│   │   ├── next.config.ts
│   │   ├── tailwind.config.ts
│   │   └── tsconfig.json
│   │
│   └── api/                     ← Go or Rust backend (onion-only)
│       ├── cmd/
│       │   └── server/
│       │       └── main.go      ← Entry point
│       ├── internal/
│       │   ├── auth/            ← Pseudonymous auth
│       │   ├── reviews/         ← Verified review system
│       │   ├── forum/           ← Community threads
│       │   ├── survey/          ← Survey data aggregation
│       │   └── middleware/      ← Rate limiting, CSP, logging
│       ├── migrations/          ← SQL migrations
│       └── go.mod
│
├── packages/
│   ├── data/                    ← THE CROWN JEWEL. All site data lives here.
│   │   ├── brands.ts
│   │   ├── states.ts
│   │   ├── roa.ts
│   │   ├── education.ts
│   │   ├── aggregators.ts
│   │   └── types.ts             ← Shared TypeScript interfaces
│   │
│   └── ui/                      ← Shared design tokens
│       ├── tokens.ts            ← Colors, fonts, spacing
│       └── index.ts
│
├── infra/
│   ├── nginx/
│   │   ├── clearnet.conf
│   │   └── onion.conf
│   ├── tor/
│   │   └── torrc.template
│   ├── i2pd/
│   │   └── i2pd.conf.template
│   └── docker/
│       ├── Dockerfile.web
│       ├── Dockerfile.api
│       └── docker-compose.yml
│
└── scripts/
    ├── build-clearnet.sh
    ├── build-onion.sh
    ├── publish-ipfs.sh
    └── sync-data.sh
```

---

## 3. Technology Stack

### Frontend
- **Framework:** Next.js 15 (App Router, SSG output)
- **Language:** TypeScript (strict mode, no `any`)
- **Styling:** Tailwind CSS v4 + CSS variables for design tokens
- **Animations:** CSS keyframes for entrance animations. No GSAP dependency for now.
- **Fonts:** Cormorant Garamond (display) + DM Sans (body) via Google Fonts
- **Package manager:** pnpm
- **Build system:** Turborepo

### Backend (Phase 2 — Onion tier only)
- **Language:** Go 1.22+
- **Framework:** Chi router (lightweight, idiomatic)
- **Database:** PostgreSQL 16
- **Auth:** Argon2id password hashing. JWT with short expiry + refresh tokens.
- **ORM:** sqlc (compile-time safe SQL, no ORM magic)

### Infrastructure
- **Clearnet hosting:** Vercel (free tier, automatic HTTPS, global CDN)
- **Onion VPS:** Njalla or 1984.is (pay Monero if possible)
- **Onion:** Tor v3 hidden service
- **I2P:** i2pd (C++ implementation)
- **Redundancy:** IPFS pin after every clearnet deploy
- **DNS:** Cloudflare (clearnet), none needed for onion/I2P

---

## 4. Data Models

### Brand
```typescript
// packages/data/types.ts
export interface Brand {
  id: string                    // slug, e.g. "boheco"
  name: string                  // Display name
  fullName: string              // Legal entity name
  founded: string               // Year as string
  city: string
  state: string
  url: string                   // Official website — verified working
  description: string           // 2-3 sentences, consumer perspective
  categories: BrandCategory[]
  compliance: {
    ayush: boolean
    fssai: boolean
    ayushRegNumber?: string     // Verify at ayush.gov.in
    fssaiLicense?: string       // Verify at foscos.fssai.gov.in
  }
  products: ProductType[]       // What they actually sell
  highlight?: string            // One notable fact
  affiliateUrl?: string         // Affiliate link if program exists
  coaAvailable: boolean         // Do they provide COA on request
  lastVerified: string          // ISO date — when data was last checked
}

export type BrandCategory =
  | "oils" | "edibles" | "topicals" | "nutrition"
  | "vijaya" | "skincare" | "seeds" | "beverages" | "pet"

export type ProductType =
  | "cbd-oil" | "hemp-seed-oil" | "capsules" | "gummies"
  | "tincture" | "topical-balm" | "topical-cream" | "hemp-seeds"
  | "hemp-protein" | "hemp-hearts" | "vijaya-extract" | "pet-cbd"
```

### State Legal Status
```typescript
export interface StateInfo {
  name: string
  slug: string
  status: "legal" | "tolerated" | "grey" | "limited" | "illegal"
  bhangShops: string            // "100+" or "0" or "Festival only"
  detail: string                // What's actually legal and how
  exciseUrl?: string            // Link to state excise department
  notes?: string                // Additional caveats
  featured?: boolean            // Pin Delhi NCR to top
  lastVerified: string
}
```

### Survey Response (clearnet — aggregated only)
```typescript
export interface SurveyAggregate {
  extractType: Record<string, number>   // counts per option
  useCase: Record<string, number>
  priceRange: Record<string, number>
  carrierOil: Record<string, number>
  totalResponses: number
  lastUpdated: string
}
// Individual responses are NEVER stored. Only running totals.
```

### Review (onion tier — Phase 2)
```typescript
export interface Review {
  id: string
  brandId: string
  productName: string
  rating: 1 | 2 | 3 | 4 | 5
  body: string                  // 50-1000 chars
  purchaseTokenHash: string     // sha256(purchaseToken) — not the token itself
  verified: boolean             // true if token validated
  authorHandle: string          // pseudonymous username
  createdAt: string
  upvotes: number
  // NO: IP address, user agent, email, real name, location
}
```

---

## 5. Feature Specifications

### 5.1 Navigation
- **Must accomplish:** Smooth scroll to sections on homepage, proper routing for sub-pages
- **Must ensure:** Works without JavaScript (use anchor tags, not only JS scroll)
- **Must ensure:** Mobile hamburger with animated open/close
- **Must ensure:** Active section highlighted as user scrolls (IntersectionObserver)
- **Must ensure:** Sticky nav with backdrop blur, does not obscure content on mobile

### 5.2 Brand Directory
- **Must accomplish:** Display all verified brands with filter by category
- **Must ensure:** Filter state persists in URL query param (`?filter=oils`) for sharability
- **Must ensure:** Cards link to official brand URLs only — verified working links
- **Must ensure:** Affiliate links (when present) are clearly distinct from official links
- **Must ensure:** `lastVerified` date shown — users know data freshness
- **Must ensure:** Ayush/FSSAI badges only shown when registration is confirmed
- **Must ensure:** "How to verify" tooltip on each compliance badge linking to official portal
- **Must NOT:** Show brands without at least one verified compliance credential

### 5.3 State Legal Guide
- **Must accomplish:** Show legal status of bhang/hemp in 10+ Indian states
- **Must ensure:** Status badges use consistent color system (green=legal, amber=grey, red=illegal)
- **Must ensure:** "Last verified" date on each state card — laws change
- **Must ensure:** Filter by status works and persists in URL
- **Must ensure:** Delhi NCR card pinned to top with "Your Region" badge
- **Must ensure:** Each card links to state excise department URL where available
- **Must NOT:** Claim something is legal without a verifiable source

### 5.4 ROA Guide (Routes of Administration)
- **Must accomplish:** Explain 5 consumption methods with onset/duration/bioavailability
- **Must ensure:** Golden Rule callout box (edibles delay) is visually prominent
- **Must ensure:** Harm reduction framing throughout — never encouraging overconsumption
- **Must ensure:** Each method has Pros/Cons/Best-for columns
- **Must ensure:** Bhang thandai section specifically calls out festival dosing risk

### 5.5 Education Hub
- **Must accomplish:** 6 educational cards covering harm reduction, law, dosing, COA, history, brand safety
- **Must ensure:** Each card is a teaser — full article pages come in Phase 2
- **Must ensure:** NDPS Act section links to the actual official legislation text
- **Must ensure:** COA verification links point to real NABL database
- **Must ensure:** Ayush verification links to ayush.gov.in
- **Must ensure:** FSSAI verification links to foscos.fssai.gov.in

### 5.6 Survey
- **Must accomplish:** 4-step survey collecting extract type, use case, price, carrier oil preference
- **Must ensure:** NO email capture. NO session tracking. NO linking responses to identity.
- **Must ensure:** Responses stored as running aggregate counts only
- **Must ensure:** Survey can be re-taken
- **Must ensure:** Animated step transitions (slide in from right)
- **Must ensure:** Progress bar (not dots) showing completion
- **Must ensure:** Thank you screen shows user their own selections back to them

### 5.7 Legal Disclaimer
- **Must accomplish:** Appear on every page, visible without scrolling on mobile
- **Must ensure:** Text: "Educational resource only. Dr Toke does not sell products. Content is for harm reduction and legal awareness. Know your state laws. Not a licensed medical or legal service."
- **Must ensure:** Cannot be dismissed/closed (it's not a cookie banner, it's always visible)
- **Must NOT:** Use language that implies medical advice

### 5.8 Multilingual Support (Phase 1 foundation, Phase 2 content)
- **Must accomplish:** i18n infrastructure set up from day one
- **Must ensure:** next-intl installed and configured
- **Must ensure:** English and Hindi locale files created, even if Hindi is incomplete
- **Must ensure:** Language switcher in nav (EN / हिंदी)
- **Must NOT:** Launch Hindi content that is machine-translated without human review

---

## 6. Design Tokens

Do not deviate from these. When designers provide Figma frames, these tokens update.

```typescript
// packages/ui/tokens.ts
export const colors = {
  bg:     "#080f08",
  bg2:    "#0c1a0d",
  bg3:    "#132015",
  bg4:    "#1a2e1c",
  gold:   "#c8a84b",
  gold2:  "#e0c878",
  gold3:  "#a07828",
  green:  "#3a7a2f",
  green2: "#5aaa4a",
  green3: "#2a5a20",
  cream:  "#ede4d0",
  cream2: "#b0a080",
  red2:   "#e07a5a",
} as const

export const fonts = {
  display: "'Cormorant Garamond', serif",
  body:    "'DM Sans', sans-serif",
} as const

export const easing = {
  spring: "cubic-bezier(0.22, 1, 0.36, 1)",
  smooth: "cubic-bezier(0.4, 0, 0.2, 1)",
} as const
```

**Typography scale:**
- Hero h1: `clamp(2.6rem, 7vw, 5rem)`, Cormorant Garamond 700
- Section h2: `clamp(1.9rem, 3.8vw, 2.9rem)`, Cormorant Garamond 700
- Card title: `1.25rem`, Cormorant Garamond 700
- Body: `0.95rem`, DM Sans 400
- Label/eyebrow: `0.68rem`, DM Sans 600, uppercase, `0.22em` letter-spacing
- Tag: `0.6rem`, DM Sans 500, uppercase, `0.08em` letter-spacing

---

## 7. Animation Specification

All animations must use CSS, not JavaScript animation libraries.

```css
/* Entrance — scroll triggered via IntersectionObserver */
.reveal {
  opacity: 0;
  transform: translateY(28px);
  transition: opacity 0.65s cubic-bezier(0.22,1,0.36,1),
              transform 0.65s cubic-bezier(0.22,1,0.36,1);
}
.reveal.visible { opacity: 1; transform: translateY(0); }

/* Stagger delays: .reveal-delay-1 through .reveal-delay-5 */
/* Each adds 0.08s */

/* Logo floats on loop */
@keyframes logoFloat {
  0%, 100% { transform: translateY(0); }
  50%       { transform: translateY(-7px); }
}

/* Survey step slides in */
@keyframes stepIn {
  from { opacity: 0; transform: translateX(20px); }
  to   { opacity: 1; transform: translateX(0); }
}

/* Hero section uses immediate animation (no observer) */
/* Classes: .hero-1 through .hero-5, delays 0.1s to 0.58s */
```

**Card hover:**
- `transform: translateY(-4px)` 
- `box-shadow: 0 12px 32px rgba(0,0,0,0.45)`
- Transition: `0.25s cubic-bezier(0.22,1,0.36,1)`
- `will-change: transform` on all interactive cards

**Button hover:**
- `transform: translateY(-2px)`
- No `transition: all` — only transition `transform`, `background`, `box-shadow`

---

## 8. Build Targets

### `SITE_TIER=clearnet`
Enabled features:
- Full educational content
- Brand directory with affiliate links
- State legal guide
- ROA guide
- Survey (aggregated, no backend)
- Consent-gated Vercel Analytics

Disabled features:
- User accounts
- Reviews
- Forum
- Price tracker
- Raw data dumps

```bash
# scripts/build-clearnet.sh
SITE_TIER=clearnet next build
# Output: /apps/web/.next (static export)
# Deploy: vercel --prod
```

### `SITE_TIER=onion`
Everything in clearnet PLUS:
- User registration (pseudonymous)
- Verified purchase reviews
- Community forum
- Live price tracking
- No affiliate links (different revenue model)
- No analytics of any kind

```bash
# scripts/build-onion.sh
SITE_TIER=onion next build
# Output: /apps/web/out (static export)
# Serve: nginx on localhost:3000, behind Tor HS
```

---

## 9. Security Checklist

Claude Code must implement all of these. Each one is a checkbox.

### Headers (next.config.ts)
```typescript
const securityHeaders = [
  { key: 'X-DNS-Prefetch-Control',        value: 'on' },
  { key: 'Strict-Transport-Security',     value: 'max-age=63072000; includeSubDomains; preload' },
  { key: 'X-Frame-Options',              value: 'SAMEORIGIN' },
  { key: 'X-Content-Type-Options',       value: 'nosniff' },
  { key: 'Referrer-Policy',              value: 'strict-origin-when-cross-origin' },
  { key: 'Permissions-Policy',           value: 'camera=(), microphone=(), geolocation=()' },
  {
    key: 'Content-Security-Policy',
    value: [
      "default-src 'self'",
      "script-src 'self' 'unsafe-inline'",   // unsafe-inline needed for Next.js inline scripts
      "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
      "font-src 'self' https://fonts.gstatic.com",
      "img-src 'self' data:",
      "connect-src 'self'",
      "frame-ancestors 'none'",
    ].join('; ')
  },
]
```

### Data handling
- [ ] Survey: `localStorage` for step progress only, cleared on completion
- [ ] No `document.cookie` writes anywhere in clearnet tier
- [ ] No `navigator.sendBeacon` calls without consent
- [ ] All external links: `target="_blank" rel="noopener noreferrer"`
- [ ] No inline event handlers — all events attached via React
- [ ] Form inputs sanitized before any display (XSS prevention)

### Environment variables
```bash
# .env.example — commit this
SITE_TIER=clearnet
NEXT_PUBLIC_SITE_URL=https://drtoke.in
# NEXT_PUBLIC_ANALYTICS_ID=  ← only set in clearnet production

# Never commit:
# DATABASE_URL
# JWT_SECRET
# AFFILIATE_TOKENS
```

---

## 10. Phased Delivery

### Phase 0 — Scaffold (do this first, today)
- [ ] Init monorepo with pnpm workspaces + Turborepo
- [ ] Create folder structure exactly as specified in Section 2
- [ ] Install Next.js 15, TypeScript, Tailwind
- [ ] Create `packages/data/` with all TypeScript data files
- [ ] Create `packages/ui/tokens.ts`
- [ ] Set up `next.config.ts` with security headers and build flag
- [ ] Configure `next-intl` for i18n (EN + HI locales, English content only)
- [ ] Deploy empty shell to Vercel — confirm build passes

### Phase 1 — Clearnet MVP (this week)
- [ ] Homepage with hero, stats, legal framework strip
- [ ] Brand directory page with filter + all 12 verified brands
- [ ] State legal guide page with all 10 states
- [ ] ROA guide page
- [ ] Education hub page (6 cards, no full articles yet)
- [ ] Survey flow (4 steps, aggregated storage)
- [ ] About page
- [ ] Nav with mobile hamburger
- [ ] Footer with all link sections
- [ ] All animations from Section 7
- [ ] All security headers from Section 9
- [ ] Disclaimer on every page
- [ ] Deploy to Vercel on custom domain

### Phase 2 — Community (after designs from Sid/Toad)
- [ ] Full article pages for each education card
- [ ] Hindi language content
- [ ] Go API backend (local dev first)
- [ ] Pseudonymous auth system
- [ ] Verified purchase review system
- [ ] Community forum threads
- [ ] Tor hidden service deploy
- [ ] I2P eepsite deploy

### Phase 3 — Data Intelligence
- [ ] Brand price tracker (scrape aggregators daily, store ₹/mg)
- [ ] Manufacturer tracking (who makes what for whom)
- [ ] New product launch feed (30 products/month per Junaid's intel)
- [ ] IPFS pin automation post-deploy
- [ ] Raw data dumps for community download

---

## 11. Verified Brand Data

This is the ground truth. Do not hallucinate brands or add unverified data.
All URLs have been manually verified as of build time.

| Brand | URL | Ayush | FSSAI | Source |
|-------|-----|-------|-------|--------|
| BOHECO | boheco.com | ✅ MP | ✅ | boheco.com/about |
| Cannazo India | cannazoindia.com | ✅ | ❌ | cannazoindia.com |
| Cure By Design | curebydesign.in | ✅ | ✅ | curebydesign.in |
| Indie Extracts | indieextracts.com | ✅ | ❌ | itshemp.in/brand/indie-extracts |
| Ananta Hemp Works | itshemp.in/brand/ananta-hemp-works/ | ❌ | ✅ | itshemp.in |
| Awshad | itshemp.in/brand/awshad/ | ✅ | ❌ | itshemp.in |
| Health Horizons | itshemp.in/brand/health-horizons/ | ❌ | ✅ | itshemp.in |
| The Trost | thetrost.com | ✅ | ❌ | thetrost.com |
| Hemp Tribe | itshemp.in/brand/hemp-tribe/ | ❌ | ✅ | itshemp.in |
| Noigra | itshemp.in/brand/noigra/ | ✅ | ❌ | itshemp.in |
| Wholeleaf | itshemp.in/brand/wholeleaf/ | ✅ | ❌ | itshemp.in |
| Hempbuti | itshemp.in/brand/hempbuti/ | ❌ | ✅ | itshemp.in |

**Aggregators (verified):**
- ItsHemp: itshemp.in
- CBD Store India: cbdstore.in
- CannaMeds India: cannameds.in

---

## 12. Commands Reference

```bash
# Install
pnpm install

# Dev
pnpm dev                        # runs all apps in parallel

# Build
pnpm build:clearnet             # SITE_TIER=clearnet next build
pnpm build:onion                # SITE_TIER=onion next build

# Type check
pnpm typecheck

# Lint
pnpm lint

# Deploy clearnet
vercel --prod                   # from apps/web/

# Start API (Phase 2)
cd apps/api && go run ./cmd/server
```

---

## 13. What Claude Code Should NOT Do

- Do not install GSAP — CSS animations only for Phase 1
- Do not add Prisma — use sqlc for Phase 2 database layer
- Do not add Redux or Zustand — React state is sufficient for Phase 1
- Do not add Axios — native fetch only
- Do not add moment.js or date-fns — native Intl API only
- Do not add component libraries (shadcn, MUI, Chakra) — custom components only
- Do not hardcode any brand data in component files — all data from packages/data/
- Do not create API routes in Next.js — clearnet tier is fully static
- Do not add any social sharing buttons
- Do not add comment sections in clearnet tier
- Do not store anything in cookies in clearnet tier
- Do not add a search bar yet — Phase 2 feature
- Do not add user accounts in clearnet tier
- Do not deviate from the color tokens in Section 6
- Do not use `any` type in TypeScript
- Do not commit .env files

---

## 14. Definition of Done

Phase 1 is done when:
- [ ] `pnpm build:clearnet` runs with zero errors and zero TypeScript errors
- [ ] Lighthouse score: Performance ≥ 90, Accessibility ≥ 95, Best Practices 100, SEO ≥ 90
- [ ] All 12 brand links verified working (automated link check)
- [ ] Site renders with JavaScript disabled
- [ ] All security headers present (verify with securityheaders.com)
- [ ] Mobile layout correct at 360px, 390px, 414px viewport widths
- [ ] All animations run at 60fps (no layout thrash)
- [ ] Survey completes all 4 steps without errors
- [ ] State filter and brand filter both persist in URL query params
- [ ] Deployed to Vercel and accessible on custom domain

---

*Last updated: project init*
*Maintainers: Avi (avi), Junaid (lol man), purple, toad*
*Repo: private*
