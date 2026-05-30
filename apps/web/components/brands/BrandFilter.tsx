"use client";

// PHILOSOPHY.md §4.2 — filter state persists in URL for sharability

import { useRouter, useSearchParams } from "next/navigation";
import { useCallback } from "react";
import type { BrandCategory } from "@dr-toke/data";

const FILTERS: { key: BrandCategory | "all"; label: string }[] = [
  { key: "all",       label: "All"        },
  { key: "oils",      label: "Oils"       },
  { key: "edibles",   label: "Edibles"    },
  { key: "topicals",  label: "Topicals"   },
  { key: "nutrition", label: "Nutrition"  },
  { key: "vijaya",    label: "Vijaya Rx"  },
  { key: "skincare",  label: "Skincare"   },
  { key: "seeds",     label: "Seeds"      },
  { key: "pet",       label: "Pet"        },
];

interface BrandFilterProps {
  current: string;
}

export function BrandFilter({ current }: BrandFilterProps) {
  const router = useRouter();
  const searchParams = useSearchParams();

  const setFilter = useCallback(
    (key: string) => {
      const params = new URLSearchParams(searchParams.toString());
      if (key === "all") {
        params.delete("filter");
      } else {
        params.set("filter", key);
      }
      router.push(`/brands?${params.toString()}`, { scroll: false });
    },
    [router, searchParams]
  );

  return (
    <div className="reveal flex flex-wrap gap-[0.55rem] mb-8">
      {FILTERS.map((f) => {
        const active = current === f.key || (f.key === "all" && current === "all");
        return (
          <button
            key={f.key}
            onClick={() => setFilter(f.key)}
            className="text-[0.8rem] px-[0.9rem] py-[0.35rem] rounded-[2px] tracking-[0.05em] font-medium transition-all duration-200 cursor-pointer border"
            style={{
              background:    active ? "var(--gold)"              : "transparent",
              color:         active ? "var(--bg)"                : "var(--cream2)",
              borderColor:   active ? "var(--gold)"              : "rgba(58,122,47,0.4)",
              fontFamily:    "var(--font-body), sans-serif",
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
