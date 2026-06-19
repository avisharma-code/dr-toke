"use client";

// Filter state persists in the URL (?filter=) for sharability.
// Categories match the live product taxonomy (same as the /products catalog).

import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";

const FILTERS: { key: string; label: string }[] = [
  { key: "all", label: "All" },
  { key: "tincture", label: "Tinctures" },
  { key: "edible", label: "Edibles" },
  { key: "topical", label: "Topicals" },
  { key: "vapeable", label: "Vapeables" },
  { key: "smokable", label: "Smokables" },
  { key: "extract", label: "Extracts" },
  { key: "beverage", label: "Beverages" },
  { key: "nutrition", label: "Nutrition" },
  { key: "pet", label: "Pet" },
];

interface BrandFilterProps {
  current: string;
  available?: string[]; // categories actually present in the loaded brands
}

export function BrandFilter({ current, available }: BrandFilterProps) {
  const router = useRouter();
  const searchParams = useSearchParams();

  const setFilter = useCallback(
    (key: string) => {
      const params = new URLSearchParams(searchParams.toString());
      if (key === "all") params.delete("filter");
      else params.set("filter", key);
      router.push(`/brands?${params.toString()}`, { scroll: false });
    },
    [router, searchParams],
  );

  const shown = available
    ? FILTERS.filter((f) => f.key === "all" || available.includes(f.key))
    : FILTERS;

  return (
    <div className="reveal flex flex-wrap gap-[0.55rem] mb-8">
      {shown.map((f) => {
        const active = current === f.key || (f.key === "all" && current === "all");
        return (
          <button
            key={f.key}
            onClick={() => setFilter(f.key)}
            className="text-[0.8rem] px-[0.9rem] py-[0.35rem] rounded-[2px] tracking-[0.05em] font-medium transition-all duration-200 cursor-pointer border"
            style={{
              background: active ? "var(--gold)" : "transparent",
              color: active ? "var(--bg)" : "var(--cream2)",
              borderColor: active ? "var(--gold)" : "rgba(58,122,47,0.4)",
              fontFamily: "var(--font-body), sans-serif",
            }}
            aria-pressed={active}
          >
            {f.label}
          </button>
        );
      })}
    </div>
  );
}
