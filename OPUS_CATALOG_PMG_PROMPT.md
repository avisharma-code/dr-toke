# Opus task — Dr Toke catalogue: cannabinoid economics, compliance, and confidence-based classification

You are working in the **Dr Toke** monorepo. `apps/api` = Go 1.25 (Chi, pgx v5, River jobs, Goose migrations, Postgres + MinIO). `apps/web` = Next.js 15 static export. The catalogue is a pipeline: **scrape → normalise → compliance → dedup → best-deal**, clustering India's legal cannabinoid products and ranking them by ₹ per mg of active cannabinoid.

This task fixes the **data-quality core** of the catalogue. It is the result of a real debugging session; the diagnoses below are confirmed against live data, not guesses.

---

## Already fixed in a previous pass — DO NOT regress these

These landed and are verified; build on them, don't undo them:

- **`internal/catalog/normaliser/categories.go`** — classification now uses **word-boundary** regexes (`wordSet`/`\b…\b`), not `strings.Contains`. Pet & apparel are **exclusive** categories. `"joint"` was removed from smokable (it meant "joint pain"). Consumption FORM (topical/edible/tincture/etc.) takes primary precedence over `extract`. A `reConcentrate` rule maps "not diluted with carrier oil" / distillate / dab → vapeable.
- **`internal/jobs/dedup.go`** — the "existing cluster (fingerprint match)" branch now refreshes ALL derived fields (category, categories, cannabinoids, etc.). Previously it only bumped `last_seen_at`, so reprocessing never applied any classifier change. **This is critical: keep it.**
- **`internal/jobs/compliance.go`** — `pass`, trusted-`unknown_brand`, and `queue` cases all enqueue `dedup`. `blocked` does not; instead it hides any existing cluster via `in_stock=false`.
- **`internal/api/products.go`** — `ListProducts` with no `category` param excludes pet & apparel (primary column AND the `categories` array) → a clean "human catalogue".

After any change: rebuild the API, restart it, and `POST /admin/reprocess` (admin key `demo-admin-key`, see `apps/api/.env`) to re-run the pipeline over all ~2,800 raw products.

---

## The work (four parts). Canonical test product: **"Cannavedic – CannEx Strong Plus THC+CBD Extract (10:1 THC:CBD) 1000mg | 1ml"** — it exhibits every bug below.

### PART 1 — Cannabinoid extraction is wrong (THC products labeled CBD)
**File:** `internal/catalog/normaliser/cannabinoids.go`

Current behaviour: `ExtractCannabinoids` early-`return`s on the first match, and the ratio regexes only match `THC:CBD <n>:<m>` with the numbers AFTER the label. Real copy says **"(10:1 THC:CBD)"** and **"THC:CBD ratio of 10:1"** (numbers before/around the label). Result for CannEx Strong Plus: stored `cbd_mg=909, thc_mg=0, concentration_type=cbd` — but it is a **THC-dominant 10:1** product. Backwards.

