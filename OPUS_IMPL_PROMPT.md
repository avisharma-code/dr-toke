# Dr Toke — Full Implementation Brief for Opus

Read this entire document before writing a single line of code.
You are implementing a set of interconnected features across a full-stack codebase.
Architecture decisions are already made. Do not deviate without flagging why.

---

## 0. Project Context

**Dr Toke** is India's first consumer cannabis editorial and community platform. It is NOT a shop.
It is the PC Mag / Wirecutter of India's legal cannabinoid space.

- Educate consumers on harm reduction, ROA science, legal navigation
- Aggregate ALL verified Ayush/FSSAI-compliant products in India (comprehensive catalog, not just 12 brands)
- Build community via editorial posts + product comments + verified purchase reviews
- Drive affiliate revenue (clearly labelled, no direct transactions)

**Primary constraint:** No PII ever stored. No email. No phone. No name. No Aadhaar.
Community is pseudonymous by design.

---

## 1. Codebase Layout

```
dr-toke-init/
├── apps/
│   ├── web/                  ← Next.js 15 App Router, static export (SSG)
│   │   ├── app/              ← Pages (all exist)
│   │   ├── components/       ← UI components
│   │   ├── lib/config.ts     ← TIER flag + FEATURES map (HAS BUGS — see §4)
│   │   └── next.config.ts    ← Security headers, static export
│   └── api/                  ← Go 1.25 backend
│       ├── internal/
│       │   ├── api/          ← HTTP handlers (Chi router)
│       │   │   ├── router.go
│       │   │   ├── brands.go    ← complete
│       │   │   ├── products.go  ← complete
│       │   │   ├── checkout.go  ← has TODOs
│       │   │   ├── survey.go    ← has TODOs
│       │   │   └── respond.go   ← JSON/Error helpers
│       │   ├── catalog/      ← scrapers, normaliser, compliance filter, dedup
│       │   ├── db/
│       │   │   └── migrations/ ← 21 Goose migrations (001–021)
│       │   ├── jobs/         ← River queue jobs (scrape, normalise, dedup, images, bestdeal)
│       │   ├── storage/      ← MinIO client
│       │   └── config/       ← env-driven config
│       └── go.mod            ← Chi v5, pgx v5, River, Goose, Colly, MinIO
└── packages/
    └── data/                 ← TEMPORARY static bootstrap (brands.ts, states.ts, roa.ts)
                              ← These are Phase 0 scaffolding only, NOT the source of truth
```

---

## 2. Stack

**Frontend:** Next.js 15 (App Router, SSG `output: "export"`), TypeScript strict, Tailwind v4, pnpm
**Backend:** Go 1.25, Chi router, pgx v5 (raw SQL), River (background jobs), Goose (migrations)
**DB:** PostgreSQL 16
**Queue:** River (Postgres-backed, already in go.mod)
**Object store:** MinIO (for product images)
**Auth:** Argon2id password hashing + JWT (short expiry + refresh)

---

## 3. Design Tokens (DO NOT DEVIATE)

```css
--bg:    #080f08    --gold:   #c8a84b    --green:  #3a7a2f
--bg2:   #0c1a0d    --gold2:  #e0c878    --green2: #5aaa4a
--bg3:   #132015    --gold3:  #a07828    --green3: #2a5a20
--bg4:   #1a2e1c    --cream:  #ede4d0    --red2:   #e07a5a
                   --cream2: #b0a080
```

Fonts: Cormorant Garamond (display/headings) + DM Sans (body).
Animations: CSS only (no GSAP, no Framer Motion). Spring easing: `cubic-bezier(0.22,1,0.36,1)`.

---

## 4. Critical Bug in `apps/web/lib/config.ts`

The current `FEATURES` map is WRONG. Auth, reviews, and forum are CLEARNET features, not onion-only.
The onion tier is for ADDITIONAL privacy (no analytics, no affiliate links) — not the primary gate for community.

**Current (wrong):**
```typescript
auth:         TIER === "onion",
reviews:      TIER === "onion",
forum:        TIER === "onion",
priceTracker: TIER === "onion",
```

**Correct:**
```typescript
auth:             true,           // clearnet + onion — pseudonymous, no PII
reviews:          true,           // clearnet + onion
forum:            true,           // clearnet + onion
comments:         true,           // clearnet + onion
priceTracker:     true,           // clearnet + onion
affiliateLinks:   TIER === "clearnet",
analytics:        TIER === "clearnet",
rawDataDumps:     TIER === "onion",
```

Fix this first. It gates everything else.

---

## 5. What Needs to Be Built

### 5A. Backend: Complete Existing TODOs

#### `apps/api/internal/api/survey.go`
Both handlers have `// TODO` stubs. Implement them:

**SubmitSurvey (POST /api/survey/response):**
- Validate each index is in-range for its step (extractType: 0–3, useCase: 0–5, priceRange: 0–3, carrierOil: 0–4)
- Run a single transaction: 4x `UPDATE survey_counts SET count = count + 1 WHERE step_key=$1 AND option_index=$2`
- Return `{"status": "recorded"}`

