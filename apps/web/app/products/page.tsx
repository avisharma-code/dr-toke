import type { Metadata } from "next";
import Link from "next/link";
import { CatalogGrid } from "@/components/products/CatalogGrid";

export const metadata: Metadata = {
  title: "Product Catalog",
  description:
    "Every verified hemp and cannabinoid product in India, aggregated and compared by ₹/mg. Tinctures, edibles, topicals, extracts, and more — with honest compliance labelling.",
};

export default function ProductsPage() {
  return (
    <main className="max-w-[1200px] mx-auto px-8 py-20">
      <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        The Catalog
      </p>
      <h1
        className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Every Verified Product, Compared
      </h1>
      <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[640px] leading-[1.7] mb-4">
        Aggregated from across India&apos;s licensed cannabinoid market and ranked
        by value (₹ per mg of active cannabinoid). We label compliance honestly —
        verified brands, pending brands, and prescription-only products are all
        marked clearly.
      </p>
      <p className="reveal reveal-delay-2 text-cream2 text-[0.82rem] max-w-[640px] mb-10 opacity-80">
        New to cannabinoids? Read the{" "}
        <Link href="/education/roa" className="text-gold hover:underline">
          Routes of Administration guide
        </Link>{" "}
        before buying — how you take it matters as much as what you take.
      </p>

      <CatalogGrid />
    </main>
  );
}
