"use client";

import { Suspense, useCallback } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useFetch } from "@/lib/useFetch";
import type { ProductListResponse } from "@/lib/catalog";
import { ProductCard } from "./ProductCard";

const CATEGORIES = [
  "tincture",
  "edible",
  "topical",
  "smokable",
  "vapeable",
  "extract",
  "beverage",
  "nutrition",
  "pet",
] as const;

const EXTRACTS = [
  { key: "", label: "All extracts" },
  { key: "full_spectrum", label: "Full Spectrum" },
  { key: "broad_spectrum", label: "Broad Spectrum" },
  { key: "isolate", label: "Isolate" },
  { key: "vijaya", label: "Vijaya" },
] as const;

const SORTS = [
  { key: "value", label: "Best ₹/mg" },
  { key: "price", label: "Lowest price" },
  { key: "new", label: "Newest" },
] as const;

// Scopes ₹/mg + the value sort to one cannabinoid, so CBD and THC products
// aren't ranked against each other on incomparable bases.
const BASES = [
  { key: "", label: "₹/mg: dominant" },
  { key: "cbd", label: "₹/mg: CBD only" },
  { key: "thc", label: "₹/mg: THC only" },
] as const;

const PER_PAGE = 24;

function CatalogInner() {
  const router = useRouter();
  const params = useSearchParams();

  const category = params.get("category") ?? "";
  const extract = params.get("extract") ?? "";
  const brand = params.get("brand") ?? "";
  const sort = params.get("sort") ?? "value";
  const basis = params.get("basis") ?? "";
  const verifiedOnly = params.get("verified") === "true";
  const page = Math.max(1, parseInt(params.get("page") ?? "1", 10) || 1);

  const setParam = useCallback(
    (updates: Record<string, string | null>) => {
      const next = new URLSearchParams(params.toString());
      for (const [k, v] of Object.entries(updates)) {
        if (v === null || v === "") next.delete(k);
        else next.set(k, v);
      }
      // Any filter change resets to page 1.
      if (!("page" in updates)) next.delete("page");
      router.push(`/products?${next.toString()}`, { scroll: false });
    },
    [params, router],
  );

  // Build API query.
  const query = new URLSearchParams({ sort, limit: String(PER_PAGE), page: String(page) });
  if (category) query.set("category", category);
  if (extract) query.set("extract", extract);
  if (brand) query.set("brand", brand);
  if (basis) query.set("basis", basis);
  if (verifiedOnly) query.set("verified", "true");

  const { data, loading, error } = useFetch<ProductListResponse>(`/api/products?${query.toString()}`);

  const products = data?.products ?? [];
  const total = data?.total ?? 0;
  const pages = Math.ceil(total / PER_PAGE);

  const pill = (active: boolean) =>
    ({
      background: active ? "var(--gold)" : "transparent",
      color: active ? "var(--bg)" : "var(--cream2)",
      borderColor: active ? "var(--gold)" : "rgba(58,122,47,0.4)",
    }) as const;

  return (
    <>
      {/* Filters */}
      <div className="flex flex-col gap-3 mb-8">
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => setParam({ category: null })}
            className="text-[0.78rem] px-3 py-[0.3rem] rounded-[2px] border cursor-pointer"
            style={pill(category === "")}
          >
            All
          </button>
          {CATEGORIES.map((c) => (
            <button
              key={c}
              onClick={() => setParam({ category: c })}
              className="text-[0.78rem] px-3 py-[0.3rem] rounded-[2px] border cursor-pointer capitalize"
              style={pill(category === c)}
            >
              {c}
            </button>
          ))}
        </div>

        <div className="flex flex-wrap gap-3 items-center">
          <select
            value={extract}
            onChange={(e) => setParam({ extract: e.target.value })}
            className="text-[0.78rem] px-3 py-[0.35rem] rounded-[2px] text-cream2 cursor-pointer"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.4)" }}
          >
            {EXTRACTS.map((e) => (
              <option key={e.key} value={e.key}>
                {e.label}
              </option>
            ))}
          </select>

          <select
            value={sort}
            onChange={(e) => setParam({ sort: e.target.value })}
            className="text-[0.78rem] px-3 py-[0.35rem] rounded-[2px] text-cream2 cursor-pointer"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.4)" }}
          >
            {SORTS.map((s) => (
              <option key={s.key} value={s.key}>
                {s.label}
              </option>
            ))}
          </select>

          <select
            value={basis}
            onChange={(e) => setParam({ basis: e.target.value })}
            className="text-[0.78rem] px-3 py-[0.35rem] rounded-[2px] text-cream2 cursor-pointer"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.4)" }}
            title="Compare price per mg of a single cannabinoid"
          >
            {BASES.map((b) => (
              <option key={b.key} value={b.key}>
                {b.label}
              </option>
            ))}
          </select>

          <label className="flex items-center gap-2 text-[0.78rem] text-cream2 cursor-pointer">
            <input
              type="checkbox"
              checked={verifiedOnly}
              onChange={(e) => setParam({ verified: e.target.checked ? "true" : null })}
            />
            Verified brands only
          </label>

          {brand && (
            <button
              onClick={() => setParam({ brand: null })}
              className="text-[0.72rem] px-2 py-1 rounded-[2px] text-gold cursor-pointer"
              style={{ border: "1px solid var(--gold)" }}
            >
              brand: {brand} ✕
            </button>
          )}

          <span className="text-[0.75rem] text-cream2 ml-auto">
            {loading ? "Loading…" : `${total} product${total === 1 ? "" : "s"}`}
          </span>
        </div>
      </div>

      {/* Grid / states */}
      {error ? (
        <p className="text-cream2 py-12 text-center">
          Could not load the catalog. The data service may be offline.{" "}
          <span className="opacity-60">({error.message})</span>
        </p>
      ) : loading && products.length === 0 ? (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(250px, 1fr))" }}
        >
          {Array.from({ length: 8 }).map((_, i) => (
            <div
              key={i}
              className="rounded-[5px] aspect-[3/4] animate-pulse"
              style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.15)" }}
            />
          ))}
        </div>
      ) : products.length === 0 ? (
        <p className="text-cream2 py-12 text-center">
          No products match these filters.{" "}
          <button onClick={() => setParam({ category: null, extract: null, brand: null })} className="text-gold cursor-pointer">
            Clear filters
          </button>
        </p>
      ) : (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(250px, 1fr))" }}
        >
          {products.map((p, i) => (
            <ProductCard key={p.id} p={p} index={i} />
          ))}
        </div>
      )}

      {/* Pagination */}
      {pages > 1 && (
        <div className="flex items-center justify-center gap-4 mt-10 text-[0.85rem] text-cream2">
          <button
            disabled={page <= 1}
            onClick={() => setParam({ page: String(page - 1) })}
            className="px-3 py-1.5 rounded-[2px] cursor-pointer disabled:opacity-40"
            style={{ border: "1px solid rgba(58,122,47,0.3)" }}
          >
            ← Prev
          </button>
          <span>
            Page {page} of {pages}
          </span>
          <button
            disabled={page >= pages}
            onClick={() => setParam({ page: String(page + 1) })}
            className="px-3 py-1.5 rounded-[2px] cursor-pointer disabled:opacity-40"
            style={{ border: "1px solid rgba(58,122,47,0.3)" }}
          >
            Next →
          </button>
        </div>
      )}
    </>
  );
}

export function CatalogGrid() {
  return (
    <Suspense fallback={null}>
      <CatalogInner />
    </Suspense>
  );
}
