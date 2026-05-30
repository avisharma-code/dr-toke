// PHILOSOPHY.md §4.1:
// Job: Convert confused first-time visitor into someone who trusts the site
// Must NOT: Overwhelm. Homepage is a front door, not a dashboard.

import type { Metadata } from "next";
import Link from "next/link";
import { Logo } from "@/components/ui/Logo";
import { BrandCard } from "@/components/brands/BrandCard";
import { BRANDS, STATES, ROA_METHODS, AGGREGATORS } from "@dr-toke/data";

export const metadata: Metadata = {
  title: "Dr Toke — India's Guide to Legal Cannabis",
};

const FEATURED_BRANDS = BRANDS.slice(0, 4);
const LEGAL_FACTS = [
  {
    icon: "📜",
    title: "NDPS Act 1985",
    body: "Charas (resin) and ganja (flowers) are controlled. Seeds, leaves, and stems are excluded — the legal basis for all hemp and Ayush products.",
  },
  {
    icon: "🏛️",
    title: "Ayush Ministry",
    body: "Licenses Vijaya-based formulations as Ayurvedic medicines. Valid Ayush registration means the brand operates legally under this framework.",
  },
  {
    icon: "🌾",
    title: "Industrial Hemp",
    body: "Uttarakhand, J&K, Himachal, MP license hemp cultivation below 0.3% THC. Active licensing since 2017.",
  },
  {
    icon: "🏪",
    title: "State Excise",
    body: "Bhang sold via state excise licensing in UP, Delhi, Rajasthan, MP, Odisha, and others. Rules vary significantly by state.",
  },
];

