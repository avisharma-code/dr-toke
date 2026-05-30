"use client";

import { Suspense } from "react";
import { useSearchParams } from "next/navigation";
import { StateCard } from "@/components/states/StateCard";
import { StateFilter } from "@/components/states/StateFilter";
import { STATES } from "@dr-toke/data";
import type { LegalStatus } from "@dr-toke/data";

function StatesGridInner() {
  const searchParams = useSearchParams();
  const status = searchParams.get("status") ?? "all";

  const featured = STATES.filter((s) => s.featured);
  const rest = STATES.filter((s) => !s.featured);
  const ordered = [...featured, ...rest];

  const filtered =
    status === "all"
      ? ordered
      : ordered.filter((s) => s.status === (status as LegalStatus));

  return (
    <>
      <StateFilter current={status} />
      {filtered.length > 0 ? (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {filtered.map((s, i) => (
            <StateCard key={s.slug} state={s} index={i} />
          ))}
        </div>
      ) : (
        <p className="text-cream2 text-base py-12 text-center">
          No states match this filter.{" "}
          <a href="/states" className="text-gold hover:underline">
            View all states →
          </a>
        </p>
      )}
    </>
  );
}

export function StatesGrid() {
  return (
    <Suspense fallback={null}>
      <StatesGridInner />
    </Suspense>
  );
}