**GetSurveyResults (GET /api/survey/results):**
- `SELECT step_key, option_index, option_text, count FROM survey_counts ORDER BY step_key, option_index`
- Group by step_key, return as `{results: {extractType: [{option, count}], ...}, total_responses: N}`
- total_responses = sum of all counts in extractType step (each submit = 1 response)

---

#### `apps/api/internal/api/checkout.go`
**InitiateCheckout (POST /api/checkout/initiate):**
- Validate listing_id is a valid UUID
- Look up listing: `SELECT pc.id AS cluster_id, COALESCE(pl.affiliate_url, pl.source_url) AS redirect FROM product_listings pl JOIN product_clusters pc ON pc.id = pl.cluster_id WHERE pl.id = $1`
- If not found → 404
- Generate 32 random bytes, hex-encode as `token`, SHA-256 hash as `token_hash`
- Insert: `INSERT INTO purchase_tokens (token_hash, cluster_id, listing_id) VALUES ($1, $2, $3)`
- Return `{"token": token, "redirect_url": redirect_url}`
- The frontend stores `token` in localStorage and then navigates to `redirect_url`

---

### 5B. Backend: Auth System

**New migration `022_auth.sql`:**
```sql
-- +goose Up
CREATE TABLE accounts (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    handle        text        UNIQUE NOT NULL,  -- pseudonymous username, 3–24 chars
    handle_lower  text        UNIQUE NOT NULL GENERATED ALWAYS AS (lower(handle)) STORED,
    password_hash text        NOT NULL,         -- argon2id
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_seen_at  timestamptz NOT NULL DEFAULT now(),
    banned        boolean     NOT NULL DEFAULT false,
    ban_reason    text
    -- NO email, NO phone, NO name, NO IP stored
);

CREATE TABLE refresh_tokens (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id   uuid        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    token_hash   text        UNIQUE NOT NULL,
    expires_at   timestamptz NOT NULL DEFAULT now() + interval '30 days',
    created_at   timestamptz NOT NULL DEFAULT now(),
    revoked      boolean     NOT NULL DEFAULT false
);

CREATE INDEX refresh_tokens_account_idx ON refresh_tokens(account_id);
CREATE INDEX refresh_tokens_expiry_idx  ON refresh_tokens(expires_at) WHERE revoked = false;

-- +goose Down
DROP TABLE refresh_tokens;
DROP TABLE accounts;
```

**New migration `023_link_tokens_to_accounts.sql`:**
```sql
-- +goose Up
ALTER TABLE purchase_tokens ADD COLUMN claimed_account_id uuid REFERENCES accounts(id);
-- +goose Down
ALTER TABLE purchase_tokens DROP COLUMN claimed_account_id;
```

**Auth handlers to add to a new file `apps/api/internal/api/auth.go`:**

```go
// POST /api/auth/register
// Body: {"handle": "string", "password": "string"}
// Validation: handle 3–24 chars, alphanumeric + underscores only, no PII
// Hash password with argon2id (golang.org/x/crypto/argon2)
// INSERT into accounts, return {account_id, handle} + set JWT + refresh token

// POST /api/auth/login
// Body: {"handle": "string", "password": "string"}
// Verify argon2id hash, issue JWT (15min expiry) + refresh token (30 days)
// JWT claims: {sub: account_id, handle: handle, exp: ...}

// POST /api/auth/refresh
// Body: {"refresh_token": "string"}
// Verify token_hash exists, not revoked, not expired
// Rotate: revoke old, issue new pair

// POST /api/auth/logout
// Body: {"refresh_token": "string"}
// Set revoked=true on refresh token

// POST /api/auth/claim-token
// Auth: JWT required
// Body: {"purchase_token": "string"}
// SHA-256 hash the token, look up in purchase_tokens
// If valid and unclaimed: UPDATE purchase_tokens SET claimed=true, claimed_account_id=$account_id
// This marks all the account's comments on that product as verified_purchase=true
```

**JWT middleware for protected routes:**
```go
// apps/api/internal/api/middleware/jwt.go
// Parse Bearer token from Authorization header
// Verify signature (HMAC-SHA256, secret from config)
// Attach account_id and handle to request context
// Return 401 if missing/invalid, 403 if account is banned
```

**Wire into router.go:**
```go
r.Post("/api/auth/register",     h.Register)
r.Post("/api/auth/login",        h.Login)
r.Post("/api/auth/refresh",      h.RefreshToken)
r.Post("/api/auth/logout",       h.Logout)
r.With(middleware.JWT(cfg)).Post("/api/auth/claim-token", h.ClaimToken)
```

---

### 5C. Backend: Forum + Comments

