# Dr Toke — Backend Handoff & Architecture Brief

> For the frontend designers/developers. Written by the backend owner.
> The backend is already built, running, and tested. This explains what it is,
> how it's shaped, and exactly how your frontend talks to it.

---

## 1. The one-paragraph version

Dr Toke is a cannabis **editorial + price-comparison** site for India (think
Wirecutter / compareproteinprices.com, not a shop). It never sells anything —
it aggregates products from ~14 real Indian hemp/CBD stores, cleans the messy
data into one consistent catalogue, works out the **true value (₹ per mg of
cannabinoid)** of each product, and ranks them. The **backend is a Go API + a
data pipeline** that does all of that and exposes it as clean JSON. The
**frontend is a separate static site** that only reads that JSON and draws it.
The two are fully decoupled: the frontend can be redesigned freely without ever
touching the backend.

---

## 2. Languages used (and why each one is here)

| Layer | Language | Why |
|---|---|---|
| **Backend API + data pipeline** | **Go 1.25** | Fast, compiles to a single binary, great at concurrent web-scraping and serving lots of requests. This is "the heart." |
| **Database queries / schema** | **SQL (PostgreSQL 16)** | The catalogue lives in Postgres. Schema is defined in 29 versioned migration files. |
| **Frontend** | **TypeScript** (strict) on **Next.js 15 / React** | What the designers build. TypeScript = JavaScript with type-checking so bugs get caught early. |
| **Frontend styling** | **Tailwind CSS v4** | Utility CSS classes. The design tokens (colours/fonts) are already defined. |
| **Dev tooling / scripts** | **Bash** + **YAML** | `demo-up.sh` launches everything; config files. |

**The short answer if someone asks "what's it written in":**
*Backend is Go, database is PostgreSQL, frontend is TypeScript/React on Next.js.*

---

## 3. The stack (every moving part, one line each)

**Backend (my work):**
- **Go** — the API server and the background pipeline.
- **Chi** — the web router (maps URLs like `/api/products` to code).
- **PostgreSQL 16** — the database; the single source of truth for the catalogue.
- **pgx** — the Go ↔ Postgres driver.
- **River** — a background-job queue (runs scraping/cleaning jobs without blocking the API).
- **Colly** — the web-scraping library that fetches products from the 14 stores.
- **MinIO** — object storage for product images (an S3-style file store).
- **Goose** — runs the database migrations (schema versioning).
- **Argon2id + JWT** — pseudonymous login (no email, no PII) for the community tier.

