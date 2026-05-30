"use client";

// PHILOSOPHY.md §4.6:
// Aggregate results page — builds trust, makes users feel heard
// Shows running totals, never individual responses

import { useEffect, useState } from "react";
import { SURVEY_STEPS } from "@dr-toke/data";

type Aggregates = Record<string, Record<string, number>>;

function getTotal(counts: Record<string, number>): number {
  return Object.values(counts).reduce((a, b) => a + b, 0);
}

export default function SurveyResultsPage() {
  const [data, setData] = useState<Aggregates | null>(null);

  useEffect(() => {
    try {
      const stored = localStorage.getItem("dt_survey_agg");
      if (stored) setData(JSON.parse(stored) as Aggregates);
    } catch {
      // localStorage unavailable
    }
  }, []);

  const hasData = data && Object.keys(data).length > 0;

  return (
    <main className="max-w-[900px] mx-auto px-8 py-20">
      <p className="text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        Community Data
      </p>
      <h1
        className="font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Survey Results
      </h1>
      <p className="text-cream2 text-base max-w-[580px] leading-[1.7] mb-12">
        Aggregate responses from the Dr Toke product survey. These directly
        shape our formulation. Individual responses are never stored.
      </p>

      {!hasData ? (
        <div className="text-cream2 text-base py-16 text-center opacity-60">
          <p className="text-4xl mb-4">📊</p>
          <p>No survey responses recorded on this device yet.</p>
          <a href="/survey" className="block mt-4 text-gold hover:underline text-sm">
            Take the survey →
          </a>
        </div>
      ) : (
        <div className="flex flex-col gap-12">
          {SURVEY_STEPS.map((step) => {
            const counts = data?.[step.key] ?? {};
            const total = getTotal(counts);

            return (
              <section key={step.key}>
                <h2 className="font-display font-bold text-cream text-[1.2rem] mb-4">
                  {step.question}
                </h2>
                <p className="text-cream2 text-[0.78rem] mb-4 opacity-60">
                  {total} response{total !== 1 ? "s" : ""}
                </p>
                <div className="flex flex-col gap-3">
                  {step.options.map((opt) => {
                    const count = counts[opt] ?? 0;
                    const pct = total > 0 ? Math.round((count / total) * 100) : 0;
                    return (
                      <div key={opt}>
                        <div className="flex justify-between items-center mb-1">
                          <span className="text-[0.86rem] text-cream2">{opt}</span>
                          <span className="text-[0.78rem] text-gold font-semibold">
                            {pct}%{count > 0 ? ` (${count})` : ""}
                          </span>
                        </div>
                        <div className="h-[6px] rounded-full bg-[rgba(58,122,47,0.2)]">
                          <div
                            className="h-full rounded-full transition-all duration-700"
                            style={{
                              width: `${pct}%`,
                              background:
                                pct > 40
                                  ? "var(--gold)"
                                  : pct > 20
                                  ? "var(--green2)"
                                  : "var(--green3)",
                            }}
                          />
                        </div>
                      </div>
                    );
                  })}
                </div>
              </section>
            );
          })}
        </div>
      )}
    </main>
  );
}