**New migration `024_forum.sql`:**
```sql
-- +goose Up

-- Forum posts: created by the editorial team (admin-only write)
-- Everyone can read and comment
CREATE TABLE forum_posts (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug         text        UNIQUE NOT NULL,
    title        text        NOT NULL,
    body         text        NOT NULL,   -- markdown
    author_note  text,                   -- e.g. "Dr Toke Editorial"
    published    boolean     NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    -- SEO
    meta_desc    text,
    tags         text[]      NOT NULL DEFAULT '{}'
);

-- Comments: on either a forum_post OR a product_cluster
-- Exactly one of (post_id, cluster_id) must be non-null
CREATE TABLE comments (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id          uuid        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    -- target: one of these is set
    post_id             uuid        REFERENCES forum_posts(id) ON DELETE CASCADE,
    cluster_id          uuid        REFERENCES product_clusters(id) ON DELETE CASCADE,
    -- content
    body                text        NOT NULL CHECK (char_length(body) BETWEEN 10 AND 1000),
    -- purchase verification
    verified_purchase   boolean     NOT NULL DEFAULT false,
    purchase_token_id   uuid        REFERENCES purchase_tokens(id),
    -- moderation
    deleted             boolean     NOT NULL DEFAULT false,
    deleted_by_admin    boolean     NOT NULL DEFAULT false,
    created_at          timestamptz NOT NULL DEFAULT now(),
    -- rating (only for product comments, optional)
    rating              smallint    CHECK (rating BETWEEN 1 AND 5),
    -- ensure exactly one target
    CONSTRAINT comment_has_one_target CHECK (
        (post_id IS NOT NULL AND cluster_id IS NULL) OR
        (post_id IS NULL AND cluster_id IS NOT NULL)
    )
);

CREATE INDEX comments_post_idx     ON comments(post_id)     WHERE post_id IS NOT NULL AND deleted = false;
CREATE INDEX comments_cluster_idx  ON comments(cluster_id)  WHERE cluster_id IS NOT NULL AND deleted = false;
CREATE INDEX comments_account_idx  ON comments(account_id);

-- +goose Down
DROP TABLE comments;
DROP TABLE forum_posts;
```

**New file `apps/api/internal/api/forum.go`:**

```go
// GET  /api/forum/posts                     — list published posts (paginated)
// GET  /api/forum/posts/{slug}              — single post + its comments
// POST /api/admin/forum/posts               — create post (admin-only)
// PUT  /api/admin/forum/posts/{slug}        — update post (admin-only)
// POST /api/admin/forum/posts/{slug}/publish — publish (admin-only)

// GET  /api/forum/posts/{slug}/comments    — comments on a post (paginated, newest-first)
// POST /api/forum/posts/{slug}/comments    — add comment (JWT required)

// GET  /api/products/{id}/comments         — comments on a product cluster
// POST /api/products/{id}/comments         — add product comment (JWT required, rating optional)
//   → after insert: check if account has a valid purchase_token for this cluster
//   → if yes: UPDATE comment SET verified_purchase=true

// DELETE /api/comments/{id}               — delete own comment (JWT required, own only)
// DELETE /api/admin/comments/{id}         — admin delete any comment
```

**Comment response shape:**
```json
{
  "id": "uuid",
  "handle": "pseudonymous_username",
  "body": "comment text",
  "verified_purchase": true,
  "rating": 4,
  "created_at": "ISO8601",
  "is_own": true
}
```
Never return account_id in public responses — only handle.

---

### 5D. Frontend: Switch from Static Data to API Fetching

The `packages/data/` files are Phase 0 bootstrap. The frontend should be a thin shell that
fetches from the Go API. Static data is fine as a fallback for SSG/no-JS, but live data is the goal.

**`apps/web/lib/api.ts` — new file:**
```typescript
// Centralised fetch wrapper that handles:
// - Base URL from NEXT_PUBLIC_API_URL env var (fallback to empty string for same-origin)
// - JSON parsing
// - Error normalisation (throw ApiError with status + message)
// - Auth header injection (reads JWT from localStorage)
// No Axios. Native fetch only.

export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message) }
}

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<T> {
  const base = process.env.NEXT_PUBLIC_API_URL ?? ""
  const res = await fetch(`${base}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...authHeader(),
      ...init?.headers,
    },
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new ApiError(res.status, err.error ?? "request failed")
  }
  return res.json() as Promise<T>
}

function authHeader(): Record<string, string> {
  if (typeof window === "undefined") return {}
  const token = localStorage.getItem("dt_jwt")
  return token ? { Authorization: `Bearer ${token}` } : {}
}
```

**Update `apps/web/components/brands/BrandsGrid.tsx`:**
- Replace `import { BRANDS } from "@dr-toke/data"` with `useSWR("/api/brands", apiFetch)`
- Show skeleton loaders while loading (4–6 ghost cards matching brand card dimensions)
- On error, fall back to static BRANDS import with a console.warn (graceful degradation)
- Filter logic stays the same (URL query param `?filter=`)

**Update `apps/web/components/states/StatesGrid.tsx`:**
- States data is not in the backend yet (no migration), so keep static STATES for now
- Add a `// TODO: migrate states to API` comment and move on

