"use client";

import { useState, useEffect, useCallback } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Logo } from "@/components/ui/Logo";
import { useLocale, type Locale } from "@/lib/i18n";

const NAV_ITEMS = [
  { href: "/",          label: "Home"      },
  { href: "/brands",    label: "Brands"    },
  { href: "/products",  label: "Products"  },
  { href: "/states",    label: "Legal Map" },
  { href: "/education", label: "Learn"     },
  { href: "/survey",    label: "Survey"    },
] as const;

const LOCALES: { code: Locale; label: string }[] = [
  { code: "en", label: "EN" },
  { code: "hi", label: "हिंदी" },
];

export function Nav() {
  const [mobileOpen, setMobileOpen] = useState(false);
  const pathname = usePathname();
  const { locale, setLocale } = useLocale();

  // Lock body scroll when mobile nav open
  useEffect(() => {
    document.body.style.overflow = mobileOpen ? "hidden" : "";
    return () => { document.body.style.overflow = ""; };
  }, [mobileOpen]);

  const close = useCallback(() => setMobileOpen(false), []);

  return (
    <>
      {/* Mobile nav overlay */}
      <div
        className={`mobile-nav${mobileOpen ? " open" : ""}`}
        onClick={close}
        aria-hidden={!mobileOpen}
      >
        {NAV_ITEMS.map((n) => (
          <Link
            key={n.href}
            href={n.href}
            onClick={close}
            className="font-display font-bold text-[2rem] tracking-[0.04em] transition-colors duration-200"
            style={{ color: pathname === n.href ? "var(--gold)" : "var(--cream)" }}
          >
            {n.label}
          </Link>
        ))}
      </div>

      {/* Sticky nav bar */}
      <nav
        className="sticky top-0 z-[100] border-b border-[rgba(58,122,47,0.22)] px-8"
        style={{
          background: "rgba(8,15,8,0.93)",
          backdropFilter: "blur(14px)",
          WebkitBackdropFilter: "blur(14px)",
        }}
      >
        <div className="max-w-[1200px] mx-auto flex justify-between items-center h-[62px]">
          {/* Logo + wordmark */}
          <Link href="/" className="flex items-center gap-[10px] cursor-pointer">
            <Logo size={30} />
            <span className="font-display font-bold text-[1.35rem] text-gold tracking-[0.04em]">
              Dr Toke
            </span>
            <span className="text-[0.55rem] text-cream2 tracking-[0.14em] uppercase mt-1">
              Guide
            </span>
          </Link>

          {/* Desktop links */}
          <div className="desktop-nav flex gap-[1.6rem] items-center">
            {NAV_ITEMS.map((n) => (
              <Link
                key={n.href}
                href={n.href}
                className="text-[0.82rem] cursor-pointer tracking-[0.07em] uppercase font-medium transition-colors duration-200 pb-[2px]"
                style={{
                  color: pathname === n.href ? "var(--gold)" : "var(--cream2)",
                  borderBottom:
                    pathname === n.href
                      ? "1px solid var(--gold)"
                      : "1px solid transparent",
                }}
              >
                {n.label}
              </Link>
            ))}
          </div>

          {/* Locale switcher */}
          <div className="desktop-nav flex items-center gap-[2px]">
            {LOCALES.map((l, i) => (
              <span key={l.code} className="flex items-center">
                {i > 0 && (
                  <span className="text-[0.65rem] text-cream2 mx-[4px] opacity-40">|</span>
                )}
                <button
                  onClick={() => setLocale(l.code)}
                  className="text-[0.72rem] tracking-[0.05em] font-medium bg-transparent border-none cursor-pointer px-[4px] py-[2px] transition-colors duration-200"
                  style={{ color: locale === l.code ? "var(--gold)" : "var(--cream2)" }}
                  aria-label={`Switch to ${l.code === "en" ? "English" : "Hindi"}`}
                  aria-pressed={locale === l.code}
                >
                  {l.label}
                </button>
              </span>
            ))}
          </div>

          {/* Hamburger */}
          <button
            className="hamburger flex-col gap-[5px] bg-transparent border-none cursor-pointer p-[6px]"
            onClick={() => setMobileOpen((o) => !o)}
            aria-label={mobileOpen ? "Close menu" : "Open menu"}
            aria-expanded={mobileOpen}
          >
            {[0, 1, 2].map((i) => (
              <div
                key={i}
                className="w-[22px] h-[1.5px] bg-gold rounded-[2px] transition-all duration-250"
                style={{
                  transform: mobileOpen
                    ? i === 0
                      ? "rotate(45deg) translate(4.5px, 4.5px)"
                      : i === 2
                      ? "rotate(-45deg) translate(4.5px, -4.5px)"
                      : "scale(0)"
                    : "none",
                  opacity: mobileOpen && i === 1 ? 0 : 1,
                }}
              />
            ))}
          </button>
        </div>
      </nav>
    </>
  );
}
