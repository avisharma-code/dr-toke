"use client";

// PHILOSOPHY.md §4.6:
// - No email ask. No identity. No tracking.
// - Thank you screen reflects choices back
// - Progress bar fills (not dots)
// - Step transitions slide from right
// - Results published at /survey/results

import { useState, useCallback } from "react";
import { SURVEY_STEPS } from "@dr-toke/data";
import type { SurveyKey } from "@dr-toke/data";
import { apiFetch } from "@/lib/api";

type SurveyAnswers = Partial<Record<SurveyKey, string>>;
type SurveyIndices = Partial<Record<SurveyKey, number>>;

export function SurveyFlow() {
  const [step, setStep]       = useState(0);
  const [answers, setAnswers] = useState<SurveyAnswers>({});
  const [indices, setIndices] = useState<SurveyIndices>({});
  const [done, setDone]       = useState(false);
  const [stepKey, setStepKey] = useState(0); // forces re-mount for animation

  const totalSteps = SURVEY_STEPS.length;
  const currentStep = SURVEY_STEPS[step];

  const answer = useCallback(
    (key: SurveyKey, value: string, index: number) => {
      const nextAnswers = { ...answers, [key]: value };
      const nextIndices = { ...indices, [key]: index };
      setAnswers(nextAnswers);
      setIndices(nextIndices);

      if (step < totalSteps - 1) {
        setStepKey((k) => k + 1);
        setStep((s) => s + 1);
      } else {
        // Submit aggregate counters to the API — no PII, no identity, no session.
        // Each submission is four counter increments server-side.
        void apiFetch("/api/survey/response", {
          method: "POST",
          body: JSON.stringify({
            extractType: nextIndices.extractType ?? 0,
            useCase: nextIndices.useCase ?? 0,
            priceRange: nextIndices.priceRange ?? 0,
            carrierOil: nextIndices.carrierOil ?? 0,
          }),
        }).catch(() => {
          // Submission failed (offline/API down). The user still sees their
          // selections; we simply don't record this response.
        });
        setDone(true);
      }
    },
    [answers, indices, step, totalSteps]
  );

  const back = useCallback(() => {
    if (step > 0) {
      setStepKey((k) => k + 1);
      setStep((s) => s - 1);
    }
  }, [step]);

  const reset = useCallback(() => {
    setStep(0);
    setAnswers({});
    setDone(false);
    setStepKey((k) => k + 1);
  }, []);

  return (
    <div
      className="max-w-[660px] rounded-[6px] p-[clamp(1.5rem,4vw,2.5rem)] relative overflow-hidden border border-[rgba(200,168,75,0.28)]"
      style={{
        background: "linear-gradient(135deg, var(--bg2) 0%, var(--bg3) 100%)",
      }}
    >
      {/* Decorative circle */}
      <div
        className="absolute right-[-50px] top-[-50px] w-[180px] h-[180px] rounded-full pointer-events-none"
        style={{
          background: "rgba(200,168,75,0.04)",
          border: "1px solid rgba(200,168,75,0.12)",
        }}
        aria-hidden="true"
      />

      {!done ? (
        <div key={stepKey} className="step-in relative">
          {/* Progress bar */}
          <div className="flex gap-[4px] mb-6" aria-label="Survey progress">
            {SURVEY_STEPS.map((_, i) => (
              <div
                key={i}
                className="h-[3px] rounded-[2px] flex-1 transition-colors duration-300"
                style={{
                  background:
                    i <= step
                      ? "var(--gold)"
                      : "rgba(58,122,47,0.35)",
                }}
              />
            ))}
          </div>

          {/* Step counter */}
          <p className="text-[0.68rem] text-cream2 tracking-[0.12em] uppercase mb-[0.6rem]">
            Question {step + 1} of {totalSteps}
          </p>

          {/* Question */}
          <h3
            className="font-display font-bold text-cream mb-6 leading-[1.3]"
            style={{ fontSize: "1.4rem" }}
          >
            {currentStep?.question}
          </h3>

          {/* Options */}
          <div className="flex flex-col gap-[0.6rem]">
            {currentStep?.options.map((opt, i) => (
              <button
                key={i}
                onClick={() =>
                  currentStep && answer(currentStep.key as SurveyKey, opt, i)
                }
                className="text-left w-full px-5 py-[0.85rem] rounded-[4px] text-[0.9rem] text-cream cursor-pointer transition-all duration-200 border border-[rgba(58,122,47,0.5)] bg-bg"
                style={{ fontFamily: "var(--font-body), sans-serif" }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.borderColor = "var(--gold)";
                  e.currentTarget.style.background = "rgba(200,168,75,0.07)";
                  e.currentTarget.style.transform = "translateX(4px)";
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.borderColor = "rgba(58,122,47,0.5)";
                  e.currentTarget.style.background = "var(--bg)";
                  e.currentTarget.style.transform = "translateX(0)";
                }}
              >
                {opt}
              </button>
            ))}
          </div>

          {/* Back button */}
          {step > 0 && (
            <button
              onClick={back}
              className="mt-5 bg-transparent border-none text-cream2 text-[0.85rem] cursor-pointer"
              style={{ fontFamily: "var(--font-body), sans-serif" }}
            >
              ← Back
            </button>
          )}
        </div>
      ) : (
        // Thank you — PHILOSOPHY.md §4.6: reflect choices back, no email ask
        <div key="done" className="step-in text-center py-6 relative">
          <div className="text-[2.5rem] mb-3" aria-hidden="true">✓</div>
          <h3
            className="font-display font-bold mb-3"
            style={{ fontSize: "1.6rem", color: "var(--green2)" }}
          >
            Thank you.
          </h3>
          <p className="text-cream2 text-[0.9rem] leading-[1.65] max-w-[460px] mx-auto mb-4">
            <strong className="text-cream">
              {answers.extractType?.split(" (")[0]}
            </strong>{" "}
            ·{" "}
            <strong className="text-cream">{answers.useCase}</strong> ·{" "}
            <strong className="text-cream">{answers.priceRange}</strong> ·{" "}
            <strong className="text-cream">{answers.carrierOil}</strong>
          </p>
          <p className="text-cream2 text-[0.8rem] mb-2">
            This shapes our formulation.
          </p>
          <p className="text-cream2 text-[0.75rem] opacity-70 mb-6">
            No email captured — your privacy is respected.{" "}
            <a
              href="/survey/results"
              className="text-gold hover:underline"
            >
              See aggregate results →
            </a>
          </p>
          <button
            onClick={reset}
            className="border border-[rgba(58,122,47,0.5)] text-cream2 bg-transparent px-5 py-2 text-[0.85rem] cursor-pointer rounded-[2px] transition-colors duration-200 hover:border-gold hover:text-gold"
            style={{ fontFamily: "var(--font-body), sans-serif" }}
          >
            Take again
          </button>
        </div>
      )}
    </div>
  );
}
