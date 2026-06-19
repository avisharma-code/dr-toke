"use client";

import { useEffect } from "react";

// Attaches scroll-reveal to every `.reveal` element — including ones rendered
// AFTER mount by async data fetches (brand/product/state cards, comments).
// The original version scanned `.reveal` once on mount, so anything fetched
// later stayed at opacity:0 forever. This version also watches the DOM for new
// nodes via a MutationObserver, and degrades safely when IntersectionObserver
// is unavailable or the user prefers reduced motion (content shown instantly).
export function useReveal() {
  useEffect(() => {
    const revealAllNow = () => {
      document
        .querySelectorAll<HTMLElement>(".reveal:not(.visible)")
        .forEach((el) => el.classList.add("visible"));
    };

    const reducedMotion = window.matchMedia?.(
      "(prefers-reduced-motion: reduce)"
    ).matches;

    if (reducedMotion || typeof IntersectionObserver === "undefined") {
      revealAllNow();
      return;
    }

    const io = new IntersectionObserver(
      (entries) => {
        entries.forEach((e) => {
          if (e.isIntersecting) {
            e.target.classList.add("visible");
            io.unobserve(e.target);
          }
        });
      },
      { threshold: 0.12, rootMargin: "0px 0px -40px 0px" }
    );

    const observeNew = () => {
      document
        .querySelectorAll<HTMLElement>(".reveal:not(.visible)")
        .forEach((el) => io.observe(el)); // re-observing is idempotent
    };

    observeNew();

    // Catch elements added later (async fetches). Debounced via rAF so a burst
    // of inserted cards triggers a single rescan.
    let scheduled = false;
    const mo = new MutationObserver(() => {
      if (scheduled) return;
      scheduled = true;
      requestAnimationFrame(() => {
        scheduled = false;
        observeNew();
      });
    });
    mo.observe(document.body, { childList: true, subtree: true });

    // Safety net: if something keeps content hidden (observer missed it, layout
    // is zero-height during load), reveal everything still hidden after 1.5s.
    const failsafe = window.setTimeout(revealAllNow, 1500);

    return () => {
      io.disconnect();
      mo.disconnect();
      window.clearTimeout(failsafe);
    };
  }, []);
}
