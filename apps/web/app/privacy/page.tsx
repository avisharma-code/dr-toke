import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Privacy Policy",
  description: "Dr Toke collects no personal information. Privacy by design.",
};

const SECTIONS = [
  {
    heading: "What We Collect",
    body: [
      "On the clearnet site: nothing by default. If you opt in to analytics, we record anonymised page views via Vercel Analytics — no cookies, no fingerprinting, no IP addresses stored.",
      "On the survey: responses are counted as running aggregates only. Your individual selections are never stored, never linked to a session, never transmitted off your device before aggregation.",
      "No email addresses. No phone numbers. No Aadhaar. No name. Nothing.",
    ],
  },
  {
    heading: "Cookies",
    body: [
      "The clearnet site sets no tracking cookies. Two localStorage keys may be written: your analytics consent choice (dt_analytics_consent) and your language preference (dt_locale). Both stay in your browser and are never sent to any server.",
    ],
  },
  {
    heading: "Third-Party Services",
    body: [
      "Google Fonts is loaded from fonts.googleapis.com — this is a standard web font request. Vercel Analytics fires only if you have opted in. No Facebook pixel, no Meta anything, no Google Analytics, no advertising trackers.",
      "Affiliate links take you to external brand websites. Their privacy policies govern any data collected after you leave drtoke.in.",
    ],
  },
  {
    heading: "Community Tier (Tor / I2P — Phase 2)",
    body: [
      "The onion-tier community platform stores zero IP addresses, zero user agents, and zero real identities. Accounts are pseudonymous. Reviews are linked to purchase token hashes, not to any person. The server never logs the source address of any connection.",
    ],
  },
  {
    heading: "Contact",
    body: [
      "Questions about privacy: hello [at] drtoke [dot] in. We will respond within 7 days.",
    ],
  },
];

export default function PrivacyPage() {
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
          Privacy Policy
        </h1>
        <p className="text-cream2 text-[0.84rem] mb-12">
          Last updated: May 2025. Short version: we collect almost nothing.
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
