// Renders a brand from live API data (apps/api GET /api/brands).
// - Description is consumer-perspective (stored in the DB), not PR-speak
// - Compliance badges link to the official verification portals
// - Product count + categories come from the live catalog

import Link from "next/link";
import { Tag } from "@/components/ui/Tag";
import type { ApiBrand } from "@/lib/catalog";

interface BrandCardProps {
  brand: ApiBrand;
  index?: number;
}

const COMPLIANCE_LINKS = {
  ayush: { url: "https://ayush.gov.in", tooltip: "Verify this registration at ayush.gov.in" },
  fssai: { url: "https://foscos.fssai.gov.in", tooltip: "Verify this licence at foscos.fssai.gov.in" },
} as const;

export function BrandCard({ brand, index = 0 }: BrandCardProps) {
  const delayClass = `reveal-delay-${Math.min((index % 4) + 1, 5)}`;
  const subtitle = [brand.full_name, brand.city].filter(Boolean).join(" · ");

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
          {subtitle && <p className="text-[0.72rem] text-cream2">{subtitle}</p>}
        </div>

        {/* Compliance badges */}
        <div className="flex gap-1 flex-wrap justify-end flex-shrink-0">
          {brand.ayush && (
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
          {brand.fssai && (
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
          {brand.coa_available && (
            <span title="Certificate of Analysis available on request">
              <Tag variant="muted" className="cursor-default">COA</Tag>
            </span>
          )}
        </div>
      </div>

      {/* Description — consumer voice */}
      {brand.description && (
        <p className="text-[0.86rem] text-cream2 leading-[1.62] flex-grow">{brand.description}</p>
      )}

      {/* Categories (from live catalog) */}
      {(brand.categories.length > 0 || brand.highlight) && (
        <div className="flex flex-wrap gap-[0.3rem] pt-1 items-center">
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
      )}

      {/* Actions */}
      <div className="flex gap-3 items-center pt-1 mt-auto">
        {brand.website_url && (
          <a
            href={brand.website_url}
            target="_blank"
            rel="noopener noreferrer"
            className="text-[0.8rem] text-gold font-medium opacity-70 hover:opacity-100 transition-opacity duration-200"
          >
            Official site →
          </a>
        )}
        {brand.product_count > 0 && (
          <Link
            href={`/products?brand=${encodeURIComponent(brand.slug)}`}
            className="text-[0.78rem] text-cream2 opacity-70 hover:opacity-100 transition-opacity duration-200 ml-auto"
          >
            {brand.product_count} product{brand.product_count === 1 ? "" : "s"} →
          </Link>
        )}
      </div>

      {/* Last verified */}
      {brand.last_verified && (
        <p className="text-[0.65rem] text-cream2 opacity-40 mt-1">Data verified: {brand.last_verified}</p>
      )}
    </article>
  );
}
