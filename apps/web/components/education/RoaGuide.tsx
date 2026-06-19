"use client";

import { useFetch } from "@/lib/useFetch";
import type { ROAListResponse } from "@/lib/reference";

// Full routes-of-administration guide (data from /api/roa).
export function RoaGuide() {
  const { data, loading, error } = useFetch<ROAListResponse>("/api/roa");
  const methods = data?.methods ?? [];

  if (error) {
    return (
      <p className="text-cream2 text-base py-12 text-center">
        Could not load the ROA guide. The data service may be offline.{" "}
        <span className="opacity-60">({error.message})</span>
      </p>
    );
  }

  if (loading) {
    return (
      <div className="flex flex-col gap-4">
        {Array.from({ length: 5 }).map((_, i) => (
          <div
            key={i}
            className="rounded-[4px] h-[180px] animate-pulse"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.2)" }}
          />
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      {methods.map((r, i) => (
        <article
          key={r.slug}
          className={`card-hover reveal reveal-delay-${Math.min(i + 1, 5)} rounded-[4px] p-6 bg-bg2 border border-[rgba(58,122,47,0.28)]`}
          id={r.slug}
        >
          {/* Method header */}
          <div className="flex justify-between items-start flex-wrap gap-3 mb-4">
            <h2 className="font-display font-bold text-cream text-[1.25rem]">
              {r.method}
            </h2>
            <div className="flex flex-wrap gap-2">
              <span className="text-[0.72rem] text-green2 bg-[rgba(58,122,47,0.18)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                Onset: {r.onset}
              </span>
              <span className="text-[0.72rem] text-gold bg-[rgba(200,168,75,0.12)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                Duration: {r.duration}
              </span>
              <span className="text-[0.72rem] text-cream2 bg-[rgba(184,160,128,0.12)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                Bioavail: {r.bioavailability}
              </span>
            </div>
          </div>

          {/* Three columns */}
          <div
            className="grid gap-4 text-[0.86rem]"
            style={{ gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))" }}
          >
            <div>
              <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-green2 mb-[0.3rem]">
                Pros
              </p>
              <ul className="text-cream2 leading-relaxed space-y-1">
                {r.pros.map((p, j) => (
                  <li key={j}>· {p}</li>
                ))}
              </ul>
            </div>
            <div>
              <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-red2 mb-[0.3rem]">
                Cons
              </p>
              <ul className="text-cream2 leading-relaxed space-y-1">
                {r.cons.map((c, j) => (
                  <li key={j}>· {c}</li>
                ))}
              </ul>
            </div>
            <div>
              <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-gold mb-[0.3rem]">
                Best For
              </p>
              <ul className="text-cream2 leading-relaxed space-y-1">
                {r.best_for.map((b, j) => (
                  <li key={j}>· {b}</li>
                ))}
              </ul>
            </div>
          </div>

          {/* Warning note */}
          {r.warning_note && (
            <div
              className="mt-4 p-3 rounded-[3px] text-[0.84rem] text-cream2 leading-relaxed"
              style={{
                background: "rgba(200,168,75,0.07)",
                borderLeft: "3px solid var(--gold)",
              }}
            >
              ⚠️ {r.warning_note}
            </div>
          )}
        </article>
      ))}
    </div>
  );
}
