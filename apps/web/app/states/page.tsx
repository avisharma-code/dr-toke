import type { Metadata } from "next";
import { StatesGrid } from "@/components/states/StatesGrid";

export const metadata: Metadata = {
  title: "State Legal Guide",
  description:
    "State-by-state guide to cannabis and hemp legality in India. NDPS Act, bhang licensing, Ayush framework, excise rules.",
};

export default function StatesPage() {
  return (
    <main className="max-w-[1200px] mx-auto px-8 py-20">
      <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        Know Your Rights
      </p>
      <h1
        className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        State-by-State Legal Guide
      </h1>
      <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
        India&apos;s cannabinoid laws are hyperlocal. What&apos;s legally sold in
        Varanasi can get you arrested in Mumbai. Grey zones are explained
        honestly — we don&apos;t oversimplify.
      </p>

      <StatesGrid />

      {/* Legal context box */}
      <div
        className="reveal mt-12 rounded-[4px] p-6"
        style={{
          background: "rgba(200,168,75,0.07)",
          border: "1px solid rgba(200,168,75,0.28)",
          borderLeft: "4px solid var(--gold)",
        }}
      >
        <h2 className="font-display font-bold text-gold text-[1.1rem] mb-2">
          The Legal Foundation
        </h2>
        <p className="text-cream2 text-[0.88rem] leading-relaxed">
          Section 2(iii) of the NDPS Act 1985 defines cannabis as charas
          (resin) and ganja (flowering tops). Leaves, seeds, and stems are
          explicitly excluded. This is why bhang — made from leaves — is legal
          under state excise in several states. Ayush-registered brands operate
          under this leaf-based exemption. State governments have independent
          authority to regulate bhang, which is why the legal landscape varies
          so sharply across state lines.
        </p>
        <a
          href="https://legislative.gov.in/sites/default/files/A1985-61.pdf"
          target="_blank"
          rel="noopener noreferrer"
          className="inline-block mt-3 text-[0.8rem] text-gold hover:underline"
        >
          Read the NDPS Act (official text) ↗
        </a>
      </div>
    </main>
  );
}
