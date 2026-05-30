import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Terms of Use",
  description: "Dr Toke terms of use. Educational platform, not a retailer.",
};

const SECTIONS = [
  {
    heading: "What Dr Toke Is",
    body: [
      "Dr Toke is an editorial and educational platform. We review, explain, and aggregate information about legal cannabinoid products available in India. We are not a retailer, dispensary, or marketplace. We do not process payments, hold stock, or fulfil orders.",
      "Using this site does not create any commercial relationship between you and Dr Toke.",
    ],
  },
  {
    heading: "Not Medical or Legal Advice",
    body: [
      "Nothing on this site constitutes medical advice, a prescription, or a recommendation to self-medicate. Consult a qualified Ayurvedic or allopathic physician before using any cannabinoid product for health purposes.",
      "Cannabis and hemp law in India is complex and varies by state. The legal information on this site is informational only and may be out of date. Consult a lawyer for advice specific to your situation.",
    ],
  },
  {
    heading: "Affiliate Links",
    body: [
      "Some links on this site are affiliate links. When you purchase through them, we may earn a commission at no cost to you. Affiliate relationships never influence our editorial assessments, rankings, or brand descriptions. Affiliate links are clearly disclosed.",
      "We are only affiliated with brands that meet our Ayush or FSSAI compliance criteria.",
    ],
  },
  {
    heading: "Accuracy",
    body: [
      "We make reasonable efforts to verify brand compliance credentials, legal status information, and product details. However, laws change, registrations lapse, and products are discontinued. Always verify directly with the brand and relevant government portals before purchasing.",
      "Each data item carries a 'last verified' date. If significant time has passed, treat the information as a starting point for your own research.",
    ],
  },
  {
    heading: "External Links",
    body: [
      "Links to brand websites, government portals, and other external resources are provided for convenience. We are not responsible for the content, accuracy, or privacy practices of external sites.",
    ],
  },
  {
    heading: "Changes",
    body: [
      "These terms may be updated as the platform evolves. Continued use of the site constitutes acceptance of the current terms.",
    ],
  },
];

export default function TermsPage() {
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
          Terms of Use
        </h1>
        <p className="text-cream2 text-[0.84rem] mb-12">
          Last updated: May 2025. Educational platform only — not a retailer.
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
