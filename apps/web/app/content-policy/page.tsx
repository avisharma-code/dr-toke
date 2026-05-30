import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Content Policy",
  description: "How Dr Toke decides what to publish and what to reject.",
};

const SECTIONS = [
  {
    heading: "Editorial Standards",
    body: [
      "All brand listings require at least one verified compliance credential — an Ayush registration number verifiable at ayush.gov.in, or an FSSAI license verifiable at foscos.fssai.gov.in. Brands that cannot demonstrate compliance are not listed, regardless of commercial arrangement.",
      "Legal status information for each state is sourced from official government notifications, excise department circulars, and court judgments. We cite sources and date every entry.",
    ],
  },
  {
    heading: "What We Will Not Publish",
    body: [
      "No content that facilitates the purchase, sale, or distribution of Schedule I controlled substances under NDPS Act 1985.",
      "No content that could be construed as encouraging illegal activity under Indian law.",
      "No content targeting minors.",
      "No glorification of intoxication or reckless consumption.",
      "No medical claims that are not backed by peer-reviewed research or official pharmacopoeial references.",
      "No content that discloses or enables identification of individuals in connection with illegal drug use.",
    ],
  },
  {
    heading: "How We Frame Cannabis Content",
    body: [
      "Bhang and hemp content is framed consistently within its Ayurvedic, cultural, and harm-reduction context. We treat cannabis as a plant with a complex legal history in India — not as a recreational drug to be promoted, and not as a dangerous substance to be demonised.",
      "The distinction between Ayush-regulated hemp extracts and NDPS-controlled cannabis (charas, ganja) is always clearly explained.",
    ],
  },
  {
    heading: "Affiliate Disclosure",
    body: [
      "Sponsored or affiliated content is clearly labelled. Editorial rankings and descriptions are never influenced by commercial arrangements. Brands cannot edit or veto their own listings.",
      "We follow ASCI guidelines for affiliate disclosure.",
    ],
  },
  {
    heading: "Community Content (Phase 2)",
    body: [
      "User-generated content on the onion-tier community platform is moderated against these same standards. Posts that facilitate illegal transactions, contain doxxing, or target individuals will be removed. Pseudonymity is protected — moderators never reveal user identities.",
    ],
  },
  {
    heading: "Corrections",
    body: [
      "If you believe something we have published is factually incorrect, legally inaccurate, or harmful, contact hello [at] drtoke [dot] in. We take corrections seriously and will respond within 7 days.",
    ],
  },
];

export default function ContentPolicyPage() {
  return (
    <main
      className="border-t border-[rgba(58,122,47,0.22)]"
      style={{ background: "var(--bg2)" }}
    >
      <div className="max-w-[780px] mx-auto px-8 py-20">
        <p className="text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
          Legal
        </p>
        <h1
          className="font-display font-bold text-cream leading-[1.15] mb-2"
          style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
        >
          Content Policy
        </h1>
        <p className="text-cream2 text-[0.84rem] mb-12">
          Last updated: May 2025. How we decide what to publish.
        </p>

        <div className="flex flex-col gap-10">
          {SECTIONS.map((s) => (
            <div key={s.heading}>
              <h2 className="font-display font-bold text-gold text-[1.15rem] mb-3">
                {s.heading}
              </h2>
              {s.body.map((p, i) => (
                <p key={i} className="text-cream2 text-[0.93rem] leading-[1.72] mb-3">
                  {p}
                </p>
              ))}
            </div>
          ))}
        </div>
      </div>
    </main>
  );
}
