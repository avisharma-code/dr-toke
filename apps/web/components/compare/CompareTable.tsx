"use client";

// The Dr Toke price-per-mg comparison table — modelled on
// compareproteinprices.com: one dense sortable table, the normalised
// ₹-per-mg-of-cannabinoid as "the only number that matters", everything
// filtered/sorted client-side in place.

import { useMemo, useState } from "react";
import Link from "next/link";
import { useFetch } from "@/lib/useFetch";
import { BuyButton } from "@/components/products/BuyButton";
import { pmgColor, formatINR } from "@/lib/catalog";

interface CompareItem {
  id: string;
  name: string;
  brand: string;
  brand_slug: string;
  verified: boolean;
  category: string;
  extract_type: string;
  cbd_mg: number | null;
  thc_mg: number | null;
  total_mg: number | null;
  basis: string;
  volume_ml: number | null;
  weight_g: number | null;
  price_inr: number;
  cbd_pmg: number | null;
  thc_pmg: number | null;
  best_pmg: number;
  rx: boolean;
  listing_id: string | null;
  source: string | null;
  source_url: string | null;
  affiliate_url: string | null;
}

interface CompareResponse {
  items: CompareItem[];
  total: number;
  last_updated: string;
}

type Basis = "best" | "cbd" | "thc";
type SortKey = "pmg" | "price" | "mg" | "brand" | "name" | "category";

const CATEGORIES = ["tincture", "edible", "topical", "smokable", "vapeable", "extract", "beverage"];
const EXTRACTS = ["full_spectrum", "broad_spectrum", "isolate", "vijaya"];

function pmgFor(it: CompareItem, basis: Basis): number | null {
  if (basis === "cbd") return it.cbd_pmg;
  if (basis === "thc") return it.thc_pmg;
  return it.best_pmg;
}

function mgFor(it: CompareItem, basis: Basis): number | null {
  if (basis === "cbd") return it.cbd_mg;
  if (basis === "thc") return it.thc_mg;
  return it.total_mg;
}

