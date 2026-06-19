"use client";

import { useEffect, useState } from "react";
import { ApiError } from "@/lib/api";
import { useAuth } from "./useAuth";

type Tab = "register" | "login";

const HANDLE_RE = /^[A-Za-z0-9_]{3,24}$/;

export function AuthModal() {
  const { isAuthOpen, closeAuth, login, register } = useAuth();
  const [tab, setTab] = useState<Tab>("register");
  const [handle, setHandle] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [showPw, setShowPw] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  // Reset fields when opened/closed.
  useEffect(() => {
    if (!isAuthOpen) {
      setHandle("");
      setPassword("");
      setConfirm("");
      setError(null);
      setBusy(false);
    }
  }, [isAuthOpen]);

  // Close on Escape.
  useEffect(() => {
    if (!isAuthOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") closeAuth();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [isAuthOpen, closeAuth]);

  if (!isAuthOpen) return null;

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);

    if (!HANDLE_RE.test(handle)) {
      setError("Handle must be 3–24 characters: letters, numbers, underscores.");
      return;
    }
    if (password.length < 8) {
      setError("Password must be at least 8 characters.");
      return;
    }
    if (tab === "register" && password !== confirm) {
      setError("Passwords do not match.");
      return;
    }

    setBusy(true);
    try {
      if (tab === "register") {
        await register(handle, password);
      } else {
        await login(handle, password);
      }
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Something went wrong. Try again.");
      setBusy(false);
    }
  }

  return (
    <div
      onClick={closeAuth}
      className="fixed inset-0 z-[200] flex items-center justify-center p-4"
      style={{ background: "rgba(8,15,8,0.8)", backdropFilter: "blur(6px)" }}
      role="dialog"
      aria-modal="true"
      aria-label="Account"
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-[420px] rounded-[6px] p-7"
        style={{ background: "var(--bg2)", border: "1px solid rgba(58,122,47,0.3)" }}
      >
        <div className="flex justify-between items-start mb-5">
          <h2 className="font-display font-bold text-cream text-[1.5rem]">
            {tab === "register" ? "Create a handle" : "Sign in"}
          </h2>
          <button
            onClick={closeAuth}
            className="text-cream2 hover:text-cream text-xl leading-none cursor-pointer"
            aria-label="Close"
          >
            ×
          </button>
        </div>

        {/* Tabs */}
        <div className="flex gap-1 mb-6 p-1 rounded-[4px]" style={{ background: "var(--bg)" }}>
          {(["register", "login"] as Tab[]).map((t) => (
            <button
              key={t}
              onClick={() => {
                setTab(t);
                setError(null);
              }}
              className="flex-1 text-[0.8rem] py-2 rounded-[3px] font-medium tracking-[0.04em] uppercase transition-colors duration-200 cursor-pointer"
              style={{
                background: tab === t ? "var(--gold)" : "transparent",
                color: tab === t ? "var(--bg)" : "var(--cream2)",
              }}
            >
              {t === "register" ? "Create Handle" : "Sign In"}
            </button>
          ))}
        </div>

        <form onSubmit={submit} className="flex flex-col gap-4">
          <div>
            <label className="block text-[0.7rem] tracking-[0.12em] uppercase text-cream2 mb-1">
              Handle
            </label>
            <input
              type="text"
              value={handle}
              onChange={(e) => setHandle(e.target.value)}
              autoComplete="username"
              placeholder="e.g. green_seeker"
              className="w-full px-3 py-2 rounded-[3px] text-cream text-[0.9rem] outline-none"
              style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.35)" }}
            />
          </div>

          <div>
            <label className="block text-[0.7rem] tracking-[0.12em] uppercase text-cream2 mb-1">
              Password
            </label>
            <div className="relative">
              <input
                type={showPw ? "text" : "password"}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete={tab === "register" ? "new-password" : "current-password"}
                className="w-full px-3 py-2 pr-14 rounded-[3px] text-cream text-[0.9rem] outline-none"
                style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.35)" }}
              />
              <button
                type="button"
                onClick={() => setShowPw((s) => !s)}
                className="absolute right-2 top-1/2 -translate-y-1/2 text-[0.7rem] text-gold cursor-pointer"
              >
                {showPw ? "Hide" : "Show"}
              </button>
            </div>
          </div>

          {tab === "register" && (
            <div>
              <label className="block text-[0.7rem] tracking-[0.12em] uppercase text-cream2 mb-1">
                Confirm password
              </label>
              <input
                type={showPw ? "text" : "password"}
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                autoComplete="new-password"
                className="w-full px-3 py-2 rounded-[3px] text-cream text-[0.9rem] outline-none"
                style={{ background: "var(--bg)", border: "1px solid rgba(58,122,47,0.35)" }}
              />
            </div>
          )}

          {error && (
            <p className="text-[0.8rem]" style={{ color: "var(--red2)" }}>
              {error}
            </p>
          )}

          <button
            type="submit"
            disabled={busy}
            className="mt-1 py-2.5 rounded-[3px] font-semibold text-[0.85rem] tracking-[0.05em] uppercase cursor-pointer transition-transform duration-200 hover:-translate-y-[2px] disabled:opacity-50 disabled:cursor-not-allowed"
            style={{ background: "var(--gold)", color: "var(--bg)" }}
          >
            {busy ? "Please wait…" : tab === "register" ? "Create account" : "Sign in"}
          </button>
        </form>

        <p className="text-[0.72rem] text-cream2 leading-relaxed mt-5 opacity-80">
          No email required. Your handle is pseudonymous — we store no name, email,
          phone, or IP. If you lose your password it cannot be recovered.
        </p>
      </div>
    </div>
  );
}
