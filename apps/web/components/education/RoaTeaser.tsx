"use client";

import { useFetch } from "@/lib/useFetch";
import type { ROAListResponse } from "@/lib/reference";

// Compact homepage teaser for routes of administration (data from /api/roa).
export function RoaTeaser() {
  const { data, loading, error } = useFetch<ROAListResponse>("/api/roa");
  const methods = data?.methods ?? [];

  if (error) return null; // homepage degrades gracefully

  if (loading) {
    return (
      <div
        className="grid gap-4 mb-8"
        style={{ gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))" }}
      >
        {Array.from({ length: 5 }).map((_, i) => (
          <div
            key={i}
            className="rounded-[4px] h-[140px] animate-pulse"
            style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.2)" }}
          />
        ))}
      </div>
    );
  }

  return (
    <div
      className="grid gap-4 mb-8"
      style={{ gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))" }}
    >
      {methods.map((r, i) => (
        <div
          key={r.slug}
          className={`reveal reveal-delay-${Math.min(i + 1, 5)} card-hover rounded-[4px] p-5 border border-[rgba(58,122,47,0.28)] bg-bg`}
        >
          <h3 className="font-display font-bold text-cream text-[1.1rem] mb-2">
            {r.method}
          </h3>
          <div className="flex flex-wrap gap-2 mb-3">
            <span className="text-[0.7rem] text-green2 bg-[rgba(58,122,47,0.18)] px-2 py-[0.15rem] rounded-[2px]">
              {r.onset}
            </span>
            <span className="text-[0.7rem] text-gold bg-[rgba(200,168,75,0.12)] px-2 py-[0.15rem] rounded-[2px]">
              {r.duration}
            </span>
          </div>
          <p className="text-[0.82rem] text-cream2 leading-relaxed line-clamp-2">
            {r.best_for[0]}
          </p>
        </div>
      ))}
    </div>
  );
}
