import type { Metadata } from "next";
import { SurveyFlow } from "@/components/survey/SurveyFlow";

export const metadata: Metadata = {
  title: "Survey — Shape Our Oil",
  description:
    "Help us build the right hemp extract for the Indian market. Tell us what you want — no email required.",
};

export default function SurveyPage() {
  return (
    <main className="max-w-[1200px] mx-auto px-8 py-20">
      <p className="reveal text-[0.68rem] tracking-[0.22em] uppercase text-gold font-semibold font-display mb-1">
        Shape What Comes Next
      </p>
      <h1
        className="reveal reveal-delay-1 font-display font-bold text-cream leading-[1.15] mb-[0.45rem]"
        style={{ fontSize: "clamp(1.9rem, 3.8vw, 2.9rem)" }}
      >
        Help Us Build the Right Product
      </h1>
      <p className="reveal reveal-delay-2 text-cream2 text-base max-w-[620px] leading-[1.7] mb-10">
        We&apos;re developing a COA-verified, Ayush-compliant hemp extract for the
        Indian market. Your answers directly shape the formulation.{" "}
        <strong className="text-cream">No email required.</strong>
      </p>

      <div className="reveal reveal-delay-3">
        <SurveyFlow />
      </div>

      <div className="reveal mt-10 max-w-[660px]">
        <p className="text-cream2 text-[0.85rem] leading-relaxed">
          Aggregate results are published publicly at{" "}
          <a href="/survey/results" className="text-gold hover:underline">
            /survey/results
          </a>
          . Individual responses are never stored — only running totals. No
          account, no email, no tracking.
        </p>
      </div>
    </main>
  );
}
