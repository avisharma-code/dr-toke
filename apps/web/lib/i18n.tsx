"use client";

import {
  createContext,
  useContext,
  useState,
  useEffect,
  type ReactNode,
} from "react";
import en from "../messages/en.json";
import hi from "../messages/hi.json";

export type Locale = "en" | "hi";

const MESSAGES: Record<Locale, Record<string, string>> = { en, hi };

interface LocaleCtx {
  locale: Locale;
  setLocale: (l: Locale) => void;
  t: (key: string) => string;
}

const LocaleContext = createContext<LocaleCtx>({
  locale: "en",
  setLocale: () => {},
  t: (k) => k,
});

export function LocaleProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>("en");

  useEffect(() => {
    try {
      const stored = localStorage.getItem("dt_locale");
      if (stored === "hi" || stored === "en") setLocaleState(stored);
    } catch {
      // localStorage unavailable (SSR or private mode)
    }
  }, []);

  function setLocale(l: Locale) {
    setLocaleState(l);
    try {
      localStorage.setItem("dt_locale", l);
    } catch {}
  }

  function t(key: string): string {
    return MESSAGES[locale][key] ?? MESSAGES.en[key] ?? key;
  }

  return (
    <LocaleContext.Provider value={{ locale, setLocale, t }}>
      {children}
    </LocaleContext.Provider>
  );
}

export const useLocale = () => useContext(LocaleContext);
