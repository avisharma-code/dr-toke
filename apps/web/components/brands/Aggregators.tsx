"use client";

import { useFetch } from "@/lib/useFetch";
import type { AggregatorListResponse } from "@/lib/reference";

// Live marketplace aggregators (data from /api/aggregators). Dead or disabled
// marketplaces drop off automatically — the API withholds broken/inactive ones.
// Brand/product counts are the live values derived from our own catalogue where
// we scrape the source, otherwise a curated label.
export function Aggregators({ cardBg = "bg2" }: { cardBg?: "bg2" | "bg3" }) {
  const { data, loading, error } = useFetch<AggregatorListResponse>(
    "/api/aggregators",
  );
  const aggregators = data?.aggregators ?? [];

  if (error) return null; // degrade gracefully — section just stays empty

  if (loading) {
    return (
      <div
        className="grid gap-4"
        style={{ gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))" }}
      >
        {Array.from({ length: 3 }).map((_, i) => (
          <div
            key={i}
            className="rounded-[4px] h-[110px] animate-pulse"
            style={{ background: `var(--${cardBg})`, border: "1px solid rgba(58,122,47,0.2)" }}
          />
        ))}
      </div>
    );
  }

  if (aggregators.length === 0) return null;

  return (
    <div
      className="grid gap-4"
      style={{ gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))" }}
    >
      {aggregators.map((a, i) => {
        const meta = [
          a.brand_count ? `${a.brand_count} brands` : null,
          a.product_count ? `${a.product_count} products` : null,
        ]
          .filter(Boolean)
          .join(" · ");
        return (
          <a
            key={a.slug}
            href={a.url}
            target="_blank"
            rel="noopener noreferrer"
            className={`card-hover reveal reveal-delay-${Math.min(i + 1, 5)} rounded-[4px] p-5 border border-[rgba(58,122,47,0.28)] block`}
            style={{ background: `var(--${cardBg})` }}
          >
            <h3 className="font-display font-bold text-cream text-[1.1rem] mb-1">
              {a.name} ↗
            </h3>
            {meta && (
              <p className="text-[0.68rem] tracking-[0.08em] uppercase text-gold mb-1">
                {meta}
              </p>
            )}
            <p className="text-[0.82rem] text-cream2 leading-relaxed">
              {a.description}
            </p>
          </a>
        );
      })}
    </div>
  );
}
