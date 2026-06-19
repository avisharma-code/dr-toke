"use client";

import { Suspense } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useFetch } from "@/lib/useFetch";
import {
  type ApiProduct,
  categoryStyle,
  formatINR,
  hasSmokable,
  pmgColor,
  prettyExtract,
} from "@/lib/catalog";
import { BuyButton } from "@/components/products/BuyButton";
import { CommentThread } from "@/components/comments/CommentThread";

function ProductDetailInner() {
  const id = useSearchParams().get("id");
  const { data, loading, error } = useFetch<{ product: ApiProduct }>(
    id ? `/api/products/${encodeURIComponent(id)}` : null,
  );

  if (!id) {
    return <p className="text-cream2 py-20 text-center">No product specified.</p>;
  }
  if (loading) {
    return (
      <div className="py-20">
        <div className="h-8 w-1/2 rounded animate-pulse mb-4" style={{ background: "var(--bg2)" }} />
        <div className="h-64 rounded animate-pulse" style={{ background: "var(--bg2)" }} />
      </div>
    );
  }
  if (error || !data) {
    return (
      <p className="text-cream2 py-20 text-center">
        Product not found.{" "}
        <Link href="/products" className="text-gold hover:underline">
          Back to catalog
        </Link>
      </p>
    );
  }

  const p = data.product;
  const pmg = p.best_price_per_mg;
  const pmgC = pmgColor(pmg);
  const cat = categoryStyle(p.category);
  const secondary = p.categories.filter((c) => c !== p.category);

  return (
    <>
      <Link href="/products" className="text-[0.78rem] text-gold hover:underline">
        ← Back to catalog
      </Link>

      <div className="grid gap-8 mt-4" style={{ gridTemplateColumns: "minmax(0,1fr) minmax(0,1.3fr)" }}>
        {/* Image */}
        <div
          className="rounded-[6px] aspect-square flex items-center justify-center overflow-hidden"
          style={{ background: "var(--bg3)", border: "1px solid rgba(58,122,47,0.25)" }}
        >
          {p.image_url ? (
            // eslint-disable-next-line @next/next/no-img-element
            <img src={p.image_url} alt={p.name} className="w-full h-full object-cover" />
          ) : (
            <span className="text-cream2 opacity-50">No image</span>
          )}
        </div>

        {/* Info */}
        <div>
          <div className="flex items-center gap-2 mb-2 flex-wrap">
            <span
              className="text-[0.62rem] px-2 py-[3px] rounded-[2px] font-semibold uppercase tracking-[0.05em]"
              style={{ background: cat.bg, border: `1px solid ${cat.border}`, color: cat.text }}
            >
              {p.category}
            </span>
            {secondary.map((c) => (
              <span key={c} className="text-[0.58rem] px-[6px] py-[2px] rounded-[2px] text-cream2" style={{ border: "1px solid rgba(176,160,128,0.3)" }}>
                {c}
              </span>
            ))}
            {prettyExtract(p.extract_type) && (
              <span className="text-[0.65rem] text-cream2">{prettyExtract(p.extract_type)}</span>
            )}
          </div>

          <h1 className="font-display font-bold text-cream text-[1.9rem] leading-tight mb-1">{p.name}</h1>
          <p className="text-cream2 text-[0.9rem] mb-4">
            by{" "}
            <Link href={`/products?brand=${encodeURIComponent(p.brand.slug)}`} className="text-gold hover:underline">
              {p.brand.name}
            </Link>
            {p.brand.verified ? (
              <span className="ml-2 text-[0.65rem] text-green2">✓ Verified by Dr Toke</span>
            ) : (
              <span className="ml-2 text-[0.65rem]" style={{ color: "var(--gold3)" }}>
                Pending verification
              </span>
            )}
          </p>

          {!p.brand.verified && (
            <p
              className="text-[0.78rem] leading-snug rounded-[3px] px-3 py-2 mb-4"
              style={{ background: "rgba(200,168,75,0.06)", border: "1px solid rgba(200,168,75,0.35)", color: "var(--gold2)" }}
            >
              Compliance not yet confirmed by the Dr Toke editorial team. We show it for
              transparency — make your own informed choice.
            </p>
          )}

          {hasSmokable(p) && (
            <p
              className="text-[0.8rem] leading-snug rounded-[3px] px-3 py-2 mb-4"
              style={{ background: "rgba(200,168,75,0.06)", border: "1px solid rgba(200,168,75,0.4)", color: "var(--gold2)" }}
            >
              ⚠ Smokable hemp products occupy a legal grey zone in India. Ayush-licensed
              extracts are protected; raw flower is not. Know your state laws before purchasing.
            </p>
          )}

          {p.prescription_required && (
            <p
              className="text-[0.82rem] leading-snug rounded-[3px] px-3 py-2 mb-4"
              style={{ background: "rgba(224,122,90,0.1)", border: "1px solid var(--red2)", color: "var(--red2)" }}
            >
              <strong>Rx Required</strong> — available via licensed Ayush practitioners only.
            </p>
          )}

          {/* Price block */}
          <div
            className="rounded-[5px] p-4 mb-4 flex items-end justify-between"
            style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.25)" }}
          >
            <div>
              <div className="text-cream font-bold text-[1.6rem]">{formatINR(p.best_price_inr)}</div>
              <div className="text-[0.7rem] text-cream2">
                {[p.volume_ml ? `${p.volume_ml}ml` : "", p.weight_g ? `${p.weight_g}g` : ""].filter(Boolean).join(" · ")}
                {p.best_listing ? ` · cheapest at ${p.best_listing.source}` : ""}
              </div>
            </div>
            {pmg != null && pmgC ? (
              <div className="text-right">
                <div className="font-bold text-[1.2rem]" style={{ color: pmgC }}>
                  ₹{pmg.toFixed(2)}/mg
                </div>
                <div className="text-[0.6rem] text-cream2">{p.price_per_mg_basis}</div>
              </div>
            ) : (
              <span className="text-[0.7rem] text-cream2 opacity-60">₹/mg not applicable</span>
            )}
          </div>

          {/* Cannabinoid detail */}
          {(p.cannabinoids.cbd_mg || p.cannabinoids.thc_mg) && (
            <div className="flex gap-4 mb-4 text-[0.8rem] text-cream2">
              {p.cannabinoids.cbd_mg ? <span>CBD: {p.cannabinoids.cbd_mg}mg</span> : null}
              {p.cannabinoids.thc_mg ? <span>THC: {p.cannabinoids.thc_mg}mg</span> : null}
              {p.coa_available ? <span className="text-green2">COA available</span> : null}
            </div>
          )}

          {/* Buy + listings */}
          {p.best_listing ? (
            <div className="flex items-center gap-3 mb-3">
              <BuyButton
                listingId={p.best_listing.listing_id}
                sourceUrl={p.best_listing.source_url}
                affiliateUrl={p.best_listing.affiliate_url}
                label={`Buy at ${p.best_listing.source}`}
              />
              <span className="text-[0.7rem] text-cream2">Opens in a new tab. We may earn a commission.</span>
            </div>
          ) : (
            <p className="text-cream2 text-[0.85rem] mb-3">Currently out of stock across tracked sources.</p>
          )}

          {p.other_listings.length > 0 && (
            <div className="mt-2">
              <p className="text-[0.7rem] uppercase tracking-[0.1em] text-cream2 mb-2">Also available at</p>
              <ul className="flex flex-col gap-2">
                {p.other_listings.map((l, i) => (
                  <li
                    key={i}
                    className="flex items-center justify-between text-[0.82rem] rounded-[3px] px-3 py-2"
                    style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.2)" }}
                  >
                    <span className="text-cream2">
                      {l.source} · {formatINR(l.price_inr)} {l.in_stock ? "" : "(out of stock)"}
                    </span>
                    {l.in_stock && (
                      <BuyButton listingId={l.listing_id} sourceUrl={l.source_url} affiliateUrl={l.affiliate_url} label="Buy" />
                    )}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </div>

      <CommentThread targetType="product" targetId={p.id} />
    </>
  );
}

export default function ProductDetailPage() {
  return (
    <main className="max-w-[1100px] mx-auto px-8 py-16">
      <Suspense fallback={<p className="text-cream2 py-20 text-center">Loading…</p>}>
        <ProductDetailInner />
      </Suspense>
    </main>
  );
}
