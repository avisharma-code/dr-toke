"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { apiFetch, ApiError } from "@/lib/api";

export interface Account {
  id: string;
  handle: string;
}

interface AuthResponse {
  account_id: string;
  handle: string;
  access_token: string;
  refresh_token: string;
}

interface AuthState {
  account: Account | null;
  isLoading: boolean;
  isAuthOpen: boolean;
  openAuth: () => void;
  closeAuth: () => void;
  login: (handle: string, password: string) => Promise<void>;
  register: (handle: string, password: string) => Promise<void>;
  logout: () => void;
  claimToken: (purchaseToken: string) => Promise<void>;
}

const JWT_KEY = "dt_jwt";
const REFRESH_KEY = "dt_refresh";
const TOKENS_KEY = "dt_tokens"; // pending purchase tokens awaiting claim

const AuthContext = createContext<AuthState>({
  account: null,
  isLoading: true,
  isAuthOpen: false,
  openAuth: () => {},
  closeAuth: () => {},
  login: async () => {},
  register: async () => {},
  logout: () => {},
  claimToken: async () => {},
});

function store(res: AuthResponse) {
  localStorage.setItem(JWT_KEY, res.access_token);
  localStorage.setItem(REFRESH_KEY, res.refresh_token);
}

function clear() {
  localStorage.removeItem(JWT_KEY);
  localStorage.removeItem(REFRESH_KEY);
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [account, setAccount] = useState<Account | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isAuthOpen, setAuthOpen] = useState(false);

  const openAuth = useCallback(() => setAuthOpen(true), []);
  const closeAuth = useCallback(() => setAuthOpen(false), []);

  // Claim any purchase tokens collected before the user had an account.
  const autoClaimPending = useCallback(async () => {
    let pending: string[] = [];
    try {
      pending = JSON.parse(localStorage.getItem(TOKENS_KEY) ?? "[]") as string[];
    } catch {
      pending = [];
    }
    if (!pending.length) return;

    const remaining: string[] = [];
    for (const token of pending) {
      try {
        await apiFetch("/api/auth/claim-token", {
          method: "POST",
          body: JSON.stringify({ purchase_token: token }),
        });
      } catch (e) {
        // Keep tokens that failed transiently; drop ones rejected as invalid/claimed.
        if (e instanceof ApiError && e.status >= 500) remaining.push(token);
      }
    }
    localStorage.setItem(TOKENS_KEY, JSON.stringify(remaining));
  }, []);

  const finishAuth = useCallback(
    async (res: AuthResponse) => {
      store(res);
      setAccount({ id: res.account_id, handle: res.handle });
      setAuthOpen(false);
      await autoClaimPending();
    },
    [autoClaimPending],
  );

  const login = useCallback(
    async (handle: string, password: string) => {
      const res = await apiFetch<AuthResponse>("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ handle, password }),
      });
      await finishAuth(res);
    },
    [finishAuth],
  );

  const register = useCallback(
    async (handle: string, password: string) => {
      const res = await apiFetch<AuthResponse>("/api/auth/register", {
        method: "POST",
        body: JSON.stringify({ handle, password }),
      });
      await finishAuth(res);
    },
    [finishAuth],
  );

  const logout = useCallback(() => {
    const refresh = localStorage.getItem(REFRESH_KEY);
    if (refresh) {
      void apiFetch("/api/auth/logout", {
        method: "POST",
        body: JSON.stringify({ refresh_token: refresh }),
      }).catch(() => {});
    }
    clear();
    setAccount(null);
  }, []);

  const claimToken = useCallback(async (purchaseToken: string) => {
    await apiFetch("/api/auth/claim-token", {
      method: "POST",
      body: JSON.stringify({ purchase_token: purchaseToken }),
    });
  }, []);

  // Restore session on mount: validate access token, refresh once if expired.
  useEffect(() => {
    let cancelled = false;

    async function restore() {
      const jwt = localStorage.getItem(JWT_KEY);
      const refresh = localStorage.getItem(REFRESH_KEY);
      if (!jwt && !refresh) {
        setIsLoading(false);
        return;
      }

      try {
        const me = await apiFetch<{ account_id: string; handle: string }>("/api/auth/me");
        if (!cancelled) setAccount({ id: me.account_id, handle: me.handle });
      } catch {
        // Access token likely expired — try a single refresh.
        if (refresh) {
          try {
            const res = await apiFetch<AuthResponse>("/api/auth/refresh", {
              method: "POST",
              body: JSON.stringify({ refresh_token: refresh }),
            });
            if (!cancelled) {
              store(res);
              setAccount({ id: res.account_id, handle: res.handle });
            }
          } catch {
            clear();
          }
        } else {
          clear();
        }
      } finally {
        if (!cancelled) setIsLoading(false);
      }
    }

    void restore();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <AuthContext.Provider
      value={{ account, isLoading, isAuthOpen, openAuth, closeAuth, login, register, logout, claimToken }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export const useAuth = () => useContext(AuthContext);

/** Append a purchase token to the pending-claim list (used by BuyButton). */
export function stashPurchaseToken(token: string) {
  if (typeof window === "undefined") return;
  let tokens: string[] = [];
  try {
    tokens = JSON.parse(localStorage.getItem(TOKENS_KEY) ?? "[]") as string[];
  } catch {
    tokens = [];
  }
  tokens.push(token);
  localStorage.setItem(TOKENS_KEY, JSON.stringify(tokens));
}
