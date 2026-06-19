"use client";

import Link from "next/link";
import {
  type ApiProduct,
  categoryStyle,
  formatINR,
  hasSmokable,
  pmgColor,
  prettyExtract,
} from "@/lib/catalog";

function CategoryBadge({ cat, primary }: { cat: string; primary?: boolean }) {
  const s = categoryStyle(cat);
  return (
    <span
      className={`rounded-[2px] tracking-[0.05em] ${primary ? "text-[0.62rem] px-2 py-[3px] font-semibold uppercase" : "text-[0.58rem] px-[6px] py-[2px]"}`}
      style={{
        background: primary ? s.bg : "transparent",
        border: `1px solid ${primary ? s.border : "rgba(176,160,128,0.3)"}`,
        color: primary ? s.text : "var(--cream2)",
      }}
    >
      {cat}
    </span>
  );
}

export function ProductCard({ p, index }: { p: ApiProduct; index: number }) {
  const secondary = p.categories.filter((c) => c !== p.category).slice(0, 2);
  const pmg = p.best_price_per_mg;
  const pmgC = pmgColor(pmg);
  const cbdPmg = p.cbd_price_per_mg;
  const thcPmg = p.thc_price_per_mg;
  const size = [
    p.cannabinoids.concentration_type !== "hemp_seed" && p.cannabinoids.cbd_mg
      ? `${p.cannabinoids.cbd_mg}mg`
      : "",
    p.volume_ml ? `${p.volume_ml}ml` : p.weight_g ? `${p.weight_g}g` : "",
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <Link
      href={`/product?id=${encodeURIComponent(p.id)}`}
      className={`card-hover reveal reveal-delay-${Math.min((index % 5) + 1, 5)} rounded-[5px] overflow-hidden flex flex-col`}
      style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.25)" }}
    >
      {/* Image */}
      <div
        className="relative aspect-[4/3] flex items-center justify-center"
        style={{ background: "var(--bg3)" }}
      >
        {p.image_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={p.image_url}
            alt={p.name}
            loading="lazy"
            className="w-full h-full object-cover"
          />
        ) : (
          <span className="text-cream2 text-[0.7rem] opacity-50">No image</span>
        )}
        {!p.in_stock && (
          <span
            className="absolute top-2 right-2 text-[0.6rem] px-2 py-[2px] rounded-[2px]"
            style={{ background: "rgba(8,15,8,0.85)", color: "var(--red2)", border: "1px solid var(--red2)" }}
          >
            Out of stock
          </span>
        )}
      </div>

      <div className="p-4 flex flex-col gap-2 flex-1">
        <div className="flex items-start justify-between gap-2">
          <span className="text-[0.7rem] text-cream2">{p.brand.name}</span>
          {p.brand.verified ? (
            <span className="text-[0.58rem] text-green2" title="Brand verified by Dr Toke">
              ✓ Verified
            </span>
          ) : (
            <span className="text-[0.58rem]" style={{ color: "var(--gold3)" }} title="Compliance not yet confirmed">
              Pending
            </span>
          )}
        </div>

        <h3 className="font-display font-bold text-cream text-[1.05rem] leading-tight line-clamp-2">
          {p.name}
        </h3>

        <div className="flex flex-wrap gap-1 items-center">
          <CategoryBadge cat={p.category} primary />
          {secondary.map((c) => (
            <CategoryBadge key={c} cat={c} />
          ))}
          {prettyExtract(p.extract_type) && (
            <span className="text-[0.58rem] text-cream2">{prettyExtract(p.extract_type)}</span>
          )}
        </div>

        {p.prescription_required && (
          <span
            className="self-start text-[0.6rem] px-2 py-[2px] rounded-[2px]"
            style={{ background: "rgba(224,122,90,0.12)", border: "1px solid var(--red2)", color: "var(--red2)" }}
          >
            Rx Required
          </span>
        )}

        {hasSmokable(p) && (
          <p
            className="text-[0.62rem] leading-snug rounded-[3px] px-2 py-1"
            style={{ background: "rgba(200,168,75,0.06)", border: "1px solid rgba(200,168,75,0.4)", color: "var(--gold2)" }}
          >
            ⚠ Smokable — legal grey zone. Know your state laws.
          </p>
        )}

        <div className="mt-auto pt-2 flex items-end justify-between">
          <div>
            <div className="text-cream font-semibold text-[1.05rem]">{formatINR(p.best_price_inr)}</div>
            {size && <div className="text-[0.65rem] text-cream2">{size}</div>}
          </div>
          {cbdPmg != null && thcPmg != null ? (
            // Full-spectrum / vijaya: show both bases, never one ambiguous number.
            <div className="text-right leading-tight">
              <div className="font-bold text-[0.9rem]" style={{ color: pmgColor(cbdPmg) ?? "var(--cream2)" }}>
                ₹{cbdPmg.toFixed(2)}/mg <span className="text-[0.58rem] font-normal text-cream2">CBD</span>
              </div>
              <div className="font-bold text-[0.9rem]" style={{ color: pmgColor(thcPmg) ?? "var(--cream2)" }}>
                ₹{thcPmg.toFixed(2)}/mg <span className="text-[0.58rem] font-normal text-cream2">THC</span>
              </div>
            </div>
          ) : pmg != null && pmgC ? (
            <div className="text-right">
              <div className="font-bold text-[0.95rem]" style={{ color: pmgC }}>
                ₹{pmg.toFixed(2)}/mg
              </div>
              <div className="text-[0.58rem] text-cream2">{p.price_per_mg_basis}</div>
            </div>
          ) : (
            <span className="text-[0.6rem] text-cream2 opacity-60" title="₹/mg not applicable for this product type">
              ₹/mg n/a
            </span>
          )}
        </div>
      </div>
    </Link>
  );
}
