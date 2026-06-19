import type { Metadata } from "next";
import { RoaGuide } from "@/components/education/RoaGuide";

export const metadata: Metadata = {
  title: "Routes of Administration",
  description:
    "Onset times, duration, bioavailability, and harm reduction for every way to consume cannabis. Smoking vs edibles vs sublingual vs topical vs beverages.",
};

export default function ROAPage() {
  return (
    <main className="max-w-[1200px] mx-auto px-8 py-20">
      <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        Know What You&apos;re Consuming
      </p>
      <h1
        className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Routes of Administration
      </h1>
      <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
        The same compound hits differently depending on how you take it. This is
        the most important thing most consumers don&apos;t know. Understanding
        ROA is harm reduction.
      </p>

      <RoaGuide />

      {/* Golden Rule — must be visually impossible to miss */}
      <div
        className="reveal mt-8 rounded-[4px] p-6"
        style={{
          background: "rgba(200,168,75,0.07)",
          border: "1px solid rgba(200,168,75,0.28)",
          borderLeft: "4px solid var(--gold)",
        }}
      >
        <h2 className="font-display font-bold text-gold text-[1.15rem] mb-2">
          ⚠️ The Golden Rule of Edibles
        </h2>
        <p className="text-cream2 text-[0.9rem] leading-relaxed">
          &quot;Start low, go slow.&quot; Edibles and bhang can take up to 2 hours to
          kick in. The most common source of bad experiences is taking a second
          dose because &quot;nothing happened.&quot; Wait at least{" "}
          <strong className="text-cream">2 full hours</strong> before
          reconsidering. This is especially critical with bhang thandai at
          festivals — potency varies wildly between batches and vendors.
        </p>
      </div>
    </main>
  );
}
