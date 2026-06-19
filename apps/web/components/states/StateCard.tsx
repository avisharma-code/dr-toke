// Live state legal-guide card (data from /api/states).
// - Grey zones explained honestly, not papered over
// - last_verified dates are critical — laws change. A `stale` row (overdue for
//   re-verification) is flagged so users know the data may have drifted.
// - A broken excise link is withheld by the API, so we simply don't render it.

import { Tag } from "@/components/ui/Tag";
import type { ApiState } from "@/lib/reference";

interface StateCardProps {
  state: ApiState;
  index?: number;
  /** Overrides state.featured: true = this is the user's chosen region. */
  isMine?: boolean;
  /** When provided, renders a "Set as my region" control (privacy-safe — the
   *  choice lives in localStorage; we never ask for geolocation). */
  onSetMine?: () => void;
}

const STATUS_CONFIG = {
  legal: { dot: "#5aaa4a", tagVariant: "green" as const, label: "Legal" },
  tolerated: { dot: "#e0c878", tagVariant: "gold" as const, label: "Tolerated" },
  grey: { dot: "#c8a84b", tagVariant: "gold" as const, label: "Grey Zone" },
  limited: { dot: "#b0a080", tagVariant: "muted" as const, label: "Limited" },
  illegal: { dot: "#e07a5a", tagVariant: "red" as const, label: "Illegal" },
} as const;

const NON_NUMERIC_SHOPS = ["Festival only", "Pilot", "Traditional", "Limited"];

export function StateCard({ state, index = 0, isMine, onSetMine }: StateCardProps) {
  const config = STATUS_CONFIG[state.status];
  const delayClass = `reveal-delay-${Math.min((index % 4) + 1, 5)}`;
  const borderColor =
    state.status === "legal" ? "rgba(58,122,47,0.45)" : "rgba(200,168,75,0.28)";
  const showBadge = isMine ?? state.featured;

  return (
    <article
      className={`reveal ${delayClass} rounded-[4px] p-6 bg-bg2 relative overflow-hidden`}
      style={{ border: `1px solid ${borderColor}` }}
    >
      {/* "Your Region" badge — the user's chosen state (or the default pin) */}
      {showBadge && (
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
        {state.bhang_shops !== "0"
          ? `🏪 ${state.bhang_shops} licensed ${
              NON_NUMERIC_SHOPS.includes(state.bhang_shops)
                ? ""
                : state.bhang_shops === "1"
                ? "shop"
                : "shops"
            }`
          : "🚫 No licensed retail"}
      </p>

      {/* Excise link — only present when the API verified it resolves */}
      {state.excise_url && (
        <a
          href={state.excise_url}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-[0.7rem] text-cream2 opacity-50 hover:opacity-80 transition-opacity duration-200 mt-2"
        >
          State excise portal ↗
        </a>
      )}

      {/* Set as my region — localStorage only, never geolocation */}
      {onSetMine && !showBadge && (
        <button
          onClick={onSetMine}
          className="block text-[0.68rem] text-gold opacity-70 hover:opacity-100 transition-opacity duration-200 mt-2 cursor-pointer"
        >
          📍 Set as my region
        </button>
      )}

      {/* Verification freshness — stale rows are flagged honestly */}
      <p className="text-[0.65rem] mt-2 flex items-center gap-[0.35rem]">
        <span className="text-cream2 opacity-40">
          Verified: {state.last_verified}
        </span>
        {state.stale && (
          <span
            className="text-[0.58rem] tracking-[0.06em] uppercase px-[0.4rem] py-[0.1rem] rounded-[2px]"
            style={{ background: "rgba(224,122,90,0.14)", color: "var(--red2)" }}
            title="This entry is overdue for re-verification — laws may have changed since it was last checked."
          >
            Re-verifying
          </span>
        )}
      </p>
    </article>
  );
}
