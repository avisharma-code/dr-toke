// PHILOSOPHY.md §4.3:
// - Grey zones explained honestly, not papered over
// - lastVerified dates are critical — laws change
// - Status colors carry semantic meaning throughout the site

import { Tag } from "@/components/ui/Tag";
import type { StateInfo } from "@dr-toke/data";

interface StateCardProps {
  state: StateInfo;
  index?: number;
}

const STATUS_CONFIG = {
  legal: {
    dot:     "#5aaa4a",
    tagVariant: "green" as const,
    label:   "Legal",
  },
  tolerated: {
    dot:     "#e0c878",
    tagVariant: "gold" as const,
    label:   "Tolerated",
  },
  grey: {
    dot:     "#c8a84b",
    tagVariant: "gold" as const,
    label:   "Grey Zone",
  },
  limited: {
    dot:     "#b0a080",
    tagVariant: "muted" as const,
    label:   "Limited",
  },
  illegal: {
    dot:     "#e07a5a",
    tagVariant: "red" as const,
    label:   "Illegal",
  },
} as const;

export function StateCard({ state, index = 0 }: StateCardProps) {
  const config = STATUS_CONFIG[state.status];
  const delayClass = `reveal-delay-${Math.min((index % 4) + 1, 5)}`;
  const borderColor =
    state.status === "legal"
      ? "rgba(58,122,47,0.45)"
      : "rgba(200,168,75,0.28)";

  return (
    <article
      className={`reveal ${delayClass} rounded-[4px] p-6 bg-bg2 relative overflow-hidden`}
      style={{ border: `1px solid ${borderColor}` }}
    >
      {/* Delhi NCR featured badge — PHILOSOPHY.md §4.3 */}
      {state.featured && (
        <div
          className="absolute top-0 right-0 text-bg text-[0.58rem] tracking-[0.1em] uppercase font-bold px-[0.6rem] py-[0.2rem] rounded-bl-[4px]"
          style={{ background: "var(--gold)" }}
        >
          Your Region
        </div>
      )}

      {/* Status row */}
      <div className="flex items-center gap-[0.6rem] mb-3">
        <div
          className="dot-pulse w-[9px] h-[9px] rounded-full flex-shrink-0"
          style={{ background: config.dot, color: config.dot }}
          aria-hidden="true"
        />
        <h3 className="font-display font-bold text-[1.2rem] text-cream">
          {state.name}
        </h3>
        <Tag variant={config.tagVariant}>{config.label}</Tag>
      </div>

      {/* Detail — honest about grey zones */}
      <p className="text-[0.86rem] text-cream2 leading-[1.62] mb-3">
        {state.detail}
      </p>

      {/* Additional notes if present */}
      {state.notes && (
        <p className="text-[0.78rem] text-cream2 italic opacity-80 mb-3">
          {state.notes}
        </p>
      )}

      {/* Shop count */}
      <p className="text-[0.78rem] text-gold">
        {state.bhangShops !== "0"
          ? `🏪 ${state.bhangShops} licensed ${
              ["Festival only", "Pilot", "Traditional", "Limited"].includes(
                state.bhangShops
              )
                ? ""
                : state.bhangShops === "1"
                ? "shop"
                : "shops"
            }`
          : "🚫 No licensed retail"}
      </p>

      {/* Excise link — PHILOSOPHY.md §4.3 */}
      {state.exciseUrl && (
        <a
          href={state.exciseUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-[0.7rem] text-cream2 opacity-50 hover:opacity-80 transition-opacity duration-200 mt-2"
        >
          State excise portal ↗
        </a>
      )}

      {/* Last verified */}
      <p className="text-[0.65rem] text-cream2 opacity-40 mt-2">
        Verified: {state.lastVerified}
      </p>
    </article>
  );
}