Required:
- Parse ratios in BOTH orders: `THC:CBD 10:1`, `(10:1 THC:CBD)`, `ratio of 10:1`, `CBD:THC 1:10`, etc. Determine which cannabinoid the ratio is dominant in and split the total mg accordingly.
- Detect **THC-dominant** wording ("THC-dominant", "high THC", "THC tolerance") to disambiguate when only a total mg + ratio exist.
- Independently capture **both** `cbd_mg` and `thc_mg` when both are present (don't early-return after one). Set `concentration_type` to the dominant basis but keep both numbers.
- Preserve THC-free handling (`reTHCFree`) and hemp-seed/nutrition (no cannabinoids → ₹/mg null).
- Acceptance: CannEx Strong Plus → `thc_mg ≈ 909`, `cbd_mg ≈ 91`, `concentration_type=thc` (or `total`), NOT cbd-dominant.

### PART 2 — Per-cannabinoid ₹/mg + basis-aware sorting
**Files:** new migration `internal/db/migrations/027_*.sql`, `internal/jobs/bestdeal.go`, `internal/api/products.go`, `apps/web`.

Today `product_clusters.best_price_per_mg` is a single column computed as `best_price / COALESCE(cbd_mg, thc_mg, total_cannabinoids_mg)`, and `sort=value` orders the whole catalogue by it — ranking per-mg-CBD, per-mg-THC and per-mg-total against each other as if comparable. They are not.

Required:
- Migration: add `cbd_price_per_mg numeric`, `thc_price_per_mg numeric` to `product_clusters` (+ partial indexes like `product_clusters_price_idx`). Keep `best_price_per_mg` (dominant basis) for back-compat.
- `bestdeal.go`: also compute `cbd_price_per_mg = best_price/cbd_mg` (when `cbd_mg>0`) and `thc_price_per_mg = best_price/thc_mg` (when `thc_mg>0`); else NULL.
- `products.go`: add query param `basis = cbd | thc`. When set, **filter** to products having that cannabinoid and **sort `value`** by `{cbd|thc}_price_per_mg ASC NULLS LAST` (like-with-like). Add the two columns to the SELECT, `Product` struct, and JSON. Consider defaulting the catalogue sort to `new` when no basis is chosen (cross-basis value ranking is misleading) — document the choice.
- Frontend: `lib/catalog.ts` (add fields + `basis` to the query); `components/products/CatalogGrid.tsx` (a "Compare by: CBD ₹/mg | THC ₹/mg" control, URL-persisted, wired to the value sort); `components/products/ProductCard.tsx` (show BOTH figures when both exist, e.g. `₹2.10/mg CBD · ₹6.40/mg THC`; keep `price_per_mg_basis` label + `pmgColor` as the single-cannabinoid fallback; hemp-seed still shows "₹/mg n/a").
- Acceptance: a full-spectrum/vijaya product returns both `cbd_mg`+`thc_mg` and both ₹/mg fields; `GET /api/products?sort=value&basis=cbd` vs `basis=thc` return different, internally-comparable lists; cards show both figures.

### PART 3 — Compliance: block → review, stop hiding legit products
**Files:** `internal/catalog/compliance/filter.go`, `internal/jobs/compliance.go`.

`prohibitedKeywords` includes `marijuana`, `ganja`, `charas`, `weed`, `psychoactive`, `get high`, `cures cancer`, etc., matched with `strings.Contains`. A hit returns `Pass:false, Queue:false` → the product is hidden (`in_stock=false`). **CannEx Strong Plus is hidden solely because its description contains the word "marijuana."** That's wrong for a cannabis-education catalogue.

Required:
- Split the list into two tiers:
  - **Hard-block** (genuinely non-compliant medical/illegal claims): "cures cancer", "cures diabetes", "reverses [disease]", "guaranteed high", explicit illegal-sale language. These stay blocked/hidden.
  - **Soft / review** (ordinary cannabis vocabulary): "marijuana", "ganja", "charas", "weed", "psychoactive", "get high". These should **route to the review queue** (a NEW `review_reason`, e.g. `terminology_review`) and **still appear** in the catalogue (enqueue dedup), not be hidden.
- Use word-boundary matching, not substring.
- Acceptance: CannEx Strong Plus is no longer hidden; it appears (flagged for review), with the corrected THC-dominant cannabinoids and a vapeable/concentrate classification.

### PART 4 — Confidence-scored classification → review queue for ambiguous FORM
**Files:** `internal/catalog/normaliser/categories.go` (+ a confidence signal), `internal/jobs/normalise.go`, `internal/jobs/compliance.go` / `review_queue`.

Keyword rules cannot cleanly separate e.g. a pure vape concentrate from a sublingual tincture, or a "smoke *or* vaporize" herbal blend (legitimately both). Today the regex silently guesses and the wrong guess ships.

Required:
- Have `ClassifyCategories` (or a sibling) return a **confidence/ambiguity signal** — e.g. low confidence when: multiple mutually-exclusive forms match (smokable+vapeable, tincture+vapeable via concentrate), or only the catch-all `other` matches, or a high-potency low-volume liquid can't be pinned to vape vs tincture.
- When low-confidence, enqueue a `review_queue` row (`reason='compliance_uncertain'` or a new `category_uncertain`) so an analyst can set the definitive primary category. The product still shows with its best-guess category meanwhile.
- Surface these in the existing admin dashboard review queue (`internal/api/dashboard.html`, `/admin/review-queue`) so a human can resolve the form.
- Acceptance: "smoke or vaporize" herbal blends and pure concentrates land in review with a clear reason; resolving in the dashboard sets the category and it sticks through reprocess.

---

## Build / verify
- `go build ./...` and `go vet ./...` clean; `cd apps/web && pnpm typecheck` clean.
- Apply data changes: restart API, `POST /admin/reprocess`, wait for the queue to drain (River default queue, ~1–2 min), then re-query.
- Rebuild the static site with `NEXT_PUBLIC_API_URL=http://localhost:8080 SITE_TIER=clearnet pnpm build` and serve `apps/web/out` (see `scripts/demo-up.sh`). The frontend fetches the live API, so API-only changes need no rebuild; component changes do.
- Direct DB inspection (no psql installed locally) via the container:
  `docker compose exec -T postgres psql -U drtoke -d drtoke -c "<sql>"`.

## Definition of done
1. CannEx Strong Plus: visible (not hidden), THC-dominant cannabinoids correct, classified vapeable/concentrate, flagged for terminology review.
2. ₹/mg shows CBD and THC separately; value sort is basis-scoped and comparable.
3. Ordinary cannabis terminology no longer hard-hides products; only genuine bad claims do.
4. Ambiguous-form products go to the review queue instead of shipping a silent wrong guess.
5. No regression to the "already fixed" list above (word-boundary categories, pet/apparel separation, reprocess actually updating clusters).
