import type { Metadata } from "next";
import { ROA_METHODS } from "@dr-toke/data";

export const metadata: Metadata = {
  title: "Routes of Administration — Product Guide",
  description:
    "Onset times, duration, bioavailability, and harm reduction for every way to consume cannabis. Smoking vs edibles vs sublingual vs topical vs beverages.",
};

export default function ProductsPage() {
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

      <div className="flex flex-col gap-4">
        {ROA_METHODS.map((r, i) => (
          <article
            key={r.id}
            className={`card-hover reveal reveal-delay-${Math.min(i + 1, 5)} rounded-[4px] p-6 bg-bg2 border border-[rgba(58,122,47,0.28)]`}
            id={r.id}
          >
            {/* Method header */}
            <div className="flex justify-between items-start flex-wrap gap-3 mb-4">
              <h2 className="font-display font-bold text-cream text-[1.25rem]">
                {r.method}
              </h2>
              <div className="flex flex-wrap gap-2">
                <span className="text-[0.72rem] text-green2 bg-[rgba(58,122,47,0.18)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                  Onset: {r.onset}
                </span>
                <span className="text-[0.72rem] text-gold bg-[rgba(200,168,75,0.12)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                  Duration: {r.duration}
                </span>
                <span className="text-[0.72rem] text-cream2 bg-[rgba(184,160,128,0.12)] px-[0.55rem] py-[0.18rem] rounded-[2px]">
                  Bioavail: {r.bioavailability}
                </span>
              </div>
            </div>

            {/* Three columns */}
            <div
              className="grid gap-4 text-[0.86rem]"
              style={{ gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))" }}
            >
              <div>
                <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-green2 mb-[0.3rem]">
                  Pros
                </p>
                <ul className="text-cream2 leading-relaxed space-y-1">
                  {r.pros.map((p, j) => (
                    <li key={j}>· {p}</li>
                  ))}
                </ul>
              </div>
              <div>
                <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-red2 mb-[0.3rem]">
                  Cons
                </p>
                <ul className="text-cream2 leading-relaxed space-y-1">
                  {r.cons.map((c, j) => (
                    <li key={j}>· {c}</li>
                  ))}
                </ul>
              </div>
              <div>
                <p className="text-[0.65rem] font-semibold tracking-[0.1em] uppercase text-gold mb-[0.3rem]">
                  Best For
                </p>
                <ul className="text-cream2 leading-relaxed space-y-1">
                  {r.bestFor.map((b, j) => (
                    <li key={j}>· {b}</li>
                  ))}
                </ul>
              </div>
            </div>

            {/* Warning note */}
            {r.warningNote && (
              <div
                className="mt-4 p-3 rounded-[3px] text-[0.84rem] text-cream2 leading-relaxed"
                style={{
                  background: "rgba(200,168,75,0.07)",
                  borderLeft: "3px solid var(--gold)",
                }}
              >
                ⚠️ {r.warningNote}
              </div>
            )}
          </article>
        ))}
      </div>

      {/* Golden Rule — PHILOSOPHY.md §4.4: must be visually impossible to miss */}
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