**Update `apps/web/app/products/page.tsx` (the live catalog):**
This page currently shows the static ROA guide. The ROA guide should move to `/education/roa`.
`/products` should become the LIVE CATALOG fetched from `GET /api/products`.

Structure:
- Left sidebar/top: filter pills (category, extract type, in-stock, verified brands)
- Grid: product cards fetched from API
- Each card: image, brand name, product name, category badge, ₹ best price, ₹/mg, compliance badges
- URL-persistent filters: `?category=oils&extract=broad-spectrum&brand=boheco&in_stock=true`
- Pagination (page/limit query params)
- Loading skeleton
- Empty state

Create a new page `apps/web/app/education/roa/page.tsx` with the ROA content (move from products/page.tsx).
Update the nav to point `/education/roa` instead of `/products` for the ROA guide.

---

### 5E. Frontend: Auth UI

**New `apps/web/components/auth/` directory:**

`AuthModal.tsx` — modal overlay (no full page needed for Phase 1):
- Two tabs: "Create Handle" / "Sign In"
- Register form: single field "Choose a handle" (no email, no phone)
  - Password field (with show/hide toggle)
  - Confirm password field
  - Validation: 3–24 chars, alphanumeric + underscores
  - Disclaimer: "No email required. Your handle is pseudonymous."
- Login form: handle + password
- On success: store JWT in `localStorage.dt_jwt` and refresh token in `localStorage.dt_refresh`
- Close modal on success, show handle in Nav

`useAuth.tsx` — React context/hook:
```typescript
interface AuthState {
  account: { id: string; handle: string } | null
  isLoading: boolean
  login: (handle: string, password: string) => Promise<void>
  register: (handle: string, password: string) => Promise<void>
  logout: () => void
  claimToken: (purchaseToken: string) => Promise<void>
}
```

**Update `Nav.tsx`:**
- Right side: if authenticated, show `@handle` + dropdown (View profile, Logout)
- If not authenticated, show "Join" button → opens AuthModal
- Language switcher stays

**New `apps/web/app/account/page.tsx`:**
- Shows `@handle`, joined date
- Lists user's comments (across products and posts)
- Lists claimed purchase tokens with linked products
- "Claim a purchase token" input field

---

### 5F. Frontend: Comments Component

**New `apps/web/components/comments/CommentThread.tsx`:**
```typescript
interface CommentThreadProps {
  targetType: "post" | "product"
  targetId: string   // post slug or product cluster id
}
```
- Fetches comments from appropriate endpoint
- Renders list: avatar-initial bubble (from handle), handle, time-ago, body, verified badge if verified_purchase
- "Add a comment" form at bottom — only shown if authenticated
  - If not authenticated: "Join to comment →" button → opens AuthModal
- For product threads: optional 1–5 star rating input
- Optimistic UI: show comment immediately, revert on error
- Pagination: "Load more" button (not infinite scroll)

**New `apps/web/components/comments/VerifiedBadge.tsx`:**
- Small green checkmark badge: "Verified Purchase"
- Tooltip: "This user purchased this product via Dr Toke"

**Wire into product pages:**
Add `<CommentThread targetType="product" targetId={product.id} />` at the bottom of the product detail page.
(Product detail page may not exist yet — create `apps/web/app/products/[id]/page.tsx` as a simple fetch + render.)

---

### 5G. Frontend: Forum

**New `apps/web/app/forum/page.tsx`:**
- Lists published forum posts (fetch from `GET /api/forum/posts`)
- Card layout: title, author note ("Dr Toke Editorial"), date, tag badges, comment count
- No filter for Phase 1 (posts volume is low)

**New `apps/web/app/forum/[slug]/page.tsx`:**
- Full post content (render markdown — use a simple `marked` or `remark` parser, no heavy MDX)
- `<CommentThread targetType="post" targetId={slug} />` at bottom

**Nav update:** Add "Forum" link between "Education" and "Survey".

---

### 5H. Purchase Token Flow (End-to-End)

The full flow:
1. User clicks a product listing's "Buy" button on `apps/web`
2. Frontend calls `POST /api/checkout/initiate` with `listing_id`
3. API returns `{token, redirect_url}`
4. Frontend stores token in `localStorage.dt_tokens` (array, append to existing)
5. Frontend navigates to `redirect_url` in new tab
6. User can now register/login on Dr Toke
7. On account page, user pastes token or tokens auto-claim on login
8. `POST /api/auth/claim-token` with token → marks verified_purchase on their comments

**Frontend: `apps/web/components/products/BuyButton.tsx`:**
```typescript
// Props: listingId, sourceUrl (fallback)
// On click:
//   1. POST /api/checkout/initiate → get token + redirect
//   2. Append token to localStorage.dt_tokens[]
//   3. window.open(redirectUrl, "_blank", "noopener,noreferrer")
//   4. Show toast: "Token saved. Create an account to get Verified Purchase badge."
// On API error: fall back to direct sourceUrl navigation (always works)
```

