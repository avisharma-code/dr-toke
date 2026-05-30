import Link from "next/link";
import { Logo } from "@/components/ui/Logo";

const FOOTER_COLS = [
  {
    heading: "Explore",
    links: [
      { label: "Brand Directory", href: "/brands"    },
      { label: "Product Guide",   href: "/products"  },
      { label: "Legal Map",       href: "/states"    },
      { label: "Education Hub",   href: "/education" },
      { label: "Survey",          href: "/survey"    },
    ],
  },
  {
    heading: "Resources",
    links: [
      { label: "Harm Reduction 101", href: "/education#harm-reduction" },
      { label: "NDPS Act Decoded",   href: "/education#ndps"           },
      { label: "Dosing Guide",       href: "/education#dosing"         },
      { label: "Reading a COA",      href: "/education#coa"            },
      { label: "Spot Fakes",         href: "/education#fakes"          },
    ],
  },
  {
    heading: "For Brands",
    links: [
      { label: "Get Listed",       href: "/about#get-listed"   },
      { label: "Advertise",        href: "/about#advertise"    },
      { label: "Affiliate Program",href: "/about#advertise"    },
      { label: "Partner With Us",  href: "/about#advertise"    },
      { label: "Submit COA",       href: "/about#advertise"    },
    ],
  },
] as const;

export function Footer() {
  return (
    <footer className="border-t border-[rgba(58,122,47,0.22)] pt-12 pb-6 px-8">
      <div className="max-w-[1200px] mx-auto">
        {/* Main grid */}
        <div
          className="grid gap-8 mb-10"
          style={{ gridTemplateColumns: "repeat(auto-fit, minmax(160px, 1fr))" }}
        >
          {/* Brand column */}
          <div>
            <div className="flex items-center gap-2 mb-3">
              <Logo size={26} />
              <span className="font-display font-bold text-[1.3rem] text-gold">
                Dr Toke
              </span>
            </div>
            <p className="text-cream2 text-[0.83rem] leading-relaxed">
              India&apos;s consumer guide to the legal cannabis economy.
              Education-first, harm-reduction focused, always free.
            </p>
            {/* Affiliate disclosure — PHILOSOPHY.md §3.7 */}
            <p className="text-cream2 text-[0.72rem] mt-3 leading-relaxed opacity-70">
              We earn a small commission when you buy through our links, at no
              cost to you. This never influences our editorial assessments.
            </p>
          </div>

          {/* Link columns */}
          {FOOTER_COLS.map((col) => (
            <div key={col.heading}>
              <p className="text-[0.62rem] tracking-[0.16em] uppercase text-gold font-semibold mb-3">
                {col.heading}
              </p>
              {col.links.map((l) => (
                <Link
                  key={l.label}
                  href={l.href}
                  className="block text-cream2 text-[0.84rem] mb-[0.4rem] transition-colors duration-200 hover:text-gold"
                >
                  {l.label}
                </Link>
              ))}
            </div>
          ))}
        </div>

        {/* Bottom bar */}
        <div className="border-t border-[rgba(58,122,47,0.18)] pt-5 flex justify-between flex-wrap gap-3 items-center">
          <span className="text-cream2 text-[0.73rem]">
            © {new Date().getFullYear()} Dr Toke. Educational platform. Not a
            licensed medical, legal, or retail service.
          </span>
          <div className="flex gap-4">
            {["Privacy", "Terms", "Content Policy"].map((l) => (
              <Link
                key={l}
                href={`/${l.toLowerCase().replace(" ", "-")}`}
                className="text-cream2 text-[0.73rem] transition-colors duration-200 hover:text-gold"
              >
                {l}
              </Link>
            ))}
          </div>
        </div>
      </div>
    </footer>
  );
}
