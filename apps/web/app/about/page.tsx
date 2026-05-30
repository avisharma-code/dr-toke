import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "About Dr Toke",
  description:
    "India's first consumer-focused cannabis editorial platform. PC Mag for Vijaya. Education-first, harm-reduction focused.",
};

const PRINCIPLES = [
  {
    n: "01",
    t: "Education First",
    d: "Every section starts with what you need to know before buying anything. We never lead with a product.",
  },
  {
    n: "02",
    t: "Verified Only",
    d: "Ayush registration, FSSAI compliance, or COA availability — or you don't get listed. No exceptions.",
  },
  {
    n: "03",
    t: "Harm Reduction",
    d: "Dosing guides, interaction warnings, grounding techniques. Science-based, judgment-free.",
  },
  {
    n: "04",
    t: "Legal Clarity",
    d: "State-specific rules, NDPS Act breakdown, grey zones called grey. We don't oversimplify.",
  },
  {
    n: "05",
    t: "Editorial Independence",
    d: "Brands cannot edit their own listings. Affiliate commission never influences ranking or description.",
  },
  {
    n: "06",
    t: "Privacy by Default",
    d: "No PII collected on clearnet. No tracking without consent. Community features are pseudonymous.",
  },
] as const;

export default function AboutPage() {
  return (
    <main
      className="border-t border-[rgba(58,122,47,0.22)]"
      style={{ background: "var(--bg2)" }}
    >
      <div className="max-w-[1200px] mx-auto px-8 py-20">
        <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          The Mission
        </p>
        <h1
          className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-10"
          style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
        >
          What Is Dr Toke?
        </h1>

        <div
          className="grid gap-10"
          style={{ gridTemplateColumns: "repeat(auto-fit, minmax(280px, 1fr))" }}
        >
          {/* Mission statement */}
          <div className="reveal">
            {[
              "Dr Toke is India's first consumer-focused cannabis editorial platform — not a dispensary, not a brand, not a storefront. Think of us as PC Mag for the Indian cannabinoid space.",
              "We review products from a consumer perspective. We explain which brands are Ayush-registered and which are grey-market. We break down ROA science so you know what you're actually putting in your body. We map the legal landscape so you don't accidentally break a law that varies by a district boundary.",
              "Harm reduction isn't an afterthought here — it's the foundation. Every piece of content starts with safety and legality. Revenue comes from affiliate partnerships with verified brands and display advertising. We never sell products directly.",
              "The community tier — accessible via Tor and I2P — provides a pseudonymous space for harm reduction discussion, verified purchase reviews, and forum threads. No Indian jurisdiction. No PII stored anywhere.",
            ].map((p, i) => (
              <p
                key={i}
                className="text-cream2 text-[0.97rem] leading-[1.72] mb-5"
              >
                {p}
              </p>
            ))}
          </div>

          {/* Principles */}
          <div
            className="reveal reveal-delay-2 flex flex-col gap-5"
            id="get-listed"
          >
            {PRINCIPLES.map((p) => (
              <div key={p.n} className="flex gap-4 items-start">
                <span
                  className="font-display font-bold text-gold flex-shrink-0 leading-none"
                  style={{ fontSize: "1.7rem" }}
                >
                  {p.n}
                </span>
                <div>
                  <p className="font-semibold text-cream text-[0.93rem] mb-[0.18rem]">
                    {p.t}
                  </p>
                  <p className="text-cream2 text-[0.84rem] leading-relaxed">
                    {p.d}
                  </p>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Contact / partnerships */}
        <div
          className="reveal mt-16 rounded-[4px] p-8 border border-[rgba(200,168,75,0.28)]"
          id="advertise"
          style={{ background: "rgba(200,168,75,0.05)" }}
        >
          <h2 className="font-display font-bold text-gold text-[1.2rem] mb-3">
            For Brands & Partners
          </h2>
          <p className="text-cream2 text-[0.9rem] leading-relaxed max-w-[560px] mb-4">
            Want to be listed? Have an affiliate program? Want to advertise?
            Listings are editorial — we don&apos;t accept payment for placement or
            favorable descriptions. We do offer verified listing badges,
            affiliate partnerships, and advertising to brands that meet our
            compliance criteria.
          </p>
          <p className="text-cream2 text-[0.86rem]">
            Reach us at{" "}
            <span className="text-gold">hello [at] drtoke [dot] in</span>
          </p>
        </div>
      </div>
    </main>
  );
}
