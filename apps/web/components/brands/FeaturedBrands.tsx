"use client";

import { BrandCard } from "@/components/brands/BrandCard";
import { useFetch } from "@/lib/useFetch";
import type { BrandListResponse } from "@/lib/catalog";

// Live featured brands for the homepage. ListBrands is ordered by product_count
// DESC, so the first few are the most active verified brands.
export function FeaturedBrands({ count = 4 }: { count?: number }) {
  const { data, loading, error } = useFetch<BrandListResponse>("/api/brands");
  const brands = (data?.brands ?? []).slice(0, count);

  if (error) return null; // homepage degrades gracefully — section just stays empty

  if (loading) {
    return (
      <div className="grid gap-[1.1rem]" style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}>
        {Array.from({ length: count }).map((_, i) => (
          <div
            key={i}
            className="rounded-[4px] h-[220px] animate-pulse"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.15)" }}
          />
        ))}
      </div>
    );
  }

  return (
    <div className="grid gap-[1.1rem]" style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}>
      {brands.map((b, i) => (
        <BrandCard key={b.id} brand={b} index={i} />
      ))}
    </div>
  );
}