export function CompareTable() {
  const { data, loading, error } = useFetch<CompareResponse>("/api/compare");

  const [basis, setBasis] = useState<Basis>("best");
  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("");
  const [extract, setExtract] = useState("");
  const [brand, setBrand] = useState("");
  const [verifiedOnly, setVerifiedOnly] = useState(false);
  const [noRx, setNoRx] = useState(false);
  const [maxBudget, setMaxBudget] = useState("");
  const [sortKey, setSortKey] = useState<SortKey>("pmg");
  const [sortAsc, setSortAsc] = useState(true);

  const items = useMemo(() => data?.items ?? [], [data]);

  const brands = useMemo(
    () => Array.from(new Set(items.map((i) => i.brand))).sort(),
    [items],
  );

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    const budget = parseFloat(maxBudget) || Infinity;
    let out = items.filter((it) => {
      if (pmgFor(it, basis) == null) return false;
      if (q && !(it.name + " " + it.brand).toLowerCase().includes(q)) return false;
      if (category && it.category !== category) return false;
      if (extract && it.extract_type !== extract) return false;
      if (brand && it.brand !== brand) return false;
      if (verifiedOnly && !it.verified) return false;
      if (noRx && it.rx) return false;
      if (it.price_inr > budget) return false;
      return true;
    });
    const dir = sortAsc ? 1 : -1;
    out = [...out].sort((a, b) => {
      switch (sortKey) {
        case "pmg":
          return ((pmgFor(a, basis) ?? Infinity) - (pmgFor(b, basis) ?? Infinity)) * dir;
        case "price":
          return (a.price_inr - b.price_inr) * dir;
        case "mg":
          return ((mgFor(a, basis) ?? 0) - (mgFor(b, basis) ?? 0)) * dir;
        case "brand":
          return a.brand.localeCompare(b.brand) * dir;
        case "name":
          return a.name.localeCompare(b.name) * dir;
        case "category":
          return a.category.localeCompare(b.category) * dir;
      }
    });
    return out;
  }, [items, basis, search, category, extract, brand, verifiedOnly, noRx, maxBudget, sortKey, sortAsc]);

  function clickSort(k: SortKey) {
    if (k === sortKey) setSortAsc(!sortAsc);
    else {
      setSortKey(k);
      setSortAsc(true);
    }
  }

  function reset() {
    setSearch(""); setCategory(""); setExtract(""); setBrand("");
    setVerifiedOnly(false); setNoRx(false); setMaxBudget("");
    setBasis("best"); setSortKey("pmg"); setSortAsc(true);
  }

  const inputStyle = {
    background: "var(--bg2)",
    border: "1px solid rgba(58,122,47,0.4)",
    color: "var(--cream)",
  } as const;

  const arrow = (k: SortKey) => (sortKey === k ? (sortAsc ? " ↑" : " ↓") : "");

  if (error) {
    return (
      <p className="text-cream2 py-12 text-center">
        Could not load comparison data. <span className="opacity-60">({error.message})</span>
      </p>
    );
  }

  return (
    <div>
      {/* ── Filter bar ── */}
      <div className="flex flex-wrap gap-2 items-center mb-3">
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Search product or brand…"
          className="text-[0.8rem] px-3 py-[0.4rem] rounded-[3px] w-[220px]"
          style={inputStyle}
        />
        <select value={basis} onChange={(e) => setBasis(e.target.value as Basis)}
          className="text-[0.8rem] px-2 py-[0.4rem] rounded-[3px] cursor-pointer" style={inputStyle}
          title="Which cannabinoid to normalise price against">
          <option value="best">₹/mg — dominant</option>
          <option value="cbd">₹/mg of CBD</option>
          <option value="thc">₹/mg of THC</option>
        </select>
        <select value={category} onChange={(e) => setCategory(e.target.value)}
          className="text-[0.8rem] px-2 py-[0.4rem] rounded-[3px] cursor-pointer capitalize" style={inputStyle}>
          <option value="">All categories</option>
          {CATEGORIES.map((c) => <option key={c} value={c}>{c}</option>)}
        </select>
        <select value={extract} onChange={(e) => setExtract(e.target.value)}
          className="text-[0.8rem] px-2 py-[0.4rem] rounded-[3px] cursor-pointer" style={inputStyle}>
          <option value="">All extracts</option>
          {EXTRACTS.map((x) => <option key={x} value={x}>{x.replace("_", " ")}</option>)}
        </select>
        <select value={brand} onChange={(e) => setBrand(e.target.value)}
          className="text-[0.8rem] px-2 py-[0.4rem] rounded-[3px] cursor-pointer max-w-[170px]" style={inputStyle}>
          <option value="">All brands</option>
          {brands.map((b) => <option key={b} value={b}>{b}</option>)}
        </select>
        <input
          value={maxBudget}
          onChange={(e) => setMaxBudget(e.target.value.replace(/[^\d]/g, ""))}
          placeholder="Max ₹"
          inputMode="numeric"
          className="text-[0.8rem] px-3 py-[0.4rem] rounded-[3px] w-[90px]"
          style={inputStyle}
        />
        <label className="flex items-center gap-1 text-[0.78rem] text-cream2 cursor-pointer">
          <input type="checkbox" checked={verifiedOnly} onChange={(e) => setVerifiedOnly(e.target.checked)} />
          Verified
        </label>
        <label className="flex items-center gap-1 text-[0.78rem] text-cream2 cursor-pointer">
          <input type="checkbox" checked={noRx} onChange={(e) => setNoRx(e.target.checked)} />
          No Rx
        </label>
        <button onClick={reset}
          className="text-[0.74rem] px-2 py-[0.35rem] rounded-[3px] text-gold cursor-pointer"
          style={{ border: "1px solid var(--gold)" }}>
          Reset
        </button>
        <span className="text-[0.76rem] text-cream2 ml-auto">
          {loading ? "Loading…" : `${filtered.length} of ${items.length} products`}
          {data?.last_updated && (
            <span className="opacity-50"> · updated {data.last_updated.slice(0, 10)}</span>
          )}
        </span>
      </div>

      {/* ── Table ── */}
      <div className="overflow-x-auto rounded-[4px]" style={{ border: "1px solid rgba(58,122,47,0.3)" }}>
        <table className="w-full text-[0.82rem]" style={{ borderCollapse: "collapse" }}>
          <thead>
            <tr className="text-left text-[0.66rem] uppercase tracking-[0.08em] text-gold sticky top-0"
              style={{ background: "var(--bg3)" }}>
              <Th onClick={() => clickSort("pmg")} label={`₹/mg${arrow("pmg")}`} title="Price per mg of cannabinoid — the only number that matters" />
              <Th onClick={() => clickSort("price")} label={`Price${arrow("price")}`} />
              <Th onClick={() => clickSort("mg")} label={`Content${arrow("mg")}`} />
              <th className="px-3 py-2 font-semibold">Size</th>
              <Th onClick={() => clickSort("brand")} label={`Brand${arrow("brand")}`} />
              <Th onClick={() => clickSort("name")} label={`Product${arrow("name")}`} />
              <Th onClick={() => clickSort("category")} label={`Type${arrow("category")}`} />
              <th className="px-3 py-2 font-semibold">Buy</th>
            </tr>
          </thead>
          <tbody>
            {loading && items.length === 0 ? (
              <tr><td colSpan={8} className="px-3 py-10 text-center text-cream2">Loading the catalogue…</td></tr>
            ) : filtered.length === 0 ? (
              <tr><td colSpan={8} className="px-3 py-10 text-center text-cream2">
                No products match. <button onClick={reset} className="text-gold cursor-pointer">Reset filters</button>
              </td></tr>
            ) : (
              filtered.map((it, i) => {
                const pmg = pmgFor(it, basis)!;
                const mg = mgFor(it, basis);
                const topPick = sortKey === "pmg" && sortAsc && i < 3;
                return (
                  <tr key={it.id}
                    className="border-t"
                    style={{
                      borderColor: "rgba(58,122,47,0.18)",
                      background: topPick ? "rgba(90,170,74,0.07)" : i % 2 ? "rgba(255,255,255,0.012)" : "transparent",
                    }}>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap font-bold"
                      style={{ color: pmgColor(pmg) ?? "var(--cream2)" }}>
                      ₹{pmg.toFixed(2)}
                      {topPick && <span className="ml-1 text-[0.6rem]" title="Best value right now">★</span>}
                      {basis === "best" && (
                        <span className="ml-1 text-[0.6rem] font-normal text-cream2 uppercase">{it.basis}</span>
                      )}
                    </td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap text-cream">{formatINR(it.price_inr)}</td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap text-cream2">
                      {mg ? `${Math.round(mg)}mg` : "—"}
                      {it.cbd_mg && it.thc_mg ? (
                        <span className="text-[0.66rem] opacity-70"> ({Math.round(it.cbd_mg)}C/{Math.round(it.thc_mg)}T)</span>
                      ) : null}
                    </td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap text-cream2">
                      {it.volume_ml ? `${it.volume_ml}ml` : it.weight_g ? `${it.weight_g}g` : "—"}
                    </td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap">
                      <span className="text-cream">{it.brand}</span>
                      {it.verified && <span className="ml-1 text-green2 text-[0.7rem]" title="Verified by Dr Toke">✓</span>}
                    </td>
                    <td className="px-3 py-[0.55rem] max-w-[340px]">
                      <Link href={`/product?id=${encodeURIComponent(it.id)}`} className="text-cream hover:text-gold line-clamp-1">
                        {it.name}
                      </Link>
                      {it.rx && <span className="text-[0.6rem]" style={{ color: "var(--red2)" }}> Rx</span>}
                    </td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap text-cream2 capitalize">{it.category}</td>
                    <td className="px-3 py-[0.55rem] whitespace-nowrap">
                      {it.source_url ? (
                        <BuyButton
                          compact
                          listingId={it.listing_id ?? undefined}
                          sourceUrl={it.source_url}
                          affiliateUrl={it.affiliate_url}
                          label={it.source ?? "store"}
                          pagePath="/compare"
                        />
                      ) : (
                        <span className="text-cream2 opacity-50 text-[0.72rem]">—</span>
                      )}
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      <p className="text-[0.68rem] text-cream2 opacity-60 mt-3">
        ₹/mg = listed price ÷ stated cannabinoid content. Always verify the live price and COA with the seller
        before purchase. Products marked Rx require a valid prescription.
      </p>
    </div>
  );
}

function Th({ label, onClick, title }: { label: string; onClick: () => void; title?: string }) {
  return (
    <th className="px-3 py-2 font-semibold cursor-pointer select-none hover:text-gold2" onClick={onClick} title={title ?? "Click to sort"}>
      {label}
    </th>
  );
}