export default function HomePage() {
  const legalStates = STATES.filter((s) => s.status === "legal").slice(0, 3);

  return (
    <main>
      {/* ── HERO ── */}
      <section
        className="relative overflow-hidden"
        aria-label="Site introduction"
      >
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            background:
              "radial-gradient(ellipse 70% 60% at 30% 20%, rgba(58,122,47,0.11) 0%, transparent 70%), radial-gradient(ellipse 50% 50% at 75% 80%, rgba(200,168,75,0.06) 0%, transparent 60%)",
          }}
          aria-hidden="true"
        />
        <div
          className="hero-pad relative max-w-[960px] mx-auto px-8 text-center"
          style={{ padding: "6.5rem 2rem 5rem" }}
        >
          {/* Logo */}
          <div className="hero-1 logo-float flex justify-center mb-7">
            <Logo size={80} />
          </div>

          {/* Eyebrow */}
          <div
            className="hero-2 inline-block px-4 py-[0.28rem] rounded-[2px] text-[0.72rem] tracking-[0.17em] uppercase mb-5"
            style={{
              background: "rgba(58,122,47,0.18)",
              border: "1px solid rgba(58,122,47,0.45)",
              color: "var(--green2)",
            }}
          >
            Your guide to legal cannabis in India
          </div>

          {/* H1 */}
          <h1
            className="hero-3 font-display font-bold text-cream leading-[1.06] mb-6 tracking-[-0.01em]"
            style={{ fontSize: "clamp(2.6rem, 7vw, 5rem)" }}
          >
            Navigate India&apos;s
            <br />
            <span style={{ color: "var(--gold)" }}>Cannabis Economy</span>
            <br />
            <span
              className="font-normal not-italic"
              style={{ fontSize: "0.47em", color: "var(--cream2)", letterSpacing: "0.01em" }}
            >
              <em>Like PC Mag, but for Vijaya</em>
            </span>
          </h1>

          {/* Sub */}
          <p
            className="hero-4 text-cream2 max-w-[560px] mx-auto mb-10 leading-[1.72]"
            style={{ fontSize: "1.1rem" }}
          >
            Verified Ayush brands. State-by-state legal guides. Harm reduction
            first. Route-of-administration science. Free, forever.
          </p>

          {/* CTAs */}
          <div className="hero-4 flex gap-4 justify-center flex-wrap">
            <Link
              href="/brands"
              className="inline-block bg-gold text-bg font-semibold px-8 py-[0.85rem] rounded-[3px] text-base tracking-[0.03em] transition-all duration-200 hover:-translate-y-[2px] hover:bg-gold2"
            >
              Explore Brands →
            </Link>
            <Link
              href="/states"
              className="inline-block bg-transparent text-gold border border-gold font-semibold px-8 py-[0.85rem] rounded-[3px] text-base tracking-[0.03em] transition-all duration-200 hover:-translate-y-[2px] hover:bg-[rgba(200,168,75,0.1)]"
            >
              Legal Map by State
            </Link>
          </div>

          {/* Stats */}
          <div
            className="hero-5 stats-grid grid gap-4 mt-16 pt-8 border-t border-[rgba(58,122,47,0.25)]"
            style={{ gridTemplateColumns: "repeat(4, 1fr)" }}
          >
            {[
              { n: "12+",  l: "Verified Brands" },
              { n: "10",   l: "States Covered"  },
              { n: "5",    l: "Routes of Admin" },
              { n: "100%", l: "Free & Open"     },
            ].map((s) => (
              <div key={s.l} className="text-center">
                <div
                  className="font-display font-bold text-gold"
                  style={{ fontSize: "2.1rem" }}
                >
                  {s.n}
                </div>
                <div className="text-[0.72rem] text-cream2 tracking-[0.09em] uppercase">
                  {s.l}
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ── LEGAL FRAMEWORK STRIP ── */}
      <div
        className="border-t border-b border-[rgba(58,122,47,0.22)]"
        style={{ background: "var(--bg2)" }}
      >
        <div
          className="max-w-[1200px] mx-auto px-8 py-10 grid gap-8"
          style={{ gridTemplateColumns: "repeat(auto-fit, minmax(210px, 1fr))" }}
        >
          {LEGAL_FACTS.map((f, i) => (
            <div key={i} className="reveal text-center">
              <div className="text-[1.9rem] mb-[0.4rem]" aria-hidden="true">
                {f.icon}
              </div>
              <h3 className="font-display font-bold text-cream text-[1.05rem] mb-[0.35rem]">
                {f.title}
              </h3>
              <p className="text-cream2 text-[0.82rem] leading-relaxed">{f.body}</p>
            </div>
          ))}
        </div>
      </div>

      {/* ── FEATURED BRANDS (4 only — PHILOSOPHY.md §4.1) ── */}
      <section className="max-w-[1200px] mx-auto px-8 py-20">
        <div className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          Trusted Sources
        </div>
        <h2
          className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
          style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
        >
          Featured Brands
        </h2>
        <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
          A taste of what&apos;s in the directory. Every brand carries verified
          Ayush or FSSAI compliance.{" "}
          <Link href="/brands" className="text-gold hover:underline">
            See all 12+ →
          </Link>
        </p>
        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {FEATURED_BRANDS.map((b, i) => (
            <BrandCard key={b.id} brand={b} index={i} />
          ))}
        </div>
      </section>

      {/* ── ROA TEASER ── */}
      <div
        className="border-t border-b border-[rgba(58,122,47,0.22)]"
        style={{ background: "var(--bg2)" }}
      >
        <div className="max-w-[1200px] mx-auto px-8 py-20">
          <div className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
            Harm Reduction
          </div>
          <h2
            className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
            style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
          >
            How you take it changes everything
          </h2>
          <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
            Onset time. Duration. Bioavailability. The same compound hits
            differently depending on route of administration.
          </p>
          <div className="grid gap-4 mb-8"
            style={{ gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))" }}
          >
            {ROA_METHODS.map((r, i) => (
              <div
                key={r.id}
                className={`reveal reveal-delay-${Math.min(i + 1, 5)} card-hover rounded-[4px] p-5 border border-[rgba(58,122,47,0.28)] bg-bg`}
              >
                <h3 className="font-display font-bold text-cream text-[1.1rem] mb-2">
                  {r.method}
                </h3>
                <div className="flex flex-wrap gap-2 mb-3">
                  <span className="text-[0.7rem] text-green2 bg-[rgba(58,122,47,0.18)] px-2 py-[0.15rem] rounded-[2px]">
                    {r.onset}
                  </span>
                  <span className="text-[0.7rem] text-gold bg-[rgba(200,168,75,0.12)] px-2 py-[0.15rem] rounded-[2px]">
                    {r.duration}
                  </span>
                </div>
                <p className="text-[0.82rem] text-cream2 leading-relaxed line-clamp-2">
                  {r.bestFor[0]}
                </p>
              </div>
            ))}
          </div>
          <Link
            href="/products"
            className="inline-block text-gold font-medium text-[0.9rem] hover:underline"
          >
            Full ROA guide with onset times, dosing, and harm reduction →
          </Link>
        </div>
      </div>

      {/* ── STATE TEASER ── */}
      <section className="max-w-[1200px] mx-auto px-8 py-20">
        <div className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          Know Your Rights
        </div>
        <h2
          className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
          style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
        >
          What&apos;s legal where you are
        </h2>
        <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
          India&apos;s cannabinoid laws are hyperlocal. What&apos;s sold in Varanasi
          can get you arrested in Mumbai.
        </p>
        <div
          className="grid gap-[1.1rem] mb-8"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))" }}
        >
          {legalStates.map((s, i) => (
            <div
              key={s.slug}
              className={`reveal reveal-delay-${i + 1} rounded-[4px] p-6 bg-bg2 border border-[rgba(58,122,47,0.45)]`}
            >
              <div className="flex items-center gap-[0.6rem] mb-2">
                <div className="dot-pulse w-[9px] h-[9px] rounded-full bg-green2 flex-shrink-0" />
                <h3 className="font-display font-bold text-[1.15rem] text-cream">
                  {s.name}
                </h3>
              </div>
              <p className="text-[0.84rem] text-cream2 leading-relaxed line-clamp-3">
                {s.detail}
              </p>
            </div>
          ))}
        </div>
        <Link
          href="/states"
          className="inline-block text-gold font-medium text-[0.9rem] hover:underline"
        >
          Full guide for all 10 states →
        </Link>
      </section>

      {/* ── AGGREGATORS ── */}
      <div
        className="border-t border-[rgba(58,122,47,0.22)]"
        style={{ background: "var(--bg2)" }}
      >
        <div className="max-w-[1200px] mx-auto px-8 py-12">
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
                className={`card-hover reveal reveal-delay-${i + 1} rounded-[4px] p-5 bg-bg3 border border-[rgba(58,122,47,0.28)] block`}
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
      </div>
    </main>
  );
}
