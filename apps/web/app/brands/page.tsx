import type { Metadata } from "next";
import { AGGREGATORS } from "@dr-toke/data";
import { BrandsGrid } from "@/components/brands/BrandsGrid";

export const metadata: Metadata = {
  title: "Verified Brand Directory",
  description:
    "Ayush-registered and FSSAI-compliant hemp and cannabis brands in India. Verified, updated, consumer-perspective reviews.",
};

export default function BrandsPage() {
  return (
    <main className="max-w-[1200px] mx-auto px-8 py-20">
      <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        Trusted Sources
      </p>
      <h1
        className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Verified Brand Directory
      </h1>
      <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
        Every listing carries verifiable Ayush registration and/or FSSAI
        compliance. No grey-market products. Descriptions written from consumer
        perspective, not PR copy.
      </p>

      <BrandsGrid />

      {/* Aggregators */}
      <div className="mt-12 pt-8 border-t border-[rgba(58,122,47,0.2)]">
        <p className="reveal text-[0.68rem] tracking-[0.18em] uppercase text-gold font-semibold mb-4">
          Shop Across Platforms
        </p>
        <div
          className="grid gap-4"
          style={{ gridTemplateColumns: "repeat(auto-fit, minmax(240px, 1fr))" }}
        >
          {AGGREGATORS.map((a, i) => (
            <a
              key={a.name}
              href={a.url}
              target="_blank"
              rel="noopener noreferrer"
              className={`card-hover reveal reveal-delay-${i + 1} rounded-[4px] p-5 bg-bg2 border border-[rgba(58,122,47,0.28)] block`}
            >
              <h3 className="font-display font-bold text-cream text-[1.1rem] mb-1">
                {a.name} ↗
              </h3>
              <p className="text-[0.82rem] text-cream2 leading-relaxed">
                {a.description}
              </p>
            </a>
          ))}
        </div>
      </div>
    </main>
  );
}
