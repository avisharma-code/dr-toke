"use client";

import { Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { BrandCard } from "@/components/brands/BrandCard";
import { BrandFilter } from "@/components/brands/BrandFilter";
import { useFetch } from "@/lib/useFetch";
import type { BrandListResponse } from "@/lib/catalog";

function BrandsGridInner() {
  const searchParams = useSearchParams();
  const filter = searchParams.get("filter") ?? "all";

  const { data, loading, error } = useFetch<BrandListResponse>("/api/brands");
  const brands = data?.brands ?? [];

  // Categories actually present across loaded brands → drive the filter chips.
  const available = Array.from(new Set(brands.flatMap((b) => b.categories))).sort();

  const filtered =
    filter === "all" ? brands : brands.filter((b) => b.categories.includes(filter));

  return (
    <>
      <BrandFilter current={filter} available={available} />

      {error ? (
        <p className="text-cream2 text-base py-12 text-center">
          Could not load the brand directory. The data service may be offline.{" "}
          <span className="opacity-60">({error.message})</span>
        </p>
      ) : loading ? (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {Array.from({ length: 6 }).map((_, i) => (
            <div
              key={i}
              className="rounded-[4px] h-[220px] animate-pulse"
              style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.15)" }}
            />
          ))}
        </div>
      ) : filtered.length > 0 ? (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {filtered.map((b, i) => (
            <BrandCard key={b.id} brand={b} index={i} />
          ))}
        </div>
      ) : (
        <p className="text-cream2 text-base py-12 text-center">
          No brands in this category yet.{" "}
          <a href="/brands" className="text-gold hover:underline">
            View all brands →
          </a>
        </p>
      )}
    </>
  );
}

export function BrandsGrid() {
  return (
    <Suspense fallback={null}>
      <BrandsGridInner />
    </Suspense>
  );
}
