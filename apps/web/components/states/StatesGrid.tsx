"use client";

import { Suspense, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "next/navigation";
import { StateCard } from "@/components/states/StateCard";
import { StateFilter } from "@/components/states/StateFilter";
import { useFetch } from "@/lib/useFetch";
import type { StateListResponse, LegalStatus } from "@/lib/reference";

// We never ask for geolocation (it's disabled by our own Permissions-Policy).
// Instead: a search bar to find your state fast, and a remembered "my region"
// choice in localStorage that pins your state to the top.
const MY_STATE_KEY = "dt_state";

function StatesGridInner() {
  const searchParams = useSearchParams();
  const status = searchParams.get("status") ?? "all";

  const { data, loading, error } = useFetch<StateListResponse>("/api/states");
  const states = useMemo(() => data?.states ?? [], [data]);

  const [search, setSearch] = useState("");
  const [myState, setMyState] = useState<string | null>(null);
  useEffect(() => {
    setMyState(localStorage.getItem(MY_STATE_KEY));
  }, []);

  function chooseState(slug: string) {
    localStorage.setItem(MY_STATE_KEY, slug);
    setMyState(slug);
  }

  const ordered = useMemo(() => {
    if (!myState) return states;
    const mine = states.filter((s) => s.slug === myState);
    return [...mine, ...states.filter((s) => s.slug !== myState)];
  }, [states, myState]);

  const q = search.trim().toLowerCase();
  const filtered = ordered.filter((s) => {
    if (status !== "all" && s.status !== (status as LegalStatus)) return false;
    if (q && !s.name.toLowerCase().includes(q)) return false;
    return true;
  });

  return (
    <>
      {/* Find-your-state bar — shown prominently when no region is set */}
      <div className="reveal flex flex-wrap items-center gap-3 mb-5">
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder={myState ? "Search states…" : "Find your state…"}
          className="text-[0.85rem] px-4 py-[0.5rem] rounded-[3px] w-[260px]"
          style={{
            background: "var(--bg2)",
            border: `1px solid ${myState ? "rgba(58,122,47,0.4)" : "var(--gold)"}`,
            color: "var(--cream)",
          }}
          aria-label="Search states"
        />
        {!myState && (
          <span className="text-[0.78rem] text-cream2">
            Find your state and tap “📍 Set as my region” — we remember it on
            this device only, no location access.
          </span>
        )}
        {myState && (
          <button
            onClick={() => {
              localStorage.removeItem(MY_STATE_KEY);
              setMyState(null);
            }}
            className="text-[0.72rem] text-cream2 opacity-60 hover:opacity-100 cursor-pointer"
          >
            clear my region ✕
          </button>
        )}
      </div>

      <StateFilter current={status} />

      {error ? (
        <p className="text-cream2 text-base py-12 text-center">
          Could not load the legal guide. The data service may be offline.{" "}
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
              className="rounded-[4px] h-[200px] animate-pulse"
              style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.15)" }}
            />
          ))}
        </div>
      ) : filtered.length > 0 ? (
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {filtered.map((s, i) => (
            <StateCard
              key={s.slug}
              state={s}
              index={i}
              isMine={myState ? s.slug === myState : undefined}
              onSetMine={() => chooseState(s.slug)}
            />
          ))}
        </div>
      ) : (
        <p className="text-cream2 text-base py-12 text-center">
          No states match.{" "}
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
