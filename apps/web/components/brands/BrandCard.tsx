// PHILOSOPHY.md §4.2:
// - Description is consumer-perspective, not PR-speak
// - lastVerified date is non-negotiable
// - Compliance badges link to verification portals
// - Affiliate links are labeled but not foregrounded

import { Tag } from "@/components/ui/Tag";
import type { Brand } from "@dr-toke/data";
import { FEATURES } from "@/lib/config";

interface BrandCardProps {
  brand: Brand;
  index?: number;
}

const COMPLIANCE_LINKS = {
  ayush: {
    url: "https://ayush.gov.in",
    tooltip: "Verify this registration at ayush.gov.in",
  },
  fssai: {
    url: "https://foscos.fssai.gov.in",
    tooltip: "Verify this licence at foscos.fssai.gov.in",
  },
} as const;

export function BrandCard({ brand, index = 0 }: BrandCardProps) {
  const delayClass = `reveal-delay-${Math.min((index % 4) + 1, 5)}`;

  return (
    <article
      className={`card-hover reveal ${delayClass} flex flex-col gap-[0.55rem] rounded-[4px] p-6 bg-bg2 border border-[rgba(58,122,47,0.28)]`}
    >
      {/* Header row */}
      <div className="flex justify-between items-start gap-2">
        <div>
          <h3 className="font-display font-bold text-[1.25rem] text-cream leading-tight">
            {brand.name}
          </h3>
          <p className="text-[0.72rem] text-cream2">
            {brand.fullName} · Est. {brand.founded} · {brand.city}
          </p>
        </div>

        {/* Compliance badges */}
        <div className="flex gap-1 flex-wrap justify-end flex-shrink-0">
          {brand.compliance.ayush && (
            <a
              href={COMPLIANCE_LINKS.ayush.url}
              target="_blank"
              rel="noopener noreferrer"
              title={COMPLIANCE_LINKS.ayush.tooltip}
              className="cursor-help"
            >
              <Tag variant="green">Ayush ↗</Tag>
            </a>
          )}
          {brand.compliance.fssai && (
            <a
              href={COMPLIANCE_LINKS.fssai.url}
              target="_blank"
              rel="noopener noreferrer"
              title={COMPLIANCE_LINKS.fssai.tooltip}
              className="cursor-help"
            >
              <Tag variant="gold">FSSAI ↗</Tag>
            </a>
          )}
          {brand.coaAvailable && (
            <span title="Certificate of Analysis available on request">
              <Tag variant="muted" className="cursor-default">COA</Tag>
            </span>
          )}
        </div>
      </div>

      {/* Description — consumer voice, not PR */}
      <p className="text-[0.86rem] text-cream2 leading-[1.62] flex-grow">
        {brand.description}
      </p>

      {/* Categories */}
      <div className="flex flex-wrap gap-[0.3rem] pt-1">
        {brand.categories.map((c) => (
          <Tag key={c} variant="green">
            {c}
          </Tag>
        ))}
        {brand.highlight && (
          <span className="text-[0.68rem] text-gold font-semibold ml-auto self-end flex-shrink-0">
            ✦ {brand.highlight}
          </span>
        )}
      </div>

      {/* Actions */}
      <div className="flex gap-3 items-center pt-1 mt-auto">
        <a
          href={brand.url}
          target="_blank"
          rel="noopener noreferrer"
          className="text-[0.8rem] text-gold font-medium opacity-70 hover:opacity-100 transition-opacity duration-200"
        >
          Official site →
        </a>

        {/* Affiliate link — clearnet only, labeled per PHILOSOPHY.md §3.7 */}
        {FEATURES.affiliateLinks && brand.affiliateUrl && (
          <a
            href={brand.affiliateUrl}
            target="_blank"
            rel="noopener noreferrer sponsored"
            className="text-[0.72rem] text-cream2 opacity-60 hover:opacity-90 transition-opacity duration-200 ml-auto"
            title="Affiliate link — we earn a small commission"
          >
            ₹ Buy (affiliate)
          </a>
        )}
      </div>

      {/* Last verified — PHILOSOPHY.md §4.2 */}
      <p className="text-[0.65rem] text-cream2 opacity-40 mt-1">
        Data verified: {brand.lastVerified}
      </p>
    </article>
  );
}
