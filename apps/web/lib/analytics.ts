// Consent-gated analytics — clearnet only
// PHILOSOPHY.md: no tracking without explicit consent
// On onion tier this entire module is a no-op

import { FEATURES } from "./config";

export function trackPageView(path: string) {
  if (!FEATURES.analytics) return;
  if (typeof window === "undefined") return;

  const consent = localStorage.getItem("dt_analytics_consent");
  if (consent !== "true") return;

  // Vercel Analytics — privacy-friendly, no cookies
  try {
    // @ts-expect-error — injected by Vercel
    window.va?.("pageview", { path });
  } catch {
    // Vercel analytics not loaded
  }
}

export function getConsent(): boolean {
  if (typeof window === "undefined") return false;
  return localStorage.getItem("dt_analytics_consent") === "true";
}

export function setConsent(value: boolean) {
  if (typeof window === "undefined") return;
  localStorage.setItem("dt_analytics_consent", String(value));
}
