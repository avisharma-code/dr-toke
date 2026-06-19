import type { Metadata, Viewport } from "next";
import { Cormorant_Garamond, DM_Sans } from "next/font/google";
import "../styles/globals.css";
import { Nav } from "@/components/layout/Nav";
import { Footer } from "@/components/layout/Footer";
import { Disclaimer } from "@/components/layout/Disclaimer";
import { RevealInit } from "@/components/layout/RevealInit";
import { ConsentBanner } from "@/components/layout/ConsentBanner";
import { LocaleProvider } from "@/lib/i18n";
import { AuthProvider } from "@/components/auth/useAuth";
import { AuthModal } from "@/components/auth/AuthModal";

const cormorant = Cormorant_Garamond({
  subsets: ["latin"],
  weight: ["400", "600", "700"],
  style: ["normal", "italic"],
  variable: "--font-display",
  display: "swap",
});

const dmSans = DM_Sans({
  subsets: ["latin"],
  weight: ["300", "400", "500", "600"],
  style: ["normal", "italic"],
  variable: "--font-body",
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "Dr Toke — India's Guide to Legal Cannabis",
    template: "%s | Dr Toke",
  },
  description:
    "Verified Ayush brands, state-by-state legal guides, and harm reduction science. India's consumer resource for the legal cannabinoid economy.",
  keywords: [
    "cannabis India", "hemp India", "CBD India", "Ayush cannabis",
    "bhang legal", "Vijaya Ayurveda", "harm reduction India", "hemp brands India",
  ],
  metadataBase: new URL(process.env.NEXT_PUBLIC_SITE_URL ?? "https://drtoke.in"),
  openGraph: {
    type: "website",
    locale: "en_IN",
    siteName: "Dr Toke",
    title: "Dr Toke — India's Guide to Legal Cannabis",
    description: "Verified Ayush brands, state-by-state legal guides, and harm reduction science.",
  },
  robots: { index: true, follow: true },
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  themeColor: "#080f08",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${cormorant.variable} ${dmSans.variable}`}>
      <body>
        <LocaleProvider>
          <AuthProvider>
            <Nav />
            <Disclaimer />
            {children}
            <Footer />
            <RevealInit />
            <ConsentBanner />
            <AuthModal />
          </AuthProvider>
        </LocaleProvider>
      </body>
    </html>
  );
}
