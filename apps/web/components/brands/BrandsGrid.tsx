"use client";

import { Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { BrandCard } from "@/components/brands/BrandCard";
import { BrandFilter } from "@/components/brands/BrandFilter";
import { BRANDS } from "@dr-toke/data";
import type { BrandCategory } from "@dr-toke/data";

function BrandsGridInner() {
  const searchParams = useSearchParams();
  const filter = searchParams.get("filter") ?? "all";

  const filtered =
    filter === "all"
      ? BRANDS
      : BRANDS.filter((b) => b.categories.includes(filter as BrandCategory));

  return (
    <>
      <BrandFilter current={filter} />
      {filtered.length > 0 ? (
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
