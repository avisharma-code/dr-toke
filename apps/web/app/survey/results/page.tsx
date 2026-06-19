"use client";

// Aggregate results page — running totals from the API, never individual responses.

import { SURVEY_STEPS } from "@dr-toke/data";
import { useFetch } from "@/lib/useFetch";

interface OptionCount {
  option: string;
  count: number;
}

interface SurveyResults {
  results: Record<string, OptionCount[]>;
  total_responses: number;
}

function stepTotal(counts: OptionCount[]): number {
  return counts.reduce((a, b) => a + b.count, 0);
}

export default function SurveyResultsPage() {
  const { data, loading, error } = useFetch<SurveyResults>("/api/survey/results");

  const hasData = data && data.total_responses > 0;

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
        Aggregate responses from the Dr Toke product survey. These directly shape
        our formulation. Individual responses are never stored.
      </p>

      {loading ? (
        <p className="text-cream2 py-16 text-center opacity-60">Loading results…</p>
      ) : error ? (
        <p className="text-cream2 py-16 text-center opacity-60">
          Could not load results. The data service may be offline.
        </p>
      ) : !hasData ? (
        <div className="text-cream2 text-base py-16 text-center opacity-60">
          <p className="text-4xl mb-4">📊</p>
          <p>No survey responses recorded yet.</p>
          <a href="/survey" className="block mt-4 text-gold hover:underline text-sm">
            Take the survey →
          </a>
        </div>
      ) : (
        <>
          <p className="text-cream2 text-[0.85rem] mb-10">
            {data!.total_responses} total response{data!.total_responses === 1 ? "" : "s"}
          </p>
          <div className="flex flex-col gap-12">
            {SURVEY_STEPS.map((step) => {
              const counts = data!.results[step.key] ?? [];
              const total = stepTotal(counts);

              return (
                <section key={step.key}>
                  <h2 className="font-display font-bold text-cream text-[1.2rem] mb-4">
                    {step.question}
                  </h2>
                  <div className="flex flex-col gap-3">
                    {counts.map((c) => {
                      const pct = total > 0 ? Math.round((c.count / total) * 100) : 0;
                      return (
                        <div key={c.option}>
                          <div className="flex justify-between items-center mb-1">
                            <span className="text-[0.86rem] text-cream2">{c.option}</span>
                            <span className="text-[0.78rem] text-gold font-semibold">
                              {pct}%{c.count > 0 ? ` (${c.count})` : ""}
                            </span>
                          </div>
                          <div className="h-[6px] rounded-full bg-[rgba(58,122,47,0.2)]">
                            <div
                              className="h-full rounded-full transition-all duration-700"
                              style={{
                                width: `${pct}%`,
                                background:
                                  pct > 40 ? "var(--gold)" : pct > 20 ? "var(--green2)" : "var(--green3)",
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
        </>
      )}
    </main>
  );
}
