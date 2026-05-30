import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Education Hub",
  description:
    "Harm reduction, NDPS Act decoded, dosing guides, COA reading, Vijaya in Ayurveda, and how to spot fake brands.",
};

// PHILOSOPHY.md §4.5:
// - Phase 1: cards are substantive teasers, not just titles
// - "Read more" buttons don't appear if full article doesn't exist yet
// - External verification links are the most actionable content here

const EDU_CARDS = [
  {
    id: "harm-reduction",
    icon: "🧠",
    title: "Harm Reduction 101",
    body: "Set and setting matter enormously. Never mix with alcohol your first time. If anxiety hits — you cannot fatally overdose on cannabis, it will pass. Ground yourself: hold something cold, name 5 things you see, breathe 4-7-8 (inhale 4 counts, hold 7, exhale 8). Keep a trusted person nearby your first times. The 4-7-8 technique activates the parasympathetic nervous system and is clinically validated for acute anxiety.",
    cta: "Core safety knowledge",
    externalUrl: null,
  },
  {
    id: "ndps",
    icon: "⚖️",
    title: "NDPS Act Decoded",
    body: "Section 2(iii) of NDPS Act 1985 defines cannabis as charas (resin) and ganja (flowering tops) — both Schedule I controlled substances. Leaves, seeds, and stems are explicitly excluded from this definition. This is the legal basis for bhang. Ayush brands operate under this leaf-based exemption via Ministry of Ayush licensing. State governments can independently regulate bhang under the Act's framework.",
    cta: "Read the NDPS Act",
    externalUrl: "https://legislative.gov.in/sites/default/files/A1985-61.pdf",
  },
  {
    id: "dosing",
    icon: "💊",
    title: "Dosing Guide",
    body: "Sublingual oils: start with 5mg CBD equivalent, assess after 45 minutes. Edibles: start with 2.5–5mg THC equivalent — wait 2 full hours before any more. Topicals: apply liberally, no psychoactive effect. Bhang thandai: half a glass maximum for beginners. Body weight, food intake, liver metabolism, and prior tolerance all significantly modulate response. Keep a dosing journal for your first two weeks.",
    cta: "Start low, go slow",
    externalUrl: null,
  },
  {
    id: "coa",
    icon: "🔬",
    title: "Reading a COA",
    body: "A Certificate of Analysis is proof of quality. Check: cannabinoid profile (CBD:THC ratio), heavy metals (must show ND — not detected), pesticide residue, microbial contamination. If a brand won't share their COA on request — don't buy. Look for NABL-accredited third-party labs, not in-house testing. The COA batch number should match the product packaging.",
    cta: "Verify NABL labs",
    externalUrl: "https://nabl.co.in",
  },
  {
    id: "vijaya-ayurveda",
    icon: "🪻",
    title: "Vijaya in Ayurveda",
    body: "Vijaya appears in Charaka Samhita, Sushruta Samhita, and Dhanvantari Nighantu — foundational Ayurvedic texts 2000+ years old. Classical uses: vedanasthapana (pain relief), nidrajanana (sleep induction), deepana (digestive stimulant), and medhya (cognitive support). Modern Ayush brands are reviving these classical formulations with standardized cannabinoid extracts within the same traditional framework.",
    cta: "Ancient roots",
    externalUrl: null,
  },
  {
    id: "fakes",
    icon: "🛡️",
    title: "Spot a Fake Brand",
    body: "Red flags: no Ayush registration number on packaging, no batch number or manufacturing date, COA not available on request, Instagram-only presence with no registered address, prices significantly below market rate (quality extracts have a real cost). Always verify: Ayush numbers at ayush.gov.in, FSSAI licenses at foscos.fssai.gov.in. Both portals are free and publicly accessible.",
    cta: "Verify Ayush registration",
    externalUrl: "https://ayush.gov.in",
  },
] as const;

export default function EducationPage() {
  return (
    <main
      className="border-t border-b border-[rgba(58,122,47,0.22)]"
      style={{ background: "var(--bg2)" }}
    >
      <div className="max-w-[1200px] mx-auto px-8 py-20">
        <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          Learn First, Buy Later
        </p>
        <h1
          className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
          style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
        >
          Education Hub
        </h1>
        <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
          Harm reduction, Ayurvedic history, legal literacy, and product
          safety. Judgment-free, science-backed, regularly updated.
        </p>

        <div
          className="grid gap-[1.1rem]"
          style={{ gridTemplateColumns: "repeat(auto-fill, minmax(310px, 1fr))" }}
        >
          {EDU_CARDS.map((c, i) => (
            <article
              key={c.id}
              id={c.id}
              className={`card-hover reveal reveal-delay-${Math.min((i % 3) + 1, 4)} flex flex-col rounded-[4px] p-6 bg-bg border border-[rgba(58,122,47,0.28)]`}
            >
              <div className="text-[1.85rem] mb-3" aria-hidden="true">
                {c.icon}
              </div>
              <h2 className="font-display font-bold text-cream text-[1.2rem] mb-2">
                {c.title}
              </h2>
              <p className="text-[0.86rem] text-cream2 leading-[1.65] mb-4 flex-grow">
                {c.body}
              </p>
              {/* PHILOSOPHY.md §4.5: only show link if destination exists */}
              {c.externalUrl ? (
                <a
                  href={c.externalUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-[0.78rem] text-gold font-semibold hover:underline"
                >
                  {c.cta} ↗
                </a>
              ) : (
                <p className="text-[0.78rem] text-gold font-semibold opacity-70">
                  {c.cta}
                </p>
              )}
            </article>
          ))}
        </div>
      </div>
    </main>
  );
}
