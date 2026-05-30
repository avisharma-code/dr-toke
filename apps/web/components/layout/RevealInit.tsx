"use client";

import { useReveal } from "@/lib/reveal";

// Tiny client component that initializes scroll-reveal on every page
// Rendered once inside RootLayout after the page content
export function RevealInit() {
  useReveal();
  return null;
}
