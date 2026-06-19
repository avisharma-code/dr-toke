"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";
import type { LegalStatus } from "@/lib/reference";

const FILTERS: { key: LegalStatus | "all"; label: string }[] = [
  { key: "all",       label: "All States" },
  { key: "legal",     label: "Legal"      },
  { key: "tolerated", label: "Tolerated"  },
  { key: "grey",      label: "Grey Zone"  },
  { key: "limited",   label: "Limited"    },
];

interface StateFilterProps {
  current: string;
}

export function StateFilter({ current }: StateFilterProps) {
  const router = useRouter();
  const searchParams = useSearchParams();

  const setFilter = useCallback(
    (key: string) => {
      const params = new URLSearchParams(searchParams.toString());
      if (key === "all") {
        params.delete("status");
      } else {
        params.set("status", key);
      }
      router.push(`/states?${params.toString()}`, { scroll: false });
    },
    [router, searchParams]
  );

  return (
    <div className="reveal flex flex-wrap gap-[0.55rem] mb-8">
      {FILTERS.map((f) => {
        const active = current === f.key;
        return (
          <button
            key={f.key}
            onClick={() => setFilter(f.key)}
            className="text-[0.8rem] px-[0.9rem] py-[0.35rem] rounded-[2px] tracking-[0.05em] font-medium transition-all duration-200 cursor-pointer border"
            style={{
              background:  active ? "var(--gold)"            : "transparent",
              color:       active ? "var(--bg)"              : "var(--cream2)",
              borderColor: active ? "var(--gold)"            : "rgba(58,122,47,0.4)",
              fontFamily:  "var(--font-body), sans-serif",
            }}
            aria-pressed={active}
          >
            {f.label}
          </button>
        );
      })}
    </div>
  );
}