**Auto-claim on login (in `useAuth.tsx` login function):**
After successful login, check `localStorage.dt_tokens`. For each token, call `/api/auth/claim-token`.
This silently verifies all prior purchases.

---

## 6. What NOT to Build (Scope Limit)

- No email verification (no email collected)
- No password reset flow (no email — if you lose your handle+password, you lose the account, that's fine)
- No social login (Google, GitHub, etc.)
- No real-time (no websockets, no SSE) — polling is fine for comments
- No search (Phase 2)
- No notifications
- No upvotes on comments
- No nested comment replies
- No admin UI on the frontend (admin ops go through `/admin` API routes with admin key)
- No server-side rendering on product/comment pages — SSG + client-side fetch is correct

---

## 7. Implementation Order

Do these in sequence. Each step must compile and run before proceeding.

1. **Fix `lib/config.ts`** — correct the FEATURES map (§4 above)
2. **Complete survey.go TODOs** — wire up the DB queries
3. **Complete checkout.go TODOs** — wire up the DB queries
4. **Write `022_auth.sql` and `023_link_tokens_to_accounts.sql`** migrations
5. **Write `024_forum.sql`** migration
6. **Implement `auth.go`** — register, login, refresh, logout, claim-token
7. **Implement `middleware/jwt.go`** — JWT verification middleware
8. **Wire auth routes into `router.go`**
9. **Implement `forum.go`** — posts CRUD + comment endpoints
10. **Add comment endpoints to `products.go`**
11. **Write `apps/web/lib/api.ts`** — the fetch wrapper
12. **Write `apps/web/components/auth/useAuth.tsx`** — auth context
13. **Write `apps/web/components/auth/AuthModal.tsx`** — auth UI
14. **Update `Nav.tsx`** — add auth state + Join button
15. **Update `BrandsGrid.tsx`** — switch to API fetch with static fallback
16. **Rewrite `apps/web/app/products/page.tsx`** — live catalog with filters
17. **Create `apps/web/app/education/roa/page.tsx`** — move ROA content here
18. **Write `apps/web/components/comments/CommentThread.tsx`**
19. **Write `apps/web/app/products/[id]/page.tsx`** — product detail with comments
20. **Write `apps/web/components/products/BuyButton.tsx`** — purchase token flow
21. **Write `apps/web/app/forum/page.tsx` and `/forum/[slug]/page.tsx`**
22. **Write `apps/web/app/account/page.tsx`**
23. **Update Nav** — add Forum link, account dropdown

---

## 8. Code Quality Rules

- TypeScript: strict mode, no `any`, no `as unknown as X` unless absolutely necessary
- Go: all errors handled, no `_ = err` on anything that touches the DB or auth
- No inline SQL in auth handlers — use parameterised queries ($1, $2, etc.), never string concatenation
- No hardcoded secrets — all from `cfg.JWTSecret`, `cfg.AdminKey` etc.
- JWT secret must be at least 32 bytes — validate at startup, panic if shorter
- Argon2id params: time=2, memory=65536, threads=4, keyLen=32 (OWASP recommended minimums)
- Rate limiting: `/api/auth/register` and `/api/auth/login` → strict (5 req/min per IP)
- Comments: strip HTML before storing. No XSS surface.
- No `console.log` in production frontend code — use `if (process.env.NODE_ENV === "development")` guard
- No `TODO` comments left in implemented code — either implement it or leave a `// Phase 2:` comment

---

## 9. Security Non-Negotiables

- JWT: HMAC-SHA256, 15-minute expiry, verify on every protected endpoint
- Refresh tokens: stored as SHA-256 hash only, rotate on every use
- Purchase tokens: stored as SHA-256 hash only, never returned after issuance
- Passwords: argon2id, never logged, never returned
- SQL: parameterised queries only, no string interpolation
- Comments: maximum 1000 chars, minimum 10 chars, enforced at DB level (CHECK constraint exists in migration) AND at API level before insert
- Handle: server-side validation for allowed characters before insert
- CORS: only allow `https://drtoke.in` in production (already in router.go)
- Admin routes: already protected by `middleware.AdminOnly(cfg.AdminKey)` — don't weaken this

---

## 10. Environment Variables to Add to `.env.example`

```bash
# Auth
JWT_SECRET=change_me_in_production_min_32_chars_random

# Already exists (check and ensure):
ADMIN_KEY=
DATABASE_URL=
MINIO_ENDPOINT=
MINIO_ACCESS_KEY=
MINIO_SECRET_KEY=
MINIO_BUCKET=

# Frontend
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_SITE_URL=https://drtoke.in
```

---

## 11. Existing Catalog Intelligence — DO NOT REWRITE, BUILD ON TOP

The catalog pipeline is already fully implemented. Read and understand these files before touching anything:

### `apps/api/internal/catalog/normaliser/cannabinoids.go` — ₹/mg intelligence
Extracts cannabinoid content from scraped product text using 7-step priority:
1. Explicit "500mg CBD" / "CBD 500mg" patterns
2. Explicit THC mg (skipped if product is labelled THC-free)
3. THC:CBD ratios + total mg
4. % concentration + volume → computed mg (e.g. "5% CBD 30ml" → ~1350mg)
5. % THC + volume
6. Hemp seed / nutrition detection → sets `concentration_type = "hemp_seed"` (no cannabinoid mg, ₹/mg = null)
7. Generic mg fallback with context inference (CBD-labelled vs Vijaya vs unknown)

**Critical: ₹/mg is ONLY computed for `concentration_type IN ('cbd','thc','total')`.** For hemp_seed, nutrition, topicals, and unknowns, `best_price_per_mg` stays NULL and `price_per_mg_basis` shows "n/a". The frontend must display this honestly — never show ₹/mg when the API returns null.

### `apps/api/internal/catalog/normaliser/categories.go` — product type classification
Multi-category classification. First category is primary. Key rules:
- `pet` and `apparel` are EXCLUSIVE — if matched, that's the only category returned
- `extract` (RSO/FECO/hash oil) also gets `edible` as secondary
- `smokable`: flower, bud, pre-roll, joint, hash — legal grey area in India but some Ayush products exist
- `vapeable`: vape carts, pens, distillate cartridges
- `tincture`: oils and drops UNLESS the product is a topical or massage oil (those go to `topical`)
- A product can be multiple categories (RSO paste = extract + edible)

**Frontend must handle multi-category products.** Use the first category as the primary badge, show secondary categories as smaller tags. Filter by primary category only to avoid showing the same product multiple times.

### `apps/api/internal/catalog/compliance/filter.go` — review queue gating
Products auto-queue for human review when:
- `unknown_brand` — brand not in approved list (human must verify Ayush/FSSAI at ayush.gov.in)
- `price_anomaly` — ₹/mg < 0.10 (suspiciously cheap) or > 100 (suspiciously expensive)
- `compliance_uncertain` — prohibited keywords (charas, ganja, "get high", medical claims)

Products that don't pass and don't queue are BLOCKED (not stored in clusters at all).
Trusted aggregators (ItsHemp, CBD Store India) auto-pass the brand check even if brand not yet in our DB.

**The review queue is the most important operational tool.** Without humans resolving it, new brands never enter the catalog.

### `apps/api/internal/jobs/bestdeal.go` — pricing aggregation
Runs after every new listing is added. Finds cheapest in-stock listing per cluster, computes `best_price_inr` and `best_price_per_mg` (using CBD > THC > total cannabinoid priority). Hemp seed / unknown products get NULL best_price_per_mg.

---

## 12. Click Tracking

**New migration `025_click_events.sql`:**
```sql
-- +goose Up
CREATE TABLE click_events (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id      uuid        NOT NULL REFERENCES product_listings(id) ON DELETE CASCADE,
    cluster_id      uuid        NOT NULL REFERENCES product_clusters(id) ON DELETE CASCADE,
    brand_slug      text        NOT NULL,
    source_slug     text        NOT NULL,
    -- context
    page_path       text,       -- which page the click came from (/products, /products/{id}, /brands/{slug})
    filter_context  text,       -- which filters were active (serialised)
    -- purchase correlation
    token_issued    boolean     NOT NULL DEFAULT false,
    -- privacy: no IP, no user_agent, no account_id
    clicked_at      timestamptz NOT NULL DEFAULT now()
);

-- Aggregation indexes (analytics queries will GROUP BY these)
CREATE INDEX click_events_cluster_idx  ON click_events(cluster_id);
CREATE INDEX click_events_brand_idx    ON click_events(brand_slug);
CREATE INDEX click_events_source_idx   ON click_events(source_slug);
CREATE INDEX click_events_date_idx     ON click_events(clicked_at);

-- +goose Down
DROP TABLE click_events;
```

**New handler in `apps/api/internal/api/checkout.go` — update `InitiateCheckout`:**
After inserting the purchase token, also insert a click_event:
```sql
INSERT INTO click_events (listing_id, cluster_id, brand_slug, source_slug, page_path, filter_context, token_issued)
SELECT $1, pl.cluster_id, b.slug, pl.source_slug, $5, $6, true
FROM product_listings pl
JOIN product_clusters pc ON pc.id = pl.cluster_id
JOIN brands b ON b.id = pc.brand_id
WHERE pl.id = $1
```

**New endpoint `GET /admin/analytics/clicks`:**
```go
// Query params: brand_slug, source_slug, days (default 30)
// Returns:
// {
//   total_clicks: N,
//   with_token: N,         -- clicks that issued a purchase token (conversion intent)
//   by_brand: [{brand_slug, clicks, token_rate}],
//   by_source: [{source_slug, clicks}],
//   by_day: [{date, clicks}]
// }
// SQL: GROUP BY brand_slug, source_slug, date_trunc('day', clicked_at)
```

**Frontend: `apps/web/components/products/BuyButton.tsx` — update:**
The click is recorded server-side via `POST /api/checkout/initiate` (which already creates the token + redirects). No separate client-side pixel. Privacy-preserving by design: no IP stored, no user agent stored, just listing + timestamp.

**Frontend: Analytics display (admin page)** — see §13 below.

---

## 13. Admin Review Queue + Analytics Frontend

This is a standalone web page, NOT part of the Next.js SSG build.
It is served by the Go API itself as a self-contained HTML file (similar to the existing `dashboard.html`).
Admin key is passed as a query param or header for simplicity (this page is never public).

**Update `apps/api/internal/api/admin.go` — add review queue resolution handlers:**

These already exist as stubs in `router.go` but need full implementation:

**`GET /admin/review-queue`** (already has stub):
```go
// Returns list of pending review items with full context:
// - review_id, reason (unknown_brand/price_anomaly/compliance_uncertain/etc), reason_detail
// - raw product: name, brand_slug, price, category, description (first 200 chars)
// - source URL (so admin can click-through to verify)
// - created_at
// Sort: oldest first (FIFO processing)
// Include counts by reason to help admin triage
```

**`POST /admin/review-queue/{id}/approve`** (stub exists):
```go
// Sets review_queue.status = 'approved'
// Triggers River job: DedupArgs{RawProductID: raw_id}
// If reason was 'unknown_brand', also auto-approve all other pending items for same brand slug
```

**`POST /admin/review-queue/{id}/reject`** (stub exists):
```go
// Body: {"reason": "string"}  ← human note for audit trail
// Sets review_queue.status = 'rejected', reason_detail = body.reason
// Sets raw_products.compliance_status = 'blocked'
// Does NOT add brand to approved list (reject is per-product, not per-brand)
```

**`POST /admin/review-queue/{id}/reject-brand`** (NEW):
```go
// Body: {"reason": "string"}
// Rejects all pending items from this brand_slug in one shot
// Useful when a scraper picks up a non-compliant brand — reject the entire brand
// Does NOT delete the brand from brands table (just keeps approved=false)
```

**`GET /admin/analytics/clicks`** — see §12 above.

**Update `apps/api/internal/api/dashboard.html`** — the embedded admin dashboard:
The existing dashboard.html is a live catalogue viewer. Add two new tabs:

**Tab: "Review Queue"**
- Table: Reason | Brand | Product | Price | ₹/mg | Source | Age | Actions
- Reason badges: orange for unknown_brand, red for price_anomaly, yellow for compliance_uncertain
- Each row: "Approve" button (green), "Reject" button (red), "Reject Brand" button (dark red)
- "Approve" opens a confirm modal: "Verify at [ayush.gov.in link] before approving"
- Clicking "Source" opens the original listing URL in a new tab so admin can verify
- Shows count: "X pending, Y approved today, Z rejected today"
- Auto-refresh every 60 seconds (simple `setInterval` + fetch)

**Tab: "Click Analytics"**
- Date range picker (last 7/30/90 days)
- Total clicks + token conversion rate (clicks that became purchase tokens)
- Bar chart: clicks by brand (top 10)
- Bar chart: clicks by source (itshemp vs cbdstore vs cannabryl vs direct)
- Line chart: clicks per day
- Use a simple SVG chart (no Chart.js dependency — draw rects and lines directly)
  OR use a tiny CDN-linked Chart.js (acceptable since this is admin-only, never public)

**No React in the admin dashboard.** It's vanilla JS + fetch + inline CSS.
Self-contained in the Go binary via `go:embed`.

---

## 14. Product Display Intelligence (Frontend)

The `/products` catalog page and `/products/[id]` detail page must surface catalog intelligence correctly.

### ₹/mg Display Rules
```typescript
// In ProductCard.tsx and ProductDetail.tsx:

// ONLY show ₹/mg when the API returns a non-null value
// The API sets best_price_per_mg = null for hemp_seed, nutrition, topicals, unknowns
if (product.best_price_per_mg != null) {
  // Show: "₹2.40/mg CBD" (use price_per_mg_basis for the label)
  // Color: green if < 3, amber if 3-8, muted if > 8
} else {
  // Show nothing — or show "N/A" in muted text with tooltip:
  // "₹/mg not applicable for this product type"
}
```

### Category Badge Rules
```typescript
// First category = primary badge (large, colored)
// Secondary categories = small grey tags

// Category color map:
const CATEGORY_COLORS = {
  tincture:  { bg: "rgba(200,168,75,0.15)",  border: "var(--gold)",   text: "var(--gold)"   },
  smokable:  { bg: "rgba(224,122,90,0.15)",  border: "var(--red2)",   text: "var(--red2)"   },
  vapeable:  { bg: "rgba(90,170,74,0.15)",   border: "var(--green2)", text: "var(--green2)" },
  edible:    { bg: "rgba(200,168,75,0.10)",  border: "var(--gold3)",  text: "var(--gold2)"  },
  topical:   { bg: "rgba(176,160,128,0.15)", border: "var(--cream2)", text: "var(--cream2)" },
  extract:   { bg: "rgba(200,168,75,0.12)",  border: "var(--gold)",   text: "var(--gold)"   },
  nutrition: { bg: "rgba(58,122,47,0.12)",   border: "var(--green3)", text: "var(--green2)" },
  beverage:  { bg: "rgba(90,170,74,0.12)",   border: "var(--green2)", text: "var(--green2)" },
  pet:       { bg: "rgba(176,160,128,0.12)", border: "var(--cream2)", text: "var(--cream)"  },
}
```

### Smokable Warning
If a product's primary OR secondary category is `smokable`:
```tsx
<div className="smokable-warning">
  ⚠ Smokable hemp products occupy a legal grey zone in India.
  Ayush-licensed extracts are protected; raw flower is not.
  Know your state laws before purchasing.
</div>
```
Style: amber border, small text, non-dismissable. Always visible on the product card and detail page.

### Prescription Required Badge
If `product.prescription_required === true`:
```tsx
<span className="rx-badge">Rx Required</span>
```
Style: red border, "Prescription required — available via licensed Ayush practitioners only".
Show prominently, above the buy button. The buy button should still work (links to a medical cannabis platform).

### Verified Brand vs Unknown Brand
- Verified brand (`brand.verified === true`): show Ayush/FSSAI badges normally
- Brand not yet verified (scraped but unverified): show "Pending Verification" badge in amber
  - Still show the product, but disclaimer: "Compliance not yet confirmed by Dr Toke editorial team"
  - The buy button still works (users can make their own choices)
  - This is transparent, not paternalistic

### ₹/mg Value Tiers (for product listing sort + visual emphasis)
Products with known cannabinoid content should be sortable by ₹/mg:
- Excellent value: < ₹2/mg (show gold-tinted background on price)
- Good value: ₹2–5/mg
- Average: ₹5–10/mg
- Premium: > ₹10/mg (show no special treatment)

---

## 15. Things Already Done (Don't Redo)

- URL-persistent brand filter (`?filter=category`) — BrandFilter.tsx ✓
- URL-persistent state filter (`?status=legal`) — StateFilter.tsx ✓
- Disclaimer on every page — layout.tsx ✓
- Security headers — next.config.ts ✓
- Consent banner + analytics gate ✓
- i18n scaffold (EN + HI locale files, custom LocaleProvider) ✓
- All 21 DB migrations — brands, products, clusters, variants, images, affiliate programs, review queue, purchase tokens, price history, survey ✓
- Cannabinoid extraction from text — normaliser/cannabinoids.go ✓
- Multi-category classification (smokable/vapeable/edible/tincture/topical/extract/nutrition/pet/apparel) — normaliser/categories.go ✓
- ₹/mg computation with correct null-for-hemp-seed logic — jobs/bestdeal.go ✓
- Compliance gating + review queue routing — catalog/compliance/filter.go ✓
- Scrapers: ItsHemp, Cannabryl, Shopify, WooCommerce ✓
- Background jobs: scrape, normalise, dedup, compliance, images, bestdeal — River queue ✓
- Rate limiting + request ID + real IP middleware ✓
- Admin routes protected by AdminOnly middleware ✓
- ListBrands / GetBrand / ApproveBrand / ListPendingBrands handlers (fully implemented) ✓
- ListProducts / GetProduct handlers with full filter + pagination ✓
- InitiateCheckout stub, SubmitSurvey stub (need DB wiring per §5A) ✓ stubs

---

## 16. Definition of Done

After implementation:
- `cd apps/api && go build ./...` — zero errors
- `cd apps/web && pnpm build:clearnet` — zero TypeScript errors, zero build errors
- All auth flows work end-to-end: register → login → refresh → logout → claim-token
- Comment flow: unauthenticated user sees "Join to comment" → registers → posts comment
- Verified purchase flow: buy button → token issued → navigate → come back → claim token → comment shows verified badge
- Forum: admin creates + publishes post via API, anyone reads and comments
- Product catalog: live fetch from API, filters persist in URL, category badges, ₹/mg correct (null for hemp seed), smokable warning shown
- Review queue: admin can see pending items, approve/reject/reject-brand, re-queued items flow through to clusters
- Click analytics: clicks tracked on purchase token issuance, visible in admin dashboard
- Survey: submits to DB counters (not localStorage), results fetched from DB
- All new API routes: correct HTTP status codes (200/201/400/401/403/404/500)
- No secrets hardcoded
- No PII stored (verify by reading every CREATE TABLE in migrations)