**Frontend (designers' work):**
- **Next.js 15** (App Router, **static export**) — builds to plain HTML/CSS/JS.
- **React + TypeScript** — components.
- **Tailwind CSS v4** — styling.
- **pnpm + Turborepo** — package manager + monorepo build tool.

**Infra:**
- **Docker Compose** — runs Postgres + MinIO locally with one command.
- Clearnet site → deploys to **Vercel**; backend API → runs on a server (and later a Tor hidden service).

---

## 4. Architecture — how it all fits together

```
   THE 14 STORES                    MY BACKEND (Go)                      THE FRONTEND
   (boheco, itshemp,          ┌───────────────────────────────┐        (designers build)
    cbdstore, …)              │                               │
        │                     │   PIPELINE (background jobs)   │        ┌──────────────┐
        │  scrape             │   scrape → normalise →         │        │  Next.js     │
        └────────────────────►│   comply → dedup → bestdeal →  │        │  static site │
                              │   images                       │        │  (HTML/CSS)  │
                              │           │                    │        └──────┬───────┘
                              │           ▼                    │               │
                              │   ┌─────────────────┐          │               │ reads JSON
                              │   │  PostgreSQL DB  │◄─────────┐│               │ over HTTPS
                              │   │  (the catalogue)│          ││               │
                              │   └─────────────────┘          ││               │
                              │           │                    ││               │
                              │           ▼                    ││               ▼
                              │   API (Chi router) ── JSON ────┼┼──────►  /api/products
                              │   /api/products /api/compare   ││         /api/compare
                              │   /api/brands  /api/states …   ││         /api/brands …
                              │                               │
                              │   MinIO ◄── product images ────┘
                              └───────────────────────────────┘
```

**Read it as a story:**
1. A **scraper** visits each of the 14 stores and grabs their raw product listings.
2. The **pipeline** cleans that mess: figures out the category (oil/edible/topical…),
   extracts how many mg of CBD and THC are in it, blocks anything illegal/medical,
   merges duplicate listings of the same product, and computes **₹/mg value**.
3. Cleaned products land in **PostgreSQL** (the catalogue).
4. The **API** serves that catalogue as JSON.
5. The **frontend** just fetches the JSON and renders it. It does no data work.

**The key design principle:** the frontend and backend are **separate programs**
that only talk over HTTP/JSON. The frontend can be 100% redesigned, rebuilt in any
framework, or thrown away and replaced — the backend doesn't care and doesn't change.

---

## 5. The pipeline (the "smart" part — what makes the data good)

The data from these stores is genuinely messy (wrong categories, missing dosages,
duplicate listings, variant-price mixups). The pipeline is a chain of 7 background
job stages, each one file:

| Stage | What it does, in plain words |
|---|---|
| **scrape** | Fetch raw products from a store. |
| **normalise** | Read the messy name/description → decide category, extract CBD/THC mg, carrier oil, size. |
| **compliance** | Hide anything that's an illegal/medical claim or not a real product (retreats, courses). |
| **dedup** | The same product listed 3 times → merge into one "cluster." |
| **bestdeal** | Compute ₹/mg for CBD and THC, pick the cheapest listing, rank by value. |
| **images** | Download the product photo into MinIO so we don't hotlink the store. |

This is where most of the engineering went. Examples of real problems it solves:
- "No need to smoke or vape" copy was wrongly making a capsule "vapeable" → fixed with negation-stripping.
- A 1:1 CBD/THC product showing as CBD-only → fixed a regex bug treating "50% THC" as "0% THC".
- Shopify listing each size as a separate row but sharing one URL → caused fake ₹0.28/mg prices → fixed with per-variant URLs.

There are permanent **test suites** (`categories_test.go`, `cannabinoids_test.go`)
that lock these fixes in so they can't silently break again.

---

## 6. THE API CONTRACT — what the frontend calls

This is the part the designers care about most. **Base URL** is set by one
environment variable: `NEXT_PUBLIC_API_URL` (e.g. `http://localhost:8080` in dev,
the real API domain in prod). Everything returns **JSON**.

### Public endpoints (no login needed — this is 95% of the site)

| Method | Path | Returns |
|---|---|---|
| GET | `/api/products` | The catalogue. Supports `?category=`, `?extract=`, `?brand=`, `?basis=cbd\|thc`, `?sort=value\|price\|new`, `?verified=`, `?page=`, `?limit=`. |
| GET | `/api/compare` | The dense value-comparison table (all comparable products in one payload, sorted client-side). |
| GET | `/api/products/new` | Recently added products (for a "new launches" feed). |
| GET | `/api/products/{id}` | Full detail for one product. |
| GET | `/api/products/{id}/comments` | Community comments on a product. |
| GET | `/api/brands` | All brands (with verified flag + categories). |
| GET | `/api/brands/{slug}` | One brand's detail. |
| GET | `/api/states` | Legal status per Indian state (DB-backed, self-checking). |
| GET | `/api/roa` | Routes-of-administration guide content. |
| GET | `/api/aggregators` | The aggregator directory. |
| GET | `/api/survey/results` | Aggregated survey counts (never individual responses). |
| POST | `/api/survey/response` | Submit a survey answer (rate-limited; stored as counts only). |
| POST | `/api/checkout/initiate` | Records an affiliate click + hands back the outbound link. |
| GET | `/api/forum/posts` + `/{slug}` + `/{slug}/comments` | Community/editorial content. |

### Auth endpoints (community tier — pseudonymous, no email/PII)

`POST /api/auth/register`, `/login`, `/refresh`, `/logout`; and with a token:
`GET /api/auth/me`, `POST /api/auth/claim-token`, comment-posting on products & forum.
Login uses a username + password only — **no email, no phone, nothing identifying.**

### Admin endpoints (my tools — behind an admin key, NOT for the public frontend)

Everything under `/admin/*` (trigger scrapes, review queue, approve brands,
click analytics, reference-health). The public website never calls these. There's
also a built-in **dashboard** at `/dashboard` (dev builds only) where I manage all this.

**For the designers, the rule of thumb:** you only ever call `/api/*` GET endpoints
for the public site. No API key needed for those. CORS is already configured to
allow the frontend's origin.

---

## 7. How the frontend connects (hand this to whoever wires it up)

- Set **one env var**: `NEXT_PUBLIC_API_URL` → the API base URL.
- Fetch JSON with the browser's normal `fetch()` — there's already a thin
  `lib/api.ts` + `lib/useFetch.ts` helper in the repo doing this.
- **Public GET endpoints need no auth.** Just call them.
- Images come back as full URLs (pointing at MinIO/our image store) — use them directly in `<img>`.
- The site builds as a **static export** — detail pages use query params
  (`/product?id=...`) instead of `/product/[id]` because static export can't
  pre-render unknown dynamic IDs. Keep that pattern.
- CORS, rate-limiting, and security headers are already handled server-side.

**What the designers are free to do:** completely redesign every page, change the
layout, components, styling, animations — anything visual. As long as they keep
calling the same `/api/*` endpoints, nothing breaks.

**What they should NOT have to do:** any data cleaning, price math, or categorisation.
That's all done. They receive finished, ranked, priced products.

---

## 8. Current state (what's done vs pending)

- ✅ Backend API: built, running, tested end-to-end. ~4,300 products, ~146 brands, ~960 comparable.
- ✅ Pipeline: all 7 stages working; classification + ₹/mg verified correct.
- ✅ Sorting/filtering/value-ranking: verified correct (server-side + client-side).
- ✅ Community/auth/forum: built.
- ✅ Reference content (states/ROA/aggregators): DB-backed and self-correcting.
- 🔜 Frontend visual design: **this is the designers' job** — the current frontend is a
  functional placeholder proving the API works; it's meant to be replaced/restyled.

---

## 9. How to run the whole thing locally (one command)

```bash
sudo systemctl start docker      # start Docker
./scripts/demo-up.sh             # brings up DB + API + builds & serves frontend
# → website:   http://localhost:3001
# → API:       http://localhost:8080/api/products
# → dashboard: http://localhost:8080/dashboard   (admin key: demo-admin-key)
```
