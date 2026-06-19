"use client";

import { useFetch } from "@/lib/useFetch";
import type { StateListResponse } from "@/lib/reference";

// Homepage teaser: the first few "legal" states from the live guide.
export function StatesTeaser({ count = 3 }: { count?: number }) {
  const { data, loading, error } = useFetch<StateListResponse>("/api/states");
  const states = (data?.states ?? [])
    .filter((s) => s.status === "legal")
    .slice(0, count);

  if (error) return null; // homepage degrades gracefully

  if (loading) {
    return (
      <div
        className="grid gap-[1.1rem] mb-8"
        style={{ gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))" }}
      >
        {Array.from({ length: count }).map((_, i) => (
          <div
            key={i}
            className="rounded-[4px] h-[150px] animate-pulse"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.2)" }}
          />
        ))}
      </div>
    );
  }

  return (
    <div
      className="grid gap-[1.1rem] mb-8"
      style={{ gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))" }}
    >
      {states.map((s, i) => (
        <div
          key={s.slug}
          className={`reveal reveal-delay-${i + 1} rounded-[4px] p-6 bg-bg2 border border-[rgba(58,122,47,0.45)]`}
        >
          <div className="flex items-center gap-[0.6rem] mb-2">
            <div className="dot-pulse w-[9px] h-[9px] rounded-full bg-green2 flex-shrink-0" />
            <h3 className="font-display font-bold text-[1.15rem] text-cream">
              {s.name}
            </h3>
          </div>
          <p className="text-[0.84rem] text-cream2 leading-relaxed line-clamp-3">
            {s.detail}
          </p>
        </div>
      ))}
    </div>
  );
}
